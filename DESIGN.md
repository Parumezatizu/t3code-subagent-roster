# t3code-subagent-roster 実装プラン & 設計書

## 1. ゴールとコンセプト
T3 Code でサブエージェントを使う際、既存モデル任せにせず **人間が「モデルの可否・役割・特性・残量ガード」を設計できる** ようにし、普段のチャットでは **モデル名を指定しなくても用途と残量に合った最適なモデルで安全にサブエージェントを動かせる** 拡張プラグイン。

- **Python 不使用・超軽量構成**: Go 単一バイナリ（常駐 ~5–10MB、標準ライブラリのみ）＋ Vanilla JS（ビルド不要、React `#root` 非干渉）。
- **既存プラグイン共存**: [t3code-quota-plugin](file:///home/parumezatizu/project/t3code-plugins/t3code-quota-plugin) の `index.html` 注入やコンポーザー配置と衝突せず、残量スナップショット (`~/.t3/quota-plugin/snapshot.json`) を読み取り連携する。

---

## 2. コア機能一覧

### 機能 A：モデルごとの 3 段階ゲート（大本の設定画面）
現在 T3 Code に登録されている全プロバイダ・全モデル（`~/.t3/caches/*.json` から自動検出）を以下の 3 段階で制御する（未設定モデル・新規追加ロールはすべて既定 ON）：

1. **T3 で表示・利用する (`visible`)**
   - `OFF`: T3 Code のモデル選択ピッカーから**非表示**（React DOM を壊さず属性＋CSS で隠蔽）＆サブエージェントからも**完全除外**。
   - `ON`: メインモデルとして利用可能。
2. **サブエージェントとして使う (`allowSubagent`)** ※`visible == ON` のときのみ
   - `OFF`: **メイン専用**（手動でメインチャットには選べるが、サブエージェントには絶対に割り当てない）。
   - `ON`: サブエージェント候補に含める。
3. **使える役割 (`disabledRoles` ブラックリスト方式)** ※`allowSubagent == ON` のときのみ展開
   - `ワーカー` / `監査役` / `調査役` / `設計役` / `検証役`（＋カスタム追加した役割）ごとに ON / OFF。
   - 既定は全ロール ON。新しい役割を追加しても既定 ON が保たれる。

---

### 機能 B：モデル特性カード（Tier × 1行カード）＋ 難易度 2 軸ルーティング
「同じワーカー許可済みでも `deepseek-v4.1-flash` と `gpt-6.3-astra` は用途が全く違う」問題を解決するため、**AI がモデルの実力・コスパ・適性を理解できるメタデータ** を持つ。

- **モデル特性カード（初期推定＋人間が Settings で自由に更新・新モデル追加時に手動編集可）**：
  - **`tier`**: `S`（重厚・最強推論）/ `A`（主力・バランス）/ `B`（軽量・高速・量産）
  - **`bestFor`**: 得意な用途の短い自然文（例: `定型修正・ボイラープレート・大量の単純編集・翻訳`）
  - **`avoidFor`**: 避けるべき用途（例: `複雑な状態設計・難解なバグ調査` / `単純置換での枠浪費`）
  - **`family`**: モデル系統（`gemini` / `claude` / `gpt` / `deepseek` / `qwen` / `glm` / `minimax` / `other`）
- **2 軸ルーティング (`role` × `complexity`)**：
  - `complexity`: `light`（単純・量産） / `standard`（通常実装・調査） / `heavy`（難解バグ・重要設計・厳格監査）
  - 例（ワーカー）：
    - `worker + light` → Tier B（例: `deepseek-v4.1-flash`, `gemini-4-hydrogen`）
    - `worker + standard` → Tier A（例: `gpt-6.2-sol`, `claude-sonnet-5-5`）
    - `worker + heavy` → Tier S（例: `gpt-6.3-astra`, `claude-opus-5-5`, `gemini-4-neon`）
- **クロスファミリー監査**：
  - `auditor`（監査役）などは `preferCrossFamily: true` により、親エージェントと別系統のモデルを優先。
- **Tier 別代表候補の併記**：
  - MCP の `roster_resolve` / `roster_get_policy` は、推奨 1 位だけでなく **該当ロールで許可されている別 Tier の代表候補（S / A / B）と各 1 行特性カード・残量** も返すため、親 AI が納得感を持って使い分けられる。

---

### 機能 C：残量ガード＆「切り上げ定型文」3 段防衛（任意設定）
> **主目的：サブエージェントが利用枠切れで途中死にし、散らかった作業のまとめをメインエージェントがやり直す羽目になるのを防ぐ。**

[t3code-quota-plugin](file:///home/parumezatizu/project/t3code-plugins/t3code-quota-plugin) の `snapshot.json`（`five_hour` / `weekly` / `monthly` ウィンドウ別残量）を活用し、任意 ON/OFF・しきい値変更可能（既定：`5h < 10%` または `1w < 2%`）で 3 段階の防衛を行う：

1. **防衛 1（起動前ハードブロック）**：
   - `5h < 10%` または `1w < 2%` を切っているプロバイダ／プールは、**新規サブエージェントの候補から完全除外**し、余裕のある別プール・無料枠へ自動退避。
2. **防衛 2（稼働中サブエージェント＆メインの定型文切り上げ）**：
   - Go バックエンドが `snapshot.json` と T3 の稼働中サブエージェント状態（`statev2.sqlite` 読み取り専用参照）を監視。
   - 稼働中のサブエージェントが属するプールがしきい値を割った瞬間：
     - **切り上げ対象リスト（`windDownAlerts`）を生成**（`threadId`, `isSubagent`, `pool`, `fiveHourPct`, `weeklyPct`, 展開済み定型文）。
     - **自動送信モード（Auto）**：対象スレッドへ切り上げ定型文を送信（`steer` / `queue` 経路）し、**サブエージェント自身の手で現在位置の整理・変更ファイル一覧・引き継ぎサマリを出力して綺麗に終了させる**（※同一スレッド × 同一リセット周期で 1 回のみ発火する重複防止付き）。
     - **確認モード（Confirm）**：コンポーザー上に警告バナーを表示し、「対象サブエージェントへ切り上げ指示を送信」を 1 クリック実行可能。
     - **MCP 連携**：`roster_check_winddown` / `roster_get_policy` にもアラートを含め、親エージェントが `t3_thread_send(threadId=childThreadId, mode="steer", message=定型文)` で即座に子を切り上げられるようにする。
3. **防衛 3（低残量帯の事前ブリーフィング）**：
   - 残量が警告帯（例：`5h < 20%` や `1w < 8%`）のモデルをサブエージェントに割り当てる際は、`guidance` に自動で「作業を小さく区切り、いつでも引き継げる状態で中間報告せよ」を付与。

- **定型文テンプレート（Settings で自由編集可）**：
  - 変数展開：`{{role}}`, `{{provider}}`, `{{5h}}`, `{{1w}}`, `{{resetAt}}`
  - サブエージェント用既定文：
    `【利用枠アラート】現在利用中の枠残量が残りわずかです（5h: {{5h}}% / 1w: {{1w}}%）。これ以上の新規実装・探索は中止し、現時点の変更ファイル・完了した内容・未完了タスクと次の引き継ぎ手順だけを簡潔にまとめてこのターンで完了してください。`
  - メインスレッド用（任意 ON/OFF）：同じ仕組みでメインスレッドにも適用可能。

---

### 機能 D：2 層 UI 構成

#### 1. コンポーザー・クイック設定（モデル選択と同等のアクセス性）
- コンポーザー右下、残量リング（`t3code-quota-plugin`）のすぐ左隣にコンパクトなチップを常駐配置。
- 1 タップで開くポップオーバー：
  - 全体モード切替：`Auto` / `Eco` / `Swarm` / `Off`
  - 主要ロールの ON/OFF ＋ 現在の自動解決モデル表示（`S/A/B` ティアバッジ＆残量表示）＋ その場での一時固定/Auto 切替
  - 切り上げアラート発火中は上部に警告バー表示
  - 下部に `大本の設定を開く →` リンク

#### 2. 大本の設定画面（T3 Code の Settings 画面 `/settings/*` に統合）
T3 Code の Settings 画面に自然に馴染む設定パネル（クイック設定からも一発起動可）を 4 タブで構成：
1. **モデル管理（3 段階ゲート＆特性カード）**
   - プロバイダ別一覧・検索・一括切替
   - 各モデル行：
     - `[T3表示]` トグル
     - `[サブエージェント可]` トグル（メイン専用の切替）
     - 展開エリア：`[役割別チェック（既定全ON）]` ＋ **`Tier (S/A/B)` / `得意用途 (bestFor)` / `避ける用途 (avoidFor)` の編集フォーム**
2. **役割（Roster）管理**
   - 標準 5 ロールの編集＋カスタムロール追加・削除
   - 選定方式（`Auto` / `優先順位` / `固定`）、Auto 方針、クロスファミリー優先、既定隔離 (`shared`/`worktree`)、編集可否、推論強度、役割プロンプト
3. **残量・切り上げガード（Limit Wind-Down）**
   - `t3code-quota-plugin` 接続状態＆現在の各プール残量表示
   - 起動前スキップしきい値・回避しきい値
   - 切り上げガード ON/OFF、発火しきい値（`5h %` / `1w %`）、対象（サブエージェントのみ / メインも含む）、動作モード（自動送信 / 確認バナー）、定型文テンプレート編集＆テストプレビュー
4. **解決プレビュー＆連携**
   - 親モデル × 難易度 (`light` / `standard` / `heavy`) を切り替えて、全ロールの解決結果・スコア・代替候補をリアルタイム確認
   - MCP サーバー登録状態・設定 JSON のエクスポート/インポート・リセット

---

## 3. アーキテクチャ & 技術スタック

```
t3code-subagent-roster/
├── cmd/t3-subagent-roster/main.go   # serve / mcp / resolve / apply / uninstall
├── internal/
│   ├── config/config.go             # schemaVersion付き設定 (3段階ゲート, ModelCardOverride, RoleDef, WindDownConfig)
│   ├── catalog/catalog.go           # ~/.t3/caches/*.json + quota snapshot(5h/1w/1m分離) + 初期特性カード推定
│   ├── router/router.go             # role × complexity 2軸ルーティング + 3段階ゲート + Tier別代表候補 + 低残量ブリーフィング
│   ├── winddown/winddown.go         # 稼働中サブエージェント監視(statev2.sqlite RO) + 5h/1wしきい値判定 + クールダウン管理 + 切り上げ通知生成
│   ├── injector/injector.go         # client/index.html への他プラグイン非破壊インジェクション & アンインストール
│   ├── server/server.go             # HTTP API (privateNetworkOnly + CORS) + client/ 同期 + t3 update 監視
│   └── mcp/mcp.go                   # stdio MCP (roster_get_policy / roster_resolve / roster_list_models / roster_check_winddown)
├── web/
│   └── t3-subagent-roster.js        # Vanilla JS: コンポーザークイックUI + Settings統合UI + モデルピッカー非表示フィルタ + 切り上げバナー/送信
├── install.sh                       # Go ビルド + systemd --user + MCP 登録ガイド
└── uninstall.sh                     # クリーン削除（他プラグイン非破壊）
```

---

## 4. 実装フェーズ計画

### Phase 1：基盤＆コア機能（今回の実装スコープ）
1. **設定・カタログ・特性カード (`config` / `catalog`)**
   - 3 段階モデルゲート＋モデル特性カード（`Tier` / `bestFor` / `avoidFor` 上書き）
   - `t3code-quota-plugin` の `5h` / `1w` / `1m` ウィンドウ別残量読み込み
2. **2 軸ルーター＆残量切り上げ監視 (`router` / `winddown`)**
   - `role` × `complexity (light/standard/heavy)` 自動選定＋Tier 別代表候補＋クロスファミリー監査
   - 起動前ハードガード（`5h < 10%` or `1w < 2%` を候補除外）＋低残量ブリーフィング
   - `statev2.sqlite` 読み取り専用クエリによる稼働中サブエージェント検出＆切り上げアラート生成（重複防止クールダウン付き）
3. **Go サーバー＆MCP (`server` / `mcp` / `injector` / `main`)**
   - 設定 CRUD API・クイック操作 API・解決シミュレーター API・切り上げ確認/発火済み記録 API
   - stdio MCP サーバー（`roster_get_policy`, `roster_resolve`, `roster_list_models`, `roster_check_winddown`）
   - 他プラグイン非破壊インジェクション＆`t3 update` 追従
4. **フロントエンド UI (`web/t3-subagent-roster.js`)**
   - コンポーザー右下のクイック設定ボタン＆ポップオーバー（残量リングの左隣に自動整列）
   - T3 Settings 画面統合の詳細設定 UI（4 タブ：モデル管理＋特性カード編集 / 役割管理 / 残量切り上げガード / 解決プレビュー）
   - T3 モデル選択ピッカーからの `visible: false` 非表示フィルタ
   - 切り上げアラート検知時のバナー表示＆自動/ワンクリック定型文送信（ブラウザ側送信連携）
5. **検証・インストール・GitHub 公開**
   - Go ユニットテスト（3 段階ゲート、2 軸ルーティング、クロスファミリー、5h/1w 切り上げ判定、非破壊 HTML 注入）
   - `install.sh` / `uninstall.sh` ＆ `systemd --user` 起動確認
   - `t3_mcp_server_update` で MCP 登録＆実機動作確認
   - GitHub リポジトリ作成＆プッシュ

### Phase 2（今後の拡張候補）
- 稼働中サブエージェントへの「ブラウザを開いていなくてもバックエンド単体で直接 steer 送信」の自動化強化（T3 ローカル RPC 直接接続）
- プロジェクト（リポジトリ）ごとの Roster 上書き設定
- 稼働中サブエージェント HUD（経過時間・使用中モデル・一括停止）
- モデル設定のプリセット共有・インポート/エクスポート
