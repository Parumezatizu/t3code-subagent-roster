# t3code-subagent-roster

T3 Code 向けの **サブエージェント役割管理（Roster）＆ 自動モデルルーター拡張プラグイン** です。
Python 不使用の **Go 単一バイナリ（標準ライブラリのみ・常駐 ~5–10MB）＋ Vanilla JS** で動作します。

## 主な機能

- **モデル管理の 3 段階ゲート（大本の設定画面）**
  1. **T3 で表示・利用する (`visible`)**：OFF にすると T3 Code のモデル選択ピッカーから非表示にし、サブエージェントからも完全除外。
  2. **サブエージェントとして使う (`allowSubagent`)**：OFF にすると「メイン専用」モデルとして扱う。
  3. **使える役割 (`disabledRoles`)**：サブエージェント許可モデルのみ展開し、ワーカー／監査役／調査役／設計役／検証役（＋カスタム役割）ごとに ON/OFF（既定は全 ON）。
- **モデル特性カード（Tier `S/A/B` ＋ `bestFor` / `avoidFor`）＆ 2 軸ルーティング＋冗長候補プール**
  - `role` × `complexity` (`light` / `standard` / `heavy`) で自動選定（例：`worker + light` → Tier B 軽量モデル、`worker + heavy` → Tier S 重厚モデル）。
  - **Auto モードの冗長候補プール (`candidatePool`)**：単一モデル決め打ちではなく、S / A / B 各 Tier からプロバイダ・系統の多様性を保った複数候補を返し、タスク内容や並列分散・レート制限時に柔軟に選択・フォールバック可能。
  - 監査役（`auditor`）は既定で **クロスファミリー優先**（親エージェントと別系統モデルを自動優先）。
  - 新モデル追加時も設定画面から Tier と得意用途・避ける用途をいつでも手動更新可能。
- **2 層 UI（React 非干渉・[t3code-quota-plugin](https://github.com/Parumezatizu/t3code-quota-plugin) 完全共存）**
  - **クイック設定**：コンポーザー右下（モデル選択・残量リングのすぐ隣）から 1 タップで全体モード（`Auto` / `Off`）・主要ロール ON/OFF・候補プール確認・一時固定を操作。
  - **ネイティブ「プラグイン」設定タブ**：T3 Code 左下 `⚙` から開く設定画面の左サイドバーに **`プラグイン`** タブを統合。プラグイン全体の有効/無効スイッチ（OFF 時はコンポーザーアイコンも非表示＆モデル非表示フィルタ解除）と 4 タブ詳細設定（モデル管理＋特性カード / 役割管理 / 残量・切り上げガード / 解決プレビュー）を 1 画面で管理。
- **残量ガード＆切り上げ 3 段防衛（任意設定）**
  - `t3code-quota-plugin` の `snapshot.json` (`5h` / `1w` 残量) と連動。
  - `5h < 10%` または `1w < 2%`（変更可）で、新規サブエージェント起動をブロックして別プールへ退避。稼働中サブエージェントには定型文で綺麗に切り上げさせ、メインエージェントには警告バナーを表示。
- **内蔵 stdio MCP ルーター**
  - `roster_get_policy` / `roster_resolve` / `roster_list_models` / `roster_check_winddown` を提供し、モデル名未指定のまま親エージェントが最適なサブエージェントを呼び出せる。

## インストール

Go 1.21+ および Linux `systemd --user` 環境に対応しています（追加パッケージ不要）。

```bash
git clone https://github.com/Parumezatizu/t3code-subagent-roster.git
cd t3code-subagent-roster
./install.sh
```

`t3code.service` の再起動は不要です。ブラウザをリロードするとコンポーザー右下にクイック設定ボタンが表示されます。

## CLI テスト

```bash
# 役割×難易度ごとの解決結果を端末から確認
~/.t3/subagent-roster/t3-subagent-roster resolve --role worker --complexity light
~/.t3/subagent-roster/t3-subagent-roster resolve --role worker --complexity heavy
~/.t3/subagent-roster/t3-subagent-roster resolve --role auditor --parent-provider antigravity --parent-model gemini-4-neon
```

## アンインストール

```bash
./uninstall.sh
```

`t3code-quota-plugin` 等、他プラグインの `index.html` 注入を壊さずに `t3code-subagent-roster` のみをクリーンに削除します。

## 環境変数

| 変数名 | 既定値 | 説明 |
| :--- | :--- | :--- |
| `T3CODE_HOME` | `~/.t3` | T3 Code のデータディレクトリ |
| `T3_ROSTER_BIND_HOST` | `0.0.0.0` | HTTP API バインドホスト（プライベートLAN / Tailscale / loopback のみ許可） |
| `T3_ROSTER_BIND_PORT` | `18794` | HTTP API ポート |

## License

MIT
