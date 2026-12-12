(() => {
  "use strict";
  if (window.__T3_ROSTER_MOUNTED__) return;
  window.__T3_ROSTER_MOUNTED__ = true;

  const el = (tag, props = {}, ...children) => {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children.filter(x => x != null));
    return node;
  };
  const box = (className, ...items) => el("div", { className }, ...items);
  const row = (...items) => box("row", ...items);
  const title = text => el("strong", {}, text);
  const button = (text, onclick, active = false) => el("button", {
    type: "button", onclick, className: active ? "active" : ""
  }, text);
  const label = (text, input) => el("label", {}, text, input);
  function check(text, value, change, disabled = false) {
    return el("label", { className: "check" }, el("input", {
      type: "checkbox", checked: !!value, disabled, onchange: e => change(e.target.checked)
    }), text);
  }
  function select(text, value, options, change) {
    const input = el("select", { onchange: e => change(e.target.value) });
    for (const option of options) {
      const [key, name] = Array.isArray(option) ? option : [option, option];
      input.add(new Option(name, key));
    }
    if (value && !Array.from(input.options).some(o => o.value === value))
      input.add(new Option(value + "（候補外）", value));
    input.value = value ?? "";
    return label(text, input);
  }
  function field(obj, key, text, type = "text") {
    const input = el(type === "area" ? "textarea" : "input", { value: obj[key] ?? "" });
    if (type === "number") Object.assign(input, { type, min: key === "maxConcurrent" ? 1 : 0,
      max: "100", step: key === "maxConcurrent" ? "1" : "any", required: true });
    input.oninput = () => { obj[key] = type === "number" ? input.valueAsNumber : input.value; };
    return label(text, input);
  }
  const toggle = (obj, key, text) => check(text, obj[key], value => obj[key] = value);
  const choice = (obj, key, text, options) => select(text, obj[key], options, v => obj[key] = v);
  const root = box("");
  root.id = "t3sr";
  const style = el("style", { textContent: `
    [data-chat-provider-model-picker="true"][data-t3-roster-pad="1"] { margin-inline-start:32px!important }
    [data-chat-provider-model-picker="true"][data-t3-roster-pad="1"][data-t3-quota-pad="1"] { margin-inline-start:64px!important }
    [data-t3sr-hidden="1"], #t3sr [hidden] { display:none!important }
    #t3sr { --paper:#fff; --ink:#202124; --soft:#80808014; --line:#80808035; color-scheme:light;
      color:var(--ink); font:12px/1.55 -apple-system,BlinkMacSystemFont,Inter,"Noto Sans JP",sans-serif }
    #t3sr.dark { --paper:#18181b; --ink:#f1f1f3; --soft:#ffffff12; color-scheme:dark }
    #t3sr * { box-sizing:border-box; min-width:0; overflow-wrap:anywhere }
    #t3sr > * { position:fixed; z-index:45 }
    #t3sr .card { background:var(--paper); color:var(--ink); border:1px solid var(--line); border-radius:15px;
      padding:14px; box-shadow:0 10px 36px #0002; overflow:auto; overscroll-behavior:contain }
    #t3sr .quick { z-index:2147483001 }
    #t3sr dialog.card { margin:0; inset:auto; max-width:none; max-height:none; padding:0; flex-direction:column }
    #t3sr dialog[open] { display:flex }
    #t3sr dialog::backdrop { background:#09090b66 }
    #t3sr header, #t3sr .body { padding:16px }
    #t3sr .body { overflow:auto; border-top:1px solid var(--line) }
    #t3sr .row { display:flex; gap:7px; flex-wrap:wrap; align-items:center; margin:6px 0 }
    #t3sr strong { flex:1; font-size:13px }
    #t3sr .row > label:not(.check) { flex:1 1 150px }
    #t3sr label { display:block; margin:4px 0 }
    #t3sr .check { display:inline-flex; gap:5px; align-items:center; cursor:pointer }
    #t3sr input[type=checkbox] { accent-color:#0d9488; width:15px; height:15px; margin:0 }
    #t3sr button,#t3sr select,#t3sr input:not([type=checkbox]),#t3sr textarea {
      color:inherit; font:inherit; background:var(--soft); padding:6px 10px; border:1px solid transparent;
      border-radius:9px; width:100%; display:block; margin-top:3px }
    #t3sr textarea { resize:vertical; min-height:84px }
    #t3sr option { background:var(--paper); color:var(--ink) }
    #t3sr button { width:auto; cursor:pointer; border-radius:99px; margin:0; touch-action:manipulation }
    #t3sr button:hover { border-color:var(--line); background:#80808029 }
    #t3sr button.active { background:var(--ink); color:var(--paper) }
    #t3sr :disabled { opacity:.48; cursor:default }
    #t3sr .pill { background:var(--paper); border-color:var(--line); box-shadow:0 2px 8px #0001 }
    #t3sr .trigger { width:28px; height:28px; padding:0; background:transparent; display:grid; place-items:center }
    #t3sr .trigger::after { content:""; position:absolute; right:1px; bottom:2px; width:6px; height:6px;
      background:var(--dot); border-radius:50%; box-shadow:0 0 0 1px var(--paper) }
    #t3sr .alert { box-shadow:0 0 0 1.5px #f59e0b }
    #t3sr .warn { background:#f59e0b1a; padding:8px; border-radius:9px; white-space:pre-wrap }
    #t3sr .tier { background:#14b8a622; padding:1px 6px; border-radius:5px; font-weight:600 }
    #t3sr .section,#t3sr details { margin:9px 0; padding:10px 0 0; border-top:1px solid var(--line) }
    #t3sr summary { cursor:pointer; font-weight:600; padding:4px 0 }
    #t3sr .model { padding:9px 12px; border:1px solid var(--line); border-radius:10px; margin:8px 0 }
    #t3sr .notice { z-index:2147483002; max-width:90vw; bottom:18px; left:50%; transform:translateX(-50%) }
  ` });
  const trigger = button("", () => setQuick(quick.hidden));
  trigger.className = "trigger";
  trigger.innerHTML = '<svg width="17" height="17" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" aria-hidden="true"><circle cx="10" cy="4" r="2.5"/><path d="M10 7v3M4 13v-3h12v3"/><circle cx="4" cy="16" r="2.5"/><circle cx="16" cy="16" r="2.5"/></svg>';
  trigger.setAttribute("aria-haspopup", "dialog");
  const pill = button("サブエージェント設定", openSettings);
  pill.className = "pill";
  const quick = box("card quick"), banner = box("card"), notice = box("card notice");
  const dialog = el("dialog", { className: "card" }), body = box("body");
  quick.setAttribute("role", "dialog");
  notice.setAttribute("role", "status");
  for (const node of [quick, dialog]) node.setAttribute("aria-label", "サブエージェント設定");
  for (const node of [trigger, pill, quick, banner, notice]) node.hidden = true;
  root.append(trigger, pill, quick, banner, dialog, notice);

  let state, base, online = false, loading = false, saving = false, revision = 0;
  let anchor, tab = 0, draft, originalConfig, dirty = false, search = "", previewId = 0, noticeTimer;
  const providers = () => state?.catalog?.providers || [];
  const models = () => providers().flatMap(p => p.models || []);
  const key = m => m ? m.providerInstanceId + "::" + (m.slug ?? m.model) : "";
  const ref = m => m ? { providerInstanceId: m.providerInstanceId, model: m.slug } : null;
  const byKey = k => models().find(m => key(m) === k);
  const pct = n => Number.isFinite(n) ? Math.round(n * 10) / 10 + "%" : "—";
  const windows = p => "5h " + pct(p.fiveHourPct) + " · 1w " + pct(p.weeklyPct)
    + (p.monthlyPct != null ? " · 1m " + pct(p.monthlyPct) : "");
  const alerts = () => state?.windDown?.enabled ? state.windDown.triggeredPools || [] : [];

  function message(text) {
    const node = dialog.open ? dialog.querySelector("output") : notice;
    node.hidden = false;
    node.textContent = text;
    clearTimeout(noticeTimer);
    noticeTimer = setTimeout(() => node.hidden = true, 5000);
  }
  async function request(url, method = "GET", data) {
    const response = await fetch(url, { method, cache: "no-store", signal: AbortSignal.timeout(8000),
      ...(data === undefined ? {} : { headers: { "Content-Type": "application/json" }, body: JSON.stringify(data) }) });
    if (!response.ok) throw Error("API エラー " + response.status);
    return response.json();
  }
  async function refresh() {
    if (loading || saving) return;
    loading = true;
    const version = revision;
    try {
      const snapshot = await request("/t3-subagent-roster-state.json?_=" + Date.now()).catch(() => null);
      const port = Number(snapshot?.apiPort) || 18794;
      base = (location.protocol === "https:" ? "http:" : location.protocol) + "//" + location.hostname + ":" + port;
      const live = await request(base + "/api/state").catch(() => null);
      if (version !== revision) return;
      online = !!live?.config;
      state = online ? live : snapshot?.config ? snapshot : state;
      if (!quick.hidden) renderQuick();
      if (dialog.open && !dirty && (!draft || dialog.dataset.online !== String(online))) renderSettings();
      schedule();
    } finally { loading = false; }
  }
  async function save(path, data, method = "PATCH") {
    if (saving || !online) return;
    saving = true;
    revision++;
    body.inert = quick.inert = true;
    try {
      const next = await request(base + "/api/" + path, method, data);
      if (!next?.config) throw Error("設定の応答が不正です");
      state = next;
      dirty = false;
      if (dialog.open) renderSettings(true);
      if (!quick.hidden) renderQuick();
      schedule();
    } catch (error) {
      if (!quick.hidden) renderQuick();
      if (dialog.open && !dirty) renderSettings(true);
      message("保存できませんでした。 " + error.message);
    } finally {
      saving = body.inert = quick.inert = false;
    }
  }
  function rule(m) {
    const p = state.config.providerRules?.[m.providerInstanceId] || {};
    const r = state.config.modelRules?.[m.key || key(m)] || {};
    const visible = p.visible !== false && r.visible !== false;
    return { visible, allowed: visible && p.allowSubagent !== false && r.allowSubagent !== false,
      disabled: r.disabledRoles || [] };
  }
  function choices(role) {
    return models().filter(m => {
      const r = rule(m);
      return role ? r.allowed && !r.disabled.includes(role.id) : r.visible;
    }).map(m => [key(m), m.providerName + " / " + (m.name || m.slug)]);
  }
  function resultLine(target, result = {}) {
    if (!target) return box("", result.reason || "候補なし");
    const m = byKey(key(target));
    return row(box("tier", target.tier || result.tier || m?.profile?.tier || "—"),
      target.modelName || m?.name || target.model, pct(result.quotaRemainingPct ?? target.quotaRemainingPct ?? m?.quotaRemainingPct));
  }
  function setQuick(open) {
    quick.hidden = !open;
    trigger.setAttribute("aria-expanded", String(open));
    if (open) { renderQuick(); schedule(); }
  }
  function renderQuick() {
    quick.replaceChildren(row(title("サブエージェント"), button("閉じる", () => setQuick(false))));
    if (!state) return quick.append("設定を取得できません。", button("再試行", refresh));
    for (const a of alerts()) quick.append(box("warn", (a.label || a.pool) + " · " + windows(a)));
    if (!online) quick.append(box("warn", "オフライン · 読み取り専用"));
    const controls = box("");
    controls.inert = !online;
    const patch = data => save("quick", data);
    controls.append(row(...["Auto", "Eco", "Swarm", "Off"].map(name => {
      const globalMode = name.toLowerCase();
      return button(name, () => patch({ globalMode }), state.config.globalMode === globalMode);
    })));
    for (const r of state.config.roles.filter(r => r.showInQuick)) {
      const result = state.resolved?.[r.id];
      const options = [["", "Auto"], ...choices(r)];
      if (r.selectionMode === "priority") options.unshift(["priority", "優先順位"]);
      controls.append(box("section", check(r.name, r.enabled, roleEnabled => patch({ roleId: r.id, roleEnabled })),
        resultLine(result?.target, result),
        select("モデル", r.selectionMode === "pinned" ? key(r.pinned) : r.selectionMode === "priority" ? "priority" : "",
          options, k => patch(k === "priority"
            ? { roleId: r.id, selectionMode: "priority" }
            : { roleId: r.id, selectionMode: k ? "pinned" : "auto", pinned: ref(byKey(k)) }))));
    }
    quick.append(controls, box("section", button("大本の設定を開く →", openSettings)));
  }

  const tabs = ["モデル管理", "役割 (Roster)", "残量・切り上げガード", "解決プレビュー"];
  const expanded = new Set();
  function details(id, text, ...items) {
    const d = el("details", { open: expanded.has(id) }, el("summary", {}, text), ...items);
    d.ontoggle = () => { if (d.isConnected) d.open ? expanded.add(id) : expanded.delete(id); };
    return d;
  }
  function canLeave() {
    return !saving && (!dirty || confirm("未保存の変更を破棄しますか？"));
  }
  function openSettings() {
    setQuick(false);
    tab = 0;
    dirty = false;
    renderSettings();
    dialog.showModal();
    schedule();
  }
  dialog.oncancel = e => { if (!canLeave()) e.preventDefault(); };
  dialog.onclose = () => { dirty = false; schedule(); };
  function renderSettings(keep = false) {
    const scroll = keep ? body.scrollTop : 0;
    dialog.dataset.online = String(online);
    originalConfig = state && JSON.stringify(state.config);
    draft = originalConfig && JSON.parse(originalConfig);
    const header = el("header", {},
      row(title("サブエージェント設定"), button("閉じる", () => { if (canLeave()) dialog.close(); })),
      row(...tabs.map((name, i) => button(name, () => {
        if (i !== tab && canLeave()) { tab = i; dirty = false; renderSettings(); }
      }, tab === i))), el("output", { hidden: true }));
    dialog.replaceChildren(header, body);
    body.replaceChildren();
    if (!draft) return body.append("設定を取得できません。", button("再試行", refresh));
    if (!online) header.append(box("warn", "API に接続できないため読み取り専用です。"));
    body.oninput = e => { if (tab === 1 || tab === 2) dirty = true; };
    [modelTab, roleTab, guardTab, previewTab][tab]();
    if (!online) for (const input of body.querySelectorAll("button,input:not([type=search]),textarea,select")) {
      if (input.dataset.offline !== "ok") input.disabled = true;
    }
    body.scrollTop = scroll;
  }
  function modelTab() {
    const list = box("");
    const input = el("input", { type: "search", placeholder: "プロバイダ・モデルを検索", value: search });
    function filter() {
      const query = search.trim().toLowerCase();
      for (const group of list.children) {
        let count = 0;
        for (const model of group.querySelectorAll(".model")) {
          model.hidden = !model.dataset.search.includes(query);
          if (!model.hidden) count++;
        }
        group.hidden = !count && !!query;
        group.open = !!query || expanded.has(group.dataset.id);
      }
    }
    input.oninput = () => { search = input.value; filter(); };
    for (const p of providers()) {
      const id = p.instanceId, pr = draft.providerRules?.[id] || {};
      const patch = data => save("provider-rule", { providerInstanceId: id, ...data });
      const group = details(id, p.displayName + " · " + (p.models?.length || 0),
        row(check("T3 で表示・利用", pr.visible !== false, visible => patch({ visible })),
          check("サブエージェント可", pr.allowSubagent !== false && pr.visible !== false,
            allowSubagent => patch({ allowSubagent }), pr.visible === false)));
      group.dataset.id = id;
      for (const m of p.models || []) {
        const r = rule(m), card = { ...m.profile };
        const update = data => save("model-rule", { ...ref(m), ...data });
        const item = box("model", row(title(m.name || m.slug), box("tier", card.tier || "—"), pct(m.quotaRemainingPct)),
          row(check("T3 で表示・利用", r.visible, visible => update({ visible }), pr.visible === false),
            check("サブエージェント可", r.allowed, allowSubagent => update({ allowSubagent }),
              !r.visible || pr.allowSubagent === false)));
        item.dataset.search = [id, p.displayName, m.name, m.slug].join(" ").toLowerCase();
        if (r.allowed) item.append(details(key(m), "役割と特性" + (card.isOverridden ? " · 編集済み" : ""),
          row(...draft.roles.map(role => check(role.name, !r.disabled.includes(role.id),
            toggleRoleAllowed => update({ toggleRoleId: role.id, toggleRoleAllowed })))),
          choice(card, "tier", "Tier", ["S", "A", "B"]), field(card, "bestFor", "得意用途"),
          field(card, "avoidFor", "避ける用途"),
          row(button("特性を保存", () => save("model-card", { ...ref(m), tier: card.tier,
            bestFor: card.bestFor, avoidFor: card.avoidFor }), true),
          button("初期値に戻す", () => save("model-card", { ...ref(m), reset: true })))));
        group.append(item);
      }
      list.append(group);
    }
    body.append(input, list);
    filter();
  }
  function saveDraft() {
    if (!online) return message("API に再接続してから保存してください。");
    if (originalConfig !== JSON.stringify(state.config))
      return message("別の画面で設定が更新されました。設定を開き直してください。");
    for (const input of body.querySelectorAll("input")) {
      if (!input.validity.valid) {
        const group = input.closest("details");
        if (group) group.open = true;
        return input.reportValidity();
      }
    }
    if (draft.roles.some(r => !r.name.trim() || (r.selectionMode === "pinned" && !r.pinned)))
      return message("役割名と固定モデルを確認してください。");
    return save("config", draft, "PUT");
  }
  function roleTab() {
    const list = box("");
    function addRole(r) {
      const options = choices(r);
      const priorities = box("");
      function drawPriority() {
        priorities.replaceChildren(...(r.priority || []).map((m, i) => row(
          (i + 1) + ". " + key(m), button("削除", () => {
            dirty = true; r.priority.splice(i, 1); drawPriority();
          }))), select("優先順位に追加", "", [["", "モデルを選択"], ...options], k => {
          if (k && !(r.priority || []).some(m => key(m) === k)) {
            dirty = true;
            (r.priority ||= []).push(ref(byKey(k)));
          }
          drawPriority();
        }));
      }
      drawPriority();
      const group = details("role:" + r.id, r.name + " · " + r.id,
        row(field(r, "name", "名前"), field(r, "description", "説明")),
        row(toggle(r, "enabled", "有効"), toggle(r, "showInQuick", "クイック表示"),
          toggle(r, "preferCrossFamily", "別系統を優先"), toggle(r, "readOnly", "読取専用")),
        row(choice(r, "selectionMode", "選定方式", [["auto", "Auto"], ["priority", "優先順位"], ["pinned", "固定"]]),
          choice(r, "autoPolicy", "Auto 方針", ["coding", "reasoning", "fast", "balanced"]),
          choice(r, "isolation", "隔離", ["shared", "worktree"]),
          choice(r, "effort", "推論強度", [["", "既定"], "low", "medium", "high", "xhigh", "max"])),
        select("固定モデル", key(r.pinned), [["", "未指定"], ...options], k => r.pinned = ref(byKey(k))),
        priorities, field(r, "guidance", "役割プロンプト", "area"));
      if (!["worker", "auditor", "researcher", "architect", "tester"].includes(r.id))
        group.append(button("役割を削除", () => {
          dirty = true;
          draft.roles = draft.roles.filter(role => role !== r);
          group.remove();
        }));
      list.append(group);
      return group;
    }
    draft.roles.forEach(addRole);
    body.append(row(field(draft, "maxConcurrent", "同時実行上限", "number"),
      toggle(draft, "allowRecursive", "再委任を許可")), list, row(button("＋ 役割を追加", () => {
      const role = { id: "custom-" + Date.now(), name: "新しい役割", description: "", enabled: true,
        showInQuick: true, selectionMode: "auto", autoPolicy: "balanced", isolation: "shared",
        priority: [], guidance: "", effort: "", readOnly: false, preferCrossFamily: false };
      dirty = true;
      draft.roles.push(role);
      const group = addRole(role);
      group.open = true;
      group.querySelector("input").select();
    }), button("役割を保存", saveDraft, true)));
  }
  function guardTab() {
    const q = draft.quota, w = draft.windDown;
    body.append(title(state.catalog.quotaOk ? "残量プラグイン接続済み" : "残量データ未取得"));
    for (const [k, pool] of Object.entries(state.catalog.quotaPools || {}))
      body.append(row(title(pool.label || pool.pool || k), windows(pool)));
    body.append(box("section", toggle(q, "enabled", "起動前の残量ガード"),
      row(field(q, "hardSkipPct", "スキップしきい値 (%)", "number"), field(q, "avoidBelowPct", "回避しきい値 (%)", "number"))));
    if (!w) return body.append("切り上げ機能は未接続です。");
    body.append(box("section", row(toggle(w, "enabled", "切り上げガード"), toggle(w, "mainWarnEnabled", "メインに警告")),
      row(field(w, "fiveHourThresholdPct", "5h しきい値 (%)", "number"),
        field(w, "weeklyThresholdPct", "1w しきい値 (%)", "number"),
        choice(w, "subagentMode", "子スレッドでの動作", [["confirm", "確認"], ["auto", "自動送信"]])),
      field(w, "subagentPromptTemplate", "子スレッドへの定型文", "area"),
      field(w, "mainWarningTemplate", "メインの警告文", "area"),
      "{{provider}} · {{5h}} · {{1w}} · {{resetAt}}"), row(button("ガードを保存", saveDraft, true)));
  }
  function previewTab() {
    const output = box("");
    let parent = "", complexity = "standard";
    async function resolve() {
      const id = ++previewId, m = byKey(parent);
      output.replaceChildren("解決中…");
      const cached = state.resolvedByComplexity?.[complexity] || state.resolved;
      const rows = await Promise.all(draft.roles.map(async r => {
        try {
          const result = online ? await request(base + "/api/resolve", "POST", { role: r.id, complexity,
            parentProvider: m?.providerInstanceId || "", parentModel: m?.slug || "" }) : cached?.[r.id];
          if (!result) throw Error();
          const item = box("model", title(r.name), resultLine(result.target, result), result.target ? result.reason : "");
          for (const alt of result.tierRepresentatives || result.alternatives || []) {
            if (key(alt) !== key(result.target) && (!alt.tier || alt.tier !== result.tier))
              item.append(row("代替", resultLine(alt), alt.bestFor || ""));
          }
          return item;
        } catch { return box("warn", r.name + " · 解決できませんでした"); }
      }));
      if (id === previewId) output.replaceChildren(...rows);
    }
    const level = select("難易度", complexity, ["light", "standard", "heavy"], v => { complexity = v; resolve(); });
    level.querySelector("select").dataset.offline = "ok";
    body.append(row(select("親モデル", "", [["", "未指定"], ...choices()], v => { parent = v; resolve(); }), level),
      output, button("設定をリセット", () => {
        if (confirm("全設定を初期値に戻しますか？")) save("reset", {}, "POST");
      }));
    resolve();
  }

  function filterPicker() {
    const selected = '[aria-pressed="true"],[aria-selected="true"],[data-state="active"],[data-active="true"]';
    const normalize = text => text?.trim().toLowerCase().replace(/\s+/g, " ");
    for (const picker of document.querySelectorAll("[data-model-picker-content]")) {
      const tabs = [...picker.querySelectorAll("[data-model-picker-sidebar] [data-model-picker-provider]")];
      const active = tabs.find(t => t.matches(selected) || t.querySelector(selected));
      const provider = active?.dataset.modelPickerProvider;
      const allHidden = state?.hiddenModels || [];
      const hidden = (!provider || provider === "favorites") ? allHidden : allHidden.filter(m => m.providerInstanceId === provider);
      for (const option of picker.querySelectorAll('[role="option"]')) {
        const names = new Set([option.textContent, option.getAttribute("aria-label"), ...Array.from(
          option.querySelectorAll("span,div"), n => n.textContent)].map(normalize).filter(Boolean));
        const hide = hidden.some(m => names.has(normalize(m.slug)) || names.has(normalize(m.name)));
        if (hide && !option.dataset.t3srHidden) option.dataset.t3srHidden = "1";
        else if (!hide && option.dataset.t3srHidden) delete option.dataset.t3srHidden;
      }
    }
  }
  function currentPool(btn) {
    const text = ((btn.getAttribute("aria-label") || "") + " " + (btn.textContent || "")).toLowerCase();
    if (/opencode|glm[- ]|deepseek[- ]v|kimi|minimax/.test(text)) return "opencode-go";
    if (/antigravity|gemini|neon|carbon|hydrogen|claude|sonnet|opus|haiku/.test(text))
      return "antigravity:" + (/claude|sonnet|opus|haiku|gpt/.test(text) ? "claude_gpt" : "gemini");
    if (/codex|gpt[- ][56]|astra|\bsol\b|\bterra\b|\bluna\b|-sol|-terra|-luna/.test(text)) return "codex";
    return "";
  }
  const visible = n => !!n?.getClientRects().length && getComputedStyle(n).visibility !== "hidden";
  const dismissed = new Set(), attempted = new Set(), sent = new Set();
  let sending = "", bannerSignature = "";
  function context() {
    if (!anchor?.isConnected || trigger.hidden || dialog.open) return null;
    const a = alerts().find(a => a.pool === currentPool(anchor));
    if (!a) return null;
    const parts = location.pathname.split("/").filter(Boolean);
    const childRoute = parts.length >= 2 && /^(delegated-task|child|subagent)s?$/i.test(parts.at(-2));
    // A child link or a background-task badge in the parent timeline is not a child composer.
    const view = anchor.closest('[data-subagent-view]:not([data-subagent-view="false"]),[data-thread-kind="subagent"],[data-delegated-task-view="true"]');
    const threadId = anchor.closest("[data-thread-id]")?.dataset.threadId || parts.at(-1) || "";
    const child = !!(childRoute || view) && !!threadId && !/^(delegated-task|child|subagent)s?$/i.test(threadId);
    const id = [threadId, a.pool, a.resetAt ?? 0].join(":");
    const acked = state.windDown.ackedKeys;
    if (child && !sent.has(id)) {
      try { if (localStorage.getItem("t3sr:sent:" + id)) sent.add(id); } catch {}
    }
    if (dismissed.has(id) || (child ? sent.has(id) || (Array.isArray(acked) ? acked.includes(id) : acked?.[id])
      : !state.config.windDown?.mainWarnEnabled)) return null;
    const form = anchor.closest("form,[data-chat-composer-form]") || anchor.closest("[data-chat-composer-surface]");
    const editors = [...(form?.querySelectorAll('textarea,[contenteditable="true"]') || [])]
      .filter(n => visible(n) && !n.closest('[aria-hidden="true"]'));
    return { id, child, threadId, a, form, editor: editors.length === 1 ? editors[0] : null };
  }
  const contents = editor => (editor.value ?? editor.innerText).trim();
  function insert(editor, text) {
    if (!editor || editor.disabled || editor.readOnly || !text) return false;
    editor.focus();
    const addition = (contents(editor) ? "\n" : "") + text;
    if (editor instanceof HTMLTextAreaElement) {
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, "value").set.call(editor, editor.value + addition);
      editor.dispatchEvent(new Event("input", { bubbles: true }));
      return true;
    }
    getSelection().selectAllChildren(editor);
    getSelection().collapseToEnd();
    return document.execCommand("insertText", false, addition);
  }
  const wait = ms => new Promise(resolve => setTimeout(resolve, ms));
  async function send(c, automatic) {
    if (sending || !online || !c.child || document.hidden) return;
    const { id, threadId, a, form, editor } = c;
    const prompt = a.subagentPrompt?.trim();
    const safe = () => {
      const now = context();
      return online && !document.hidden && now?.child && now.id === id && now.editor === editor &&
        now.a.subagentPrompt === a.subagentPrompt && (!automatic || state.config.windDown.subagentMode === "auto") &&
        !form.querySelector('[data-chat-composer-expanded-image],[data-chat-composer-resting-images] img,[data-attachment],[data-composer-attachment]') &&
        ![...form.querySelectorAll('input[type="file"]')].some(i => i.files.length);
    };
    attempted.add(id);
    sending = id;
    try {
      if (!editor || !prompt || !safe() || (contents(editor) && (automatic || contents(editor) !== prompt)))
        throw Error("下書き・添付・送信先を確認してください。");
      if (!contents(editor) && !insert(editor, prompt)) throw Error("入力欄に挿入できません。");
      await wait(250);
      if (!safe() || contents(editor) !== prompt) throw Error("送信先または本文が変わりました。");
      const buttons = [...form.querySelectorAll("button:not(:disabled)")].filter(b => visible(b) &&
        /^(?:(?:submit|send|steer|queue)(?: message)?|送信|メッセージを送信|キューに追加|軌道修正)$/i
          .test((b.getAttribute("aria-label") || b.title || b.textContent).trim()));
      if (buttons.length !== 1) throw Error("送信ボタンを確認できません。");
      buttons[0].click();
      for (let i = 0; i < 20 && contents(editor); i++) await wait(100);
      if (!editor.isConnected || contents(editor) || context()?.id !== id) throw Error("送信結果を確認できません。");
      sent.add(id);
      try { localStorage.setItem("t3sr:sent:" + id, "1"); } catch {}
      try {
        await request(base + "/api/winddown/ack", "POST", { threadId, pool: a.pool, resetAt: a.resetAt ?? 0 });
        try { localStorage.removeItem("t3sr:sent:" + id); } catch {}
      } catch { message("送信済みですがサーバーへの記録に失敗しました。"); }
    } catch (error) { message(error.message); }
    finally { sending = ""; schedule(); }
  }
  function updateBanner() {
    const c = context();
    banner.hidden = !c || !quick.hidden;
    if (banner.hidden) return;
    const { a, child, id } = c;
    const auto = child && online && state.config.windDown.subagentMode === "auto";
    if (auto && !attempted.has(id) && !sending && !document.hidden) {
      attempted.add(id);
      if (navigator.locks) {
        navigator.locks.request("t3sr:" + id, { ifAvailable: true }, lock => lock && send(c, true))
          .catch(() => message("自動送信できません。送信先を確認してください。"));
      } else void send(c, true);
    }
    const signature = JSON.stringify([id, a, child, online, sending]);
    if (signature === bannerSignature) return;
    bannerSignature = signature;
    const actions = row(button("定型文をコピー", async () => {
      try { await navigator.clipboard.writeText(a.subagentPrompt); message("コピーしました"); }
      catch { message("コピーできませんでした"); }
    }), button("入力欄へ挿入", () => {
      const now = context();
      if (now?.id !== id || !insert(now.editor, a.subagentPrompt)) message("入力欄を確認してください。");
    }));
    if (child && online) {
      const action = button(sending ? "送信中…" : "切り上げ指示を送信", () => {
        const now = context();
        if (now?.id === id) void send(now, false);
      }, true);
      action.disabled = !!sending;
      actions.append(action);
    }
    actions.append(button("閉じる", () => { dismissed.add(id); schedule(); }));
    banner.replaceChildren(row(title(a.label || a.pool), windows(a)),
      box("warn", child ? a.subagentPrompt : a.mainWarning || "利用枠が残りわずかです。"), actions);
  }

  let queued = false;
  function schedule() {
    if (queued) return;
    queued = true;
    requestAnimationFrame(() => { queued = false; sync(); });
  }
  const px = n => Math.round(n) + "px";
  function sync() {
    filterPicker();
    const html = document.documentElement;
    const theme = html.dataset.theme || (html.classList.contains("dark") ? "dark" : html.classList.contains("light") ? "light" : "");
    const quota = document.querySelector("#t3-dsh-quota-layer .t3dq-trigger");
    root.classList.toggle("dark", (theme || quota?.dataset.theme || getComputedStyle(html).colorScheme) === "dark"
      || (!theme && !quota?.dataset.theme && matchMedia("(prefers-color-scheme: dark)").matches));
    const v = window.visualViewport, x = v?.offsetLeft || 0, y = v?.offsetTop || 0;
    const w = v?.width || innerWidth, h = v?.height || innerHeight;
    const settings = /^\/settings(?:\/|$)/.test(location.pathname);
    pill.hidden = !settings;
    if (settings) Object.assign(pill.style, { top: px(y + 10), left: px(x + w - pill.offsetWidth - 14) });
    if (dialog.open) {
      const width = Math.min(810, w - 20), height = Math.min(740, h - 24);
      Object.assign(dialog.style, { width: px(width), height: px(height),
        left: px(x + (w - width) / 2), top: px(y + (h - height) / 2) });
    }
    const next = settings ? null : [...document.querySelectorAll('[data-chat-provider-model-picker="true"]')]
      .filter(b => visible(b) && !b.closest('[role="dialog"],[data-slot="dialog-popup"]')).at(-1);
    if (next !== anchor) {
      anchor?.removeAttribute("data-t3-roster-pad");
      anchor = next;
    }
    if (anchor && !anchor.dataset.t3RosterPad) anchor.dataset.t3RosterPad = "1";
    const rect = anchor?.getBoundingClientRect();
    const ring = visible(quota) && quota.dataset.hidden !== "1" && getComputedStyle(quota).opacity !== "0";
    const r = ring ? quota.getBoundingClientRect() : rect;
    const left = r?.left - 32, top = r?.top + (r?.height - 28) / 2;
    const hit = rect && document.elementFromPoint(rect.left + Math.min(12, rect.width / 2), rect.top + rect.height / 2);
    trigger.hidden = !rect || !hit || (!anchor.contains(hit) && !hit.contains(anchor)) ||
      left < x || top < y || left + 28 > x + w || top + 28 > y + h || dialog.open;
    if (trigger.hidden) {
      if (!quick.hidden) setQuick(false);
      banner.hidden = true;
      return;
    }
    const mode = state?.config?.globalMode || "off";
    const color = { auto: "#14b8a6", eco: "#65a30d", swarm: "#8b5cf6", off: "#929292" }[mode];
    trigger.style.setProperty("--dot", color);
    trigger.classList.toggle("alert", !!alerts().length);
    trigger.title = "サブエージェント設定 · " + mode;
    trigger.setAttribute("aria-label", trigger.title);
    Object.assign(trigger.style, { left: px(left), top: px(top) });
    updateBanner();
    const panel = !quick.hidden ? quick : !banner.hidden ? banner : null;
    if (panel) {
      const edge = panel === banner ? context()?.form?.getBoundingClientRect() || rect : rect;
      const width = Math.min(w - 20, panel === quick ? 354 : 520);
      const above = edge.top - y - 18, below = y + h - edge.bottom - 18;
      const up = above >= below;
      Object.assign(panel.style, { width: px(width), maxHeight: px(Math.max(0, above, below)),
        left: px(Math.max(x + 10, Math.min(left + 14 - width / 2, x + w - width - 10))) });
      panel.style.top = px(up ? edge.top - 8 - panel.offsetHeight : edge.bottom + 8);
    }
  }
  function boot() {
    document.head.append(style);
    document.body.append(root);
    new MutationObserver(records => {
      if (records.some(m => !root.contains(m.target))) schedule();
    }).observe(document.documentElement, { subtree: true, childList: true, characterData: true,
      attributes: true, attributeFilter: ["aria-label", "aria-selected", "aria-pressed", "data-state", "data-active",
        "class", "style", "data-hidden", "data-theme", "data-t3-quota-pad", "data-model-picker-provider"] });
    document.addEventListener("pointerdown", e => {
      if (!quick.hidden && !quick.contains(e.target) && !trigger.contains(e.target)) setQuick(false);
    }, true);
    document.addEventListener("keydown", e => {
      if (e.key === "Escape" && !quick.hidden) { setQuick(false); trigger.focus(); }
    });
    for (const target of [window, window.visualViewport].filter(Boolean)) {
      target.addEventListener("resize", schedule, { passive: true });
      target.addEventListener("scroll", schedule, { capture: true, passive: true });
    }
    window.addEventListener("popstate", schedule);
    document.addEventListener("visibilitychange", schedule);
    schedule();
    refresh();
    setInterval(refresh, 30000);
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", boot, { once: true });
  else boot();
})();
