(() => {
  "use strict";
  if (window.__T3_ROSTER_MOUNTED__) return;
  window.__T3_ROSTER_MOUNTED__ = true;

  const SVG_NS = "http://www.w3.org/2000/svg";
  const el = (tag, props = {}, ...children) => {
    const node = Object.assign(document.createElement(tag), props);
    node.append(...children.filter(x => x != null && x !== false));
    return node;
  };
  const box = (className, ...items) => el("div", { className }, ...items);
  const span = (className, ...items) => el("span", { className }, ...items);
  const row = (...items) => box("t3sr-row", ...items);
  const iconBtn = (ariaLabel, svgMarkup, onclick, cls = "t3sr-icon-btn") => {
    const b = el("button", { type: "button", className: cls, onclick, title: ariaLabel });
    b.setAttribute("aria-label", ariaLabel);
    b.innerHTML = svgMarkup;
    return b;
  };
  const ICON_CLOSE = '<svg width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" aria-hidden="true"><path d="M4 4l8 8M12 4l-8 8"/></svg>';
  const ICON_ARROW = '<svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 8h9M8.5 4l4 4-4 4"/></svg>';
  const ICON_REFRESH = '<svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13.5 8a5.5 5.5 0 1 1-1.6-3.9L13.5 5.5"/><path d="M13.5 2.5v3h-3"/></svg>';
  const ICON_ACTIVITY = '<svg width="13" height="13" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="8" cy="3.5" r="1.8"/><path d="M8 5.3v2.5M3.8 10.6V9.2a1.4 1.4 0 0 1 1.4-1.4h5.6a1.4 1.4 0 0 1 1.4 1.4v1.4"/><circle cx="3.8" cy="12.5" r="1.7"/><circle cx="12.2" cy="12.5" r="1.7"/></svg>';
  const ICON_ROSTER = '<svg width="15" height="15" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="10" cy="4.2" r="2.3"/><path d="M10 6.8v3.1M4.6 13.1v-1.7a1.5 1.5 0 0 1 1.5-1.5h7.8a1.5 1.5 0 0 1 1.5 1.5v1.7"/><circle cx="4.6" cy="15.8" r="2.1"/><circle cx="15.4" cy="15.8" r="2.1"/></svg>';
  const ICON_PLUG = '<svg class="size-4 shrink-0" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 22v-5"/><path d="M9 8V2"/><path d="M15 8V2"/><path d="M18 8v5a4 4 0 0 1-4 4h-4a4 4 0 0 1-4-4V8Z"/></svg>';

  const btn = (text, onclick, variant = "") => el("button", {
    type: "button",
    className: variant ? "t3sr-btn t3sr-btn-" + variant : "t3sr-btn",
    onclick
  }, text);

  function sw(text, value, change, disabled = false, compact = false) {
    const input = el("input", {
      type: "checkbox",
      className: compact ? "t3sr-sw t3sr-sw-sm" : "t3sr-sw",
      checked: !!value,
      disabled,
      onchange: e => change(e.target.checked)
    });
    return el("label", { className: disabled ? "t3sr-toggle is-disabled" : "t3sr-toggle" },
      input, text ? span("t3sr-toggle-lbl", text) : null);
  }

  function chipToggle(text, value, change, disabled = false) {
    const b = el("button", {
      type: "button",
      className: "t3sr-chip" + (value ? " is-on" : ""),
      disabled,
      onclick: () => change(!value)
    }, text);
    b.setAttribute("aria-pressed", String(!!value));
    return b;
  }

  function selectField(text, value, options, change, compact = false) {
    const input = el("select", {
      className: compact ? "t3sr-select t3sr-select-sm" : "t3sr-select",
      onchange: e => change(e.target.value)
    });
    for (const option of options) {
      const [k, name] = Array.isArray(option) ? option : [option, option];
      input.add(new Option(name, k));
    }
    if (value && !Array.from(input.options).some(o => o.value === value)) {
      input.add(new Option(value + "（候補外）", value));
    }
    input.value = value ?? "";
    if (!text) return input;
    return el("label", { className: "t3sr-field" }, span("t3sr-field-lbl", text), input);
  }

  function field(obj, key, text, type = "text", placeholder = "") {
    const input = el(type === "area" ? "textarea" : "input", {
      className: type === "area" ? "t3sr-textarea" : "t3sr-input",
      value: obj[key] ?? "",
      placeholder
    });
    if (type === "number") {
      Object.assign(input, {
        type: "number",
        min: key === "maxConcurrent" ? "1" : "0",
        max: "100",
        step: key === "maxConcurrent" ? "1" : "any",
        required: true
      });
    }
    input.oninput = () => { obj[key] = type === "number" ? input.valueAsNumber : input.value; };
    return el("label", { className: "t3sr-field" }, span("t3sr-field-lbl", text), input);
  }

  const toggle = (obj, key, text) => sw(text, obj[key], v => { obj[key] = v; });
  const choice = (obj, key, text, options) => selectField(text, obj[key], options, v => { obj[key] = v; });

  const root = box("");
  root.id = "t3sr";
  const style = el("style", { textContent: `
    [data-chat-provider-model-picker="true"][data-t3-roster-pad="1"] { margin-inline-start: 32px !important; }
    [data-chat-provider-model-picker="true"][data-t3-roster-pad="1"][data-t3-quota-pad="1"] { margin-inline-start: 64px !important; }
    [data-t3sr-hidden="1"], #t3sr [hidden] { display: none !important; }

    #t3sr {
      --bg: var(--popover, #ffffff);
      --surface: var(--card, #f8f8f9);
      --ctrl: rgba(0, 0, 0, 0.035);
      --ctrl-hover: rgba(0, 0, 0, 0.065);
      --hover: var(--accent, rgba(0, 0, 0, 0.045));
      --seg-bg: rgba(0, 0, 0, 0.045);
      --seg-active: #ffffff;
      --seg-shadow: 0 1px 2px rgba(0, 0, 0, 0.08);
      --fg1: var(--popover-foreground, #111113);
      --fg2: var(--muted-foreground, #52525b);
      --fg3: #71717a;
      --line: var(--border, rgba(0, 0, 0, 0.09));
      --line-strong: rgba(0, 0, 0, 0.16);
      --sw-off: rgba(0, 0, 0, 0.16);
      --sw-on: #18181b;
      --sw-knob: #ffffff;
      --shadow: 0 10px 30px rgba(0, 0, 0, 0.12), 0 1px 4px rgba(0, 0, 0, 0.06);
      --warn: #d97706;
      --warn-bg: rgba(217, 119, 6, 0.09);
      --warn-line: rgba(217, 119, 6, 0.28);
      color-scheme: light;
      color: var(--fg1);
      font-family: "BIZ UDPGothic", "Noto Sans JP", "Hiragino Sans", -apple-system, BlinkMacSystemFont, "Inter", sans-serif;
      font-size: 12px;
      line-height: 1.5;
      -webkit-font-smoothing: antialiased;
    }
    #t3sr.dark {
      --bg: var(--popover, #161618);
      --surface: var(--card, #1c1c1f);
      --ctrl: rgba(255, 255, 255, 0.045);
      --ctrl-hover: rgba(255, 255, 255, 0.085);
      --hover: var(--accent, rgba(255, 255, 255, 0.065));
      --seg-bg: rgba(255, 255, 255, 0.055);
      --seg-active: #2a2a2f;
      --seg-shadow: 0 1px 2px rgba(0, 0, 0, 0.35);
      --fg1: var(--popover-foreground, #f2f2f4);
      --fg2: #a1a1aa;
      --fg3: #8c8c96;
      --line: var(--border, rgba(255, 255, 255, 0.095));
      --line-strong: rgba(255, 255, 255, 0.17);
      --sw-off: rgba(255, 255, 255, 0.16);
      --sw-on: #f4f4f5;
      --sw-knob: #141416;
      --shadow: 0 14px 38px rgba(0, 0, 0, 0.56), 0 0 0 1px rgba(255, 255, 255, 0.04);
      --warn: #f59e0b;
      --warn-bg: rgba(245, 158, 11, 0.10);
      --warn-line: rgba(245, 158, 11, 0.30);
      color-scheme: dark;
    }
    #t3sr * { box-sizing: border-box; min-width: 0; }
    #t3sr > * { position: fixed; z-index: 45; pointer-events: auto; }

    /* Native embedded Plugins tab pane inside T3 Settings AppRouteModal */
    #t3sr .t3sr-embed {
      z-index: 2147483000;
      background: var(--background, var(--bg));
      color: var(--fg1);
      display: flex;
      flex-direction: column;
      overflow: hidden;
      pointer-events: auto;
    }
    #t3sr .t3sr-embed-scroll {
      flex: 1;
      overflow-y: auto;
      overscroll-behavior: contain;
      padding: 24px 32px 40px;
    }
    #t3sr .t3sr-embed-inner {
      max-width: 760px;
      margin: 0 auto;
    }
    #t3sr .t3sr-embed-h1 {
      font-size: 18px;
      font-weight: 600;
      letter-spacing: -0.02em;
      margin: 0 0 4px;
      color: var(--fg1);
    }
    #t3sr .t3sr-embed-sub {
      font-size: 12px;
      color: var(--fg2);
      margin: 0 0 18px;
    }
    #t3sr .t3sr-plugin-card {
      border: 1px solid var(--line);
      border-radius: 10px;
      background: var(--surface);
      padding: 12px 14px;
      margin-bottom: 16px;
      display: flex;
      flex-direction: column;
      gap: 10px;
    }
    #t3sr .t3sr-plugin-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
    }
    #t3sr .t3sr-plugin-row + .t3sr-plugin-row {
      padding-top: 10px;
      border-top: 1px solid var(--line);
    }
    #t3sr .t3sr-plugin-name {
      font-size: 13px;
      font-weight: 600;
      color: var(--fg1);
    }
    #t3sr .t3sr-plugin-desc {
      font-size: 11.5px;
      color: var(--fg2);
      margin-top: 2px;
    }
    #t3sr .t3sr-nav-btn {
      z-index: 2147483000;
      pointer-events: auto;
      display: flex;
      align-items: center;
      gap: 8px;
      padding: 0 10px;
      border: 1px solid transparent;
      border-radius: 7px;
      background: var(--sidebar, var(--bg));
      color: var(--fg2);
      font: inherit;
      font-size: 13px;
      font-weight: 500;
      text-align: left;
      cursor: pointer;
      white-space: nowrap;
      overflow: hidden;
      transition: background-color 0.12s ease, color 0.12s ease, border-color 0.12s ease;
    }
    #t3sr .t3sr-nav-btn.is-docked {
      border-color: var(--line);
      box-shadow: 0 -4px 12px rgba(0, 0, 0, 0.12);
    }
    #t3sr .t3sr-nav-btn:hover {
      background: var(--hover);
      color: var(--fg1);
    }
    #t3sr .t3sr-nav-btn[aria-current="page"] {
      background: var(--hover);
      color: var(--fg1);
    }

    /* Composer trigger: matches t3code-quota-plugin 28x28 ghost button */
    #t3sr .t3sr-trigger {
      width: 28px;
      height: 28px;
      padding: 0;
      margin: 0;
      border: none;
      border-radius: 999px;
      background: transparent;
      color: var(--fg1);
      opacity: 0.72;
      display: grid;
      place-items: center;
      cursor: pointer;
      touch-action: manipulation;
      -webkit-tap-highlight-color: transparent;
      transition: background-color 0.14s ease, opacity 0.14s ease;
    }
    #t3sr .t3sr-trigger:hover,
    #t3sr .t3sr-trigger[aria-expanded="true"] {
      background: var(--ctrl-hover);
      opacity: 1;
    }
    #t3sr .t3sr-trigger.is-off {
      opacity: 0.34;
    }
    #t3sr .t3sr-trigger.is-off:hover {
      opacity: 0.65;
    }
    #t3sr .t3sr-trigger.is-alert::after {
      content: "";
      position: absolute;
      right: 4px;
      top: 4px;
      width: 5px;
      height: 5px;
      border-radius: 50%;
      background: var(--warn);
      box-shadow: 0 0 0 1.5px var(--bg);
    }

    /* Popover & Dialog surfaces */
    #t3sr .t3sr-panel {
      background: var(--bg);
      color: var(--fg1);
      border: 1px solid var(--line);
      border-radius: 12px;
      box-shadow: var(--shadow);
      overflow: hidden;
      display: flex;
      flex-direction: column;
      pointer-events: auto;
    }
    #t3sr .t3sr-quick {
      z-index: 2147483001;
      max-height: calc(100dvh - 28px);
    }
    #t3sr .t3sr-quick-scroll {
      overflow-y: auto;
      overscroll-behavior: contain;
    }
    #t3sr .t3sr-banner {
      z-index: 2147483000;
      padding: 10px 12px;
      gap: 8px;
    }
    #t3sr .t3sr-notice {
      z-index: 2147483002;
      bottom: 18px;
      left: 50%;
      transform: translateX(-50%);
      padding: 8px 12px;
      border-radius: 8px;
      font-size: 11.5px;
      max-width: min(420px, 90vw);
    }

    /* Quick popover header */
    #t3sr .t3sr-qhead {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 9px 10px 7px 12px;
    }
    #t3sr .t3sr-qtitle {
      font-size: 12px;
      font-weight: 600;
      color: var(--fg1);
      letter-spacing: -0.01em;
    }
    #t3sr .t3sr-icon-btn {
      width: 24px;
      height: 24px;
      padding: 0;
      border: none;
      border-radius: 6px;
      background: transparent;
      color: var(--fg2);
      display: grid;
      place-items: center;
      cursor: pointer;
      flex: none;
      transition: background-color 0.12s ease, color 0.12s ease;
    }
    #t3sr .t3sr-icon-btn:hover {
      background: var(--hover);
      color: var(--fg1);
    }

    /* Segmented control for global mode */
    #t3sr .t3sr-seg-wrap {
      padding: 0 12px 10px;
    }
    #t3sr .t3sr-seg {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 2px;
      padding: 2px;
      border-radius: 7px;
      background: var(--seg-bg);
      border: 1px solid var(--line);
    }
    #t3sr .t3sr-seg button {
      height: 24px;
      border: none;
      border-radius: 5px;
      background: transparent;
      color: var(--fg2);
      font: inherit;
      font-size: 11.5px;
      font-weight: 500;
      cursor: pointer;
      transition: background-color 0.12s ease, color 0.12s ease;
    }
    #t3sr .t3sr-seg button:hover {
      color: var(--fg1);
    }
    #t3sr .t3sr-seg button.is-active {
      background: var(--seg-active);
      color: var(--fg1);
      box-shadow: var(--seg-shadow);
    }

    /* Quick role list */
    #t3sr .t3sr-qlist {
      border-top: 1px solid var(--line);
      padding: 2px 12px 6px;
    }
    #t3sr .t3sr-qrole {
      padding: 8px 0;
    }
    #t3sr .t3sr-qrole + .t3sr-qrole {
      border-top: 1px solid var(--line);
    }
    #t3sr .t3sr-qrole.is-dim .t3sr-qrole-meta {
      opacity: 0.45;
    }
    #t3sr .t3sr-qrole-top {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
    }
    #t3sr .t3sr-qrole-meta {
      display: inline-flex;
      align-items: center;
      gap: 5px;
      min-width: 0;
      max-width: 65%;
      color: var(--fg2);
      font-size: 11.5px;
    }
    #t3sr .t3sr-mname {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      color: var(--fg1);
      font-weight: 450;
    }
    #t3sr .t3sr-pct {
      font-variant-numeric: tabular-nums;
      color: var(--fg3);
      font-size: 11px;
      flex: none;
    }
    #t3sr .t3sr-qrole-pool {
      margin-top: 4px;
      padding-left: 34px;
      font-size: 10.5px;
      color: var(--fg3);
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    #t3sr .t3sr-qrole-ctl {
      margin-top: 5px;
      padding-left: 34px;
    }

    /* Quick footer native menu action */
    #t3sr .t3sr-qfoot {
      border-top: 1px solid var(--line);
      padding: 4px;
    }
    #t3sr .t3sr-menu-item {
      width: 100%;
      height: 30px;
      padding: 0 8px;
      border: none;
      border-radius: 7px;
      background: transparent;
      color: var(--fg2);
      font: inherit;
      font-size: 11.5px;
      font-weight: 500;
      display: flex;
      align-items: center;
      justify-content: space-between;
      cursor: pointer;
      transition: background-color 0.12s ease, color 0.12s ease;
    }
    #t3sr .t3sr-menu-item:hover {
      background: var(--hover);
      color: var(--fg1);
    }

    /* Minimal monochrome Tier badge (zero tint slop) */
    #t3sr .t3sr-tier {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 16px;
      height: 16px;
      border-radius: 4px;
      border: 1px solid var(--line-strong);
      color: var(--fg2);
      font-size: 10px;
      font-weight: 600;
      line-height: 1;
      flex: none;
    }
    #t3sr .t3sr-tier[data-tier="S"] {
      color: var(--fg1);
      border-color: var(--fg2);
    }

    /* Minimal monochrome switch */
    #t3sr .t3sr-toggle {
      display: inline-flex;
      align-items: center;
      gap: 7px;
      cursor: pointer;
      user-select: none;
      margin: 0;
    }
    #t3sr .t3sr-toggle.is-disabled {
      opacity: 0.42;
      cursor: default;
    }
    #t3sr .t3sr-toggle-lbl {
      font-size: 12px;
      color: var(--fg1);
      white-space: nowrap;
    }
    #t3sr .t3sr-sw {
      appearance: none;
      -webkit-appearance: none;
      position: relative;
      width: 28px;
      height: 16px;
      border-radius: 999px;
      border: 1px solid transparent;
      background: var(--sw-off);
      margin: 0;
      padding: 0;
      flex: none;
      cursor: pointer;
      transition: background-color 0.14s ease;
    }
    #t3sr .t3sr-sw::after {
      content: "";
      position: absolute;
      top: 1px;
      left: 1px;
      width: 12px;
      height: 12px;
      border-radius: 50%;
      background: var(--sw-knob);
      transition: transform 0.14s ease;
    }
    #t3sr .t3sr-sw:checked {
      background: var(--sw-on);
    }
    #t3sr .t3sr-sw:checked::after {
      transform: translateX(12px);
    }
    #t3sr .t3sr-sw-sm {
      width: 24px;
      height: 14px;
    }
    #t3sr .t3sr-sw-sm::after {
      width: 10px;
      height: 10px;
    }
    #t3sr .t3sr-sw-sm:checked::after {
      transform: translateX(10px);
    }
    #t3sr .t3sr-sw:disabled { cursor: default; }

    /* Form controls */
    #t3sr .t3sr-field {
      display: flex;
      flex-direction: column;
      gap: 4px;
      flex: 1 1 150px;
      margin: 0;
    }
    #t3sr .t3sr-field-lbl {
      font-size: 11px;
      color: var(--fg2);
      font-weight: 500;
    }
    #t3sr .t3sr-input,
    #t3sr .t3sr-select,
    #t3sr .t3sr-textarea {
      width: 100%;
      border: 1px solid var(--line);
      border-radius: 6px;
      background: var(--ctrl);
      color: var(--fg1);
      font: inherit;
      font-size: 12px;
      padding: 5px 8px;
      outline: none;
      transition: border-color 0.12s ease, background-color 0.12s ease;
    }
    #t3sr .t3sr-select-sm {
      height: 26px;
      font-size: 11.5px;
      padding: 0 24px 0 8px;
      color: var(--fg2);
    }
    #t3sr .t3sr-select-sm:hover,
    #t3sr .t3sr-select-sm:focus {
      color: var(--fg1);
    }
    #t3sr .t3sr-input:hover,
    #t3sr .t3sr-select:hover,
    #t3sr .t3sr-textarea:hover {
      border-color: var(--line-strong);
    }
    #t3sr .t3sr-input:focus,
    #t3sr .t3sr-select:focus,
    #t3sr .t3sr-textarea:focus {
      border-color: var(--fg2);
      background: var(--bg);
    }
    #t3sr .t3sr-textarea {
      resize: vertical;
      min-height: 76px;
      line-height: 1.5;
    }
    #t3sr option {
      background: var(--bg);
      color: var(--fg1);
    }
    #t3sr .t3sr-btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 5px;
      height: 28px;
      padding: 0 11px;
      border-radius: 6px;
      border: 1px solid var(--line);
      background: var(--ctrl);
      color: var(--fg1);
      font: inherit;
      font-size: 11.5px;
      font-weight: 500;
      cursor: pointer;
      white-space: nowrap;
      transition: background-color 0.12s ease, border-color 0.12s ease;
    }
    #t3sr .t3sr-btn:hover {
      background: var(--ctrl-hover);
      border-color: var(--line-strong);
    }
    #t3sr .t3sr-btn-primary {
      background: var(--fg1);
      color: var(--bg);
      border-color: transparent;
    }
    #t3sr .t3sr-btn-primary:hover {
      opacity: 0.88;
      background: var(--fg1);
    }
    #t3sr .t3sr-btn-ghost {
      background: transparent;
      border-color: transparent;
      color: var(--fg2);
    }
    #t3sr .t3sr-btn-ghost:hover {
      background: var(--hover);
      color: var(--fg1);
      border-color: transparent;
    }
    #t3sr .t3sr-btn:disabled,
    #t3sr .t3sr-chip:disabled {
      opacity: 0.42;
      cursor: default;
    }

    /* Role chip toggles in Model details */
    #t3sr .t3sr-chip {
      height: 24px;
      padding: 0 9px;
      border-radius: 6px;
      border: 1px solid var(--line);
      background: transparent;
      color: var(--fg3);
      font: inherit;
      font-size: 11px;
      font-weight: 500;
      cursor: pointer;
      transition: background-color 0.12s ease, border-color 0.12s ease, color 0.12s ease;
    }
    #t3sr .t3sr-chip.is-on {
      background: var(--ctrl-hover);
      border-color: var(--line-strong);
      color: var(--fg1);
    }
    #t3sr .t3sr-chip:hover {
      border-color: var(--fg2);
      color: var(--fg1);
    }

    /* Warning box (exception-only amber) */
    #t3sr .t3sr-warn {
      margin: 0 12px 8px;
      padding: 7px 9px;
      border-radius: 7px;
      border: 1px solid var(--warn-line);
      background: var(--warn-bg);
      color: var(--fg1);
      font-size: 11.5px;
      line-height: 1.45;
      white-space: pre-wrap;
    }
    #t3sr .t3sr-banner .t3sr-warn {
      margin: 0;
    }

    /* Full Settings Dialog */
    #t3sr dialog.t3sr-panel {
      z-index: 2147483001;
      pointer-events: auto;
      margin: 0;
      inset: auto;
      max-width: none;
      max-height: none;
      padding: 0;
    }
    #t3sr dialog[open] { display: flex; }
    #t3sr dialog::backdrop { background: rgba(0, 0, 0, 0.48); }

    #t3sr .t3sr-dhead {
      padding: 14px 16px 0;
      border-bottom: 1px solid var(--line);
      flex: none;
    }
    #t3sr .t3sr-dhead-top {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      margin-bottom: 10px;
    }
    #t3sr .t3sr-dtitle {
      font-size: 14px;
      font-weight: 600;
      letter-spacing: -0.01em;
    }
    #t3sr .t3sr-tabs {
      display: flex;
      gap: 16px;
      overflow-x: auto;
    }
    #t3sr .t3sr-tab {
      position: relative;
      padding: 6px 0 9px;
      border: none;
      background: transparent;
      color: var(--fg2);
      font: inherit;
      font-size: 12px;
      font-weight: 500;
      cursor: pointer;
      white-space: nowrap;
      transition: color 0.12s ease;
    }
    #t3sr .t3sr-tab:hover { color: var(--fg1); }
    #t3sr .t3sr-tab.is-active { color: var(--fg1); }
    #t3sr .t3sr-tab.is-active::after {
      content: "";
      position: absolute;
      left: 0;
      right: 0;
      bottom: 0;
      height: 2px;
      background: var(--fg1);
      border-radius: 1px;
    }
    #t3sr .t3sr-dbody {
      padding: 14px 16px 18px;
      overflow-y: auto;
      overscroll-behavior: contain;
      flex: 1;
    }
    #t3sr .t3sr-status {
      font-size: 11.5px;
      color: var(--warn);
      margin-left: auto;
    }

    /* Settings layout utilities */
    #t3sr .t3sr-row {
      display: flex;
      align-items: center;
      flex-wrap: wrap;
      gap: 8px;
    }
    #t3sr .t3sr-between {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
    }
    #t3sr .t3sr-toolbar {
      display: flex;
      align-items: center;
      gap: 10px;
      margin-bottom: 12px;
      flex-wrap: wrap;
    }
    #t3sr .t3sr-toolbar .t3sr-input {
      flex: 1 1 200px;
    }
    #t3sr .t3sr-group {
      border: 1px solid var(--line);
      border-radius: 9px;
      margin-bottom: 10px;
      overflow: hidden;
      background: var(--surface);
    }
    #t3sr .t3sr-group > summary {
      list-style: none;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      padding: 9px 12px;
      cursor: pointer;
      user-select: none;
      font-weight: 600;
      font-size: 12px;
    }
    #t3sr .t3sr-group > summary::-webkit-details-marker { display: none; }
    #t3sr .t3sr-group > summary:hover { background: var(--hover); }
    #t3sr .t3sr-group-body {
      border-top: 1px solid var(--line);
      background: var(--bg);
    }
    #t3sr .t3sr-count {
      font-variant-numeric: tabular-nums;
      color: var(--fg3);
      font-weight: 400;
      font-size: 11px;
      margin-left: 6px;
    }
    #t3sr .t3sr-mrow {
      padding: 8px 12px;
    }
    #t3sr .t3sr-mrow + .t3sr-mrow {
      border-top: 1px solid var(--line);
    }
    #t3sr .t3sr-mrow-main {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      flex-wrap: wrap;
    }
    #t3sr .t3sr-mrow-info {
      display: flex;
      align-items: center;
      gap: 7px;
      min-width: 0;
      flex: 1 1 180px;
    }
    #t3sr .t3sr-mrow-ctl {
      display: flex;
      align-items: center;
      gap: 12px;
      flex-wrap: wrap;
    }
    #t3sr .t3sr-msub {
      margin-top: 8px;
      padding: 9px 10px;
      border-radius: 7px;
      border: 1px solid var(--line);
      background: var(--surface);
      display: flex;
      flex-direction: column;
      gap: 8px;
    }
    #t3sr .t3sr-sub-details {
      margin-top: 6px;
    }
    #t3sr .t3sr-sub-details > summary {
      cursor: pointer;
      font-size: 11px;
      color: var(--fg2);
      user-select: none;
      list-style: none;
      display: inline-flex;
      align-items: center;
      gap: 4px;
    }
    #t3sr .t3sr-sub-details > summary::-webkit-details-marker { display: none; }
    #t3sr .t3sr-sub-details > summary:hover { color: var(--fg1); }
    #t3sr .t3sr-sub-details > summary::before {
      content: "▸";
      font-size: 10px;
      transition: transform 0.12s ease;
    }
    #t3sr .t3sr-sub-details[open] > summary::before {
      transform: rotate(90deg);
    }
    #t3sr .t3sr-section {
      padding: 12px 0;
      border-top: 1px solid var(--line);
      display: flex;
      flex-direction: column;
      gap: 10px;
    }
    #t3sr .t3sr-section:first-child {
      border-top: none;
      padding-top: 0;
    }
    #t3sr .t3sr-sec-title {
      font-size: 12px;
      font-weight: 600;
      color: var(--fg1);
    }
    #t3sr .t3sr-muted {
      font-size: 11px;
      color: var(--fg2);
    }
    #t3sr .t3sr-pool-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
      gap: 8px;
    }
    #t3sr .t3sr-pool-card {
      padding: 8px 10px;
      border-radius: 7px;
      border: 1px solid var(--line);
      background: var(--surface);
    }
    #t3sr .t3sr-pool-name {
      font-size: 11.5px;
      font-weight: 600;
      margin-bottom: 2px;
    }
    #t3sr .t3sr-pool-vals {
      font-size: 11px;
      color: var(--fg2);
      font-variant-numeric: tabular-nums;
    }
    #t3sr .t3sr-prev-card {
      padding: 10px 12px;
      border: 1px solid var(--line);
      border-radius: 8px;
      background: var(--surface);
      display: flex;
      flex-direction: column;
      gap: 6px;
      margin-bottom: 8px;
    }
    #t3sr .t3sr-prev-alt {
      display: flex;
      align-items: center;
      gap: 7px;
      font-size: 11px;
      color: var(--fg2);
      padding-top: 4px;
      border-top: 1px solid var(--line);
    }
    #t3sr .t3sr-footer-bar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      margin-top: 12px;
      padding-top: 12px;
      border-top: 1px solid var(--line);
    }

    /* Subagents Panel (right slide-over drawer) & subtle edge badge */
    #t3sr .t3sr-sa-badge {
      z-index: 2147482999;
      right: 12px;
      bottom: 64px;
      height: 28px;
      padding: 0 10px;
      border-radius: 999px;
      border: 1px solid var(--line-strong);
      background: var(--bg);
      color: var(--fg2);
      box-shadow: var(--shadow);
      display: inline-flex;
      align-items: center;
      gap: 6px;
      font: inherit;
      font-size: 11.5px;
      font-weight: 500;
      cursor: pointer;
      touch-action: manipulation;
      transition: background-color 0.12s ease, color 0.12s ease, border-color 0.12s ease;
    }
    #t3sr .t3sr-sa-badge:hover,
    #t3sr .t3sr-sa-badge[aria-expanded="true"] {
      background: var(--surface);
      color: var(--fg1);
      border-color: var(--fg2);
    }
    #t3sr .t3sr-sa-badge.is-running {
      color: var(--fg1);
      border-color: rgba(16, 185, 129, 0.45);
    }
    #t3sr .t3sr-sa-dot {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: #10b981;
      flex: none;
      animation: t3sr-pulse 1.5s ease-in-out infinite;
    }
    @keyframes t3sr-pulse {
      0%, 100% { opacity: 1; }
      50% { opacity: 0.45; }
    }
    #t3sr .t3sr-sa-backdrop {
      inset: 0;
      background: rgba(0,0,0,.38);
      z-index: 2147483000;
      touch-action: none;
    }
    #t3sr .t3sr-sa-drawer {
      height: 100dvh;
      box-sizing: border-box;
      padding: env(safe-area-inset-top) env(safe-area-inset-right) env(safe-area-inset-bottom) env(safe-area-inset-left);
      z-index: 2147483001;
      top: 0;
      right: 0;
      bottom: 0;
      width: min(390px, 100vw);
      border-radius: 0;
      border-top: none;
      border-right: none;
      border-bottom: none;
      border-left: 1px solid var(--line);
      display: flex;
      flex-direction: column;
      background: var(--bg);
      box-shadow: -8px 0 32px rgba(0, 0, 0, 0.18);
    }
    #t3sr.dark .t3sr-sa-drawer {
      box-shadow: -10px 0 36px rgba(0, 0, 0, 0.52);
    }
    #t3sr .t3sr-sa-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      padding: 12px 12px 10px 14px;
      border-bottom: 1px solid var(--line);
      flex: none;
    }
    #t3sr .t3sr-sa-filters {
      display: flex;
      align-items: center;
      gap: 4px;
      padding: 8px 12px;
      border-bottom: 1px solid var(--line);
      flex: none;
      overflow-x: auto;
    }
    #t3sr .t3sr-sa-filter {
      height: 24px;
      padding: 0 9px;
      border-radius: 999px;
      border: 1px solid var(--line);
      background: transparent;
      color: var(--fg2);
      font: inherit;
      font-size: 11px;
      font-weight: 500;
      cursor: pointer;
      white-space: nowrap;
      transition: background-color 0.12s ease, color 0.12s ease, border-color 0.12s ease;
    }
    #t3sr .t3sr-sa-filter:hover {
      color: var(--fg1);
      border-color: var(--line-strong);
    }
    #t3sr .t3sr-sa-filter.is-active {
      background: var(--fg1);
      color: var(--bg);
      border-color: transparent;
    }
    #t3sr .t3sr-sa-body {
      min-height: 0;
      flex: 1;
      overflow-y: auto;
      overscroll-behavior: contain;
      padding: 10px 12px 20px;
      display: flex;
      flex-direction: column;
      gap: 12px;
    }
    #t3sr .t3sr-sa-group {
      flex: none;
      border: 1px solid var(--line);
      border-radius: 9px;
      background: var(--surface);
      overflow: hidden;
    }
    #t3sr .t3sr-sa-ghead {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      padding: 7px 10px;
      border-bottom: 1px solid var(--line);
      font-size: 11px;
      font-weight: 600;
      color: var(--fg2);
      background: var(--ctrl);
    }
    #t3sr .t3sr-sa-glink {
      color: var(--fg1);
      text-decoration: none;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      min-width: 0;
    }
    #t3sr .t3sr-sa-glink:hover { text-decoration: underline; }
    #t3sr .t3sr-sa-item {
      flex: none;
      display: block;
      padding: 9px 10px;
      text-decoration: none;
      color: inherit;
      background: var(--bg);
      transition: background-color 0.12s ease;
    }
    #t3sr .t3sr-sa-item + .t3sr-sa-item {
      border-top: 1px solid var(--line);
    }
    #t3sr .t3sr-sa-item:hover {
      background: var(--hover);
    }
    #t3sr .t3sr-sa-itop {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
    }
    #t3sr .t3sr-sa-title {
      font-size: 12px;
      font-weight: 500;
      color: var(--fg1);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      min-width: 0;
    }
    #t3sr .t3sr-sa-st {
      font-size: 10px;
      font-weight: 600;
      padding: 1px 6px;
      border-radius: 999px;
      border: 1px solid var(--line-strong);
      color: var(--fg2);
      flex: none;
      text-transform: lowercase;
    }
    #t3sr .t3sr-sa-st[data-status="running"],
    #t3sr .t3sr-sa-st[data-status="starting"],
    #t3sr .t3sr-sa-st[data-status="queued"],
    #t3sr .t3sr-sa-st[data-status="preparing"] {
      color: #059669;
      border-color: rgba(16, 185, 129, 0.45);
      background: rgba(16, 185, 129, 0.08);
    }
    #t3sr.dark .t3sr-sa-st[data-status="running"],
    #t3sr.dark .t3sr-sa-st[data-status="starting"],
    #t3sr.dark .t3sr-sa-st[data-status="queued"],
    #t3sr.dark .t3sr-sa-st[data-status="preparing"] {
      color: #34d399;
    }
    #t3sr .t3sr-sa-st[data-status="failed"],
    #t3sr .t3sr-sa-st[data-status="error"] {
      color: #dc2626;
      border-color: rgba(220, 38, 38, 0.4);
      background: rgba(220, 38, 38, 0.08);
    }
    #t3sr.dark .t3sr-sa-st[data-status="failed"],
    #t3sr.dark .t3sr-sa-st[data-status="error"] {
      color: #f87171;
    }
    #t3sr .t3sr-sa-meta {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      margin-top: 3px;
      font-size: 10.5px;
      color: var(--fg3);
    }
    #t3sr .t3sr-sa-model {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      min-width: 0;
    }
    #t3sr .t3sr-sa-time {
      flex: none;
      font-variant-numeric: tabular-nums;
    }
    #t3sr .t3sr-sa-preview {
      margin-top: 4px;
      font-size: 11px;
      color: var(--fg2);
      line-height: 1.4;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }
    @media (width < 768px) {
      #t3sr .t3sr-sa-badge {
        top: var(--t3ux-tools-top, max(60px, env(safe-area-inset-top)));
        right: calc(84px + env(safe-area-inset-right));
        bottom: auto;
        height: 44px;
        max-width: min(142px, 42vw);
        overflow: hidden;
      }
      html[data-t3ux-tools-hidden] #t3sr .t3sr-sa-badge,
      #t3sr .t3sr-sa-badge[aria-expanded="true"] { display: none; }
      #t3sr .t3sr-sa-head button, #t3sr .t3sr-sa-filter, #t3sr .t3sr-sa-glink {
        min-height: 44px;
        min-width: 44px;
        line-height: 44px;
      }
      #t3sr .t3sr-sa-filter { flex: none; }
      #t3sr .t3sr-sa-item { min-height: 44px; padding-block: 12px; }
    }
    #t3sr .t3sr-sa-foot {
      padding: 6px 12px;
      border-top: 1px solid var(--line);
      font-size: 10.5px;
      color: var(--fg3);
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      flex: none;
    }
  ` });

  const trigger = iconBtn("サブエージェント設定", ICON_ROSTER, () => setQuick(quick.hidden), "t3sr-trigger");
  trigger.setAttribute("aria-haspopup", "dialog");

  const embed = box("t3sr-embed");
  const embedScroll = box("t3sr-embed-scroll");
  const embedInner = box("t3sr-embed-inner");
  embedScroll.append(embedInner);
  embed.append(embedScroll);

  const navBtn = el("button", { type: "button", className: "t3sr-nav-btn", onclick: e => {
    e.preventDefault();
    e.stopPropagation();
    openPluginTab();
  } });
  navBtn.innerHTML = ICON_PLUG + '<span class="t3sr-nav-lbl">プラグイン</span>';

  const quick = box("t3sr-panel t3sr-quick");
  const banner = box("t3sr-panel t3sr-banner");
  const notice = box("t3sr-panel t3sr-notice");
  const saBadge = el("button", {
    type: "button",
    className: "t3sr-sa-badge",
    onclick: () => setSubagentsOpen(saDrawer.hidden),
    title: "サブエージェント一覧"
  });
  saBadge.setAttribute("aria-label", "サブエージェント一覧");
  saBadge.setAttribute("aria-expanded", "false");
  const saBackdrop = box("t3sr-sa-backdrop");
  saBackdrop.hidden = true;
  const saDrawer = box("t3sr-panel t3sr-sa-drawer");
  saDrawer.setAttribute("role", "dialog");
  saDrawer.setAttribute("aria-label", "サブエージェント一覧");
  const dialog = el("dialog", { className: "t3sr-panel" });
  const body = box("t3sr-dbody");
  quick.setAttribute("role", "dialog");
  notice.setAttribute("role", "status");
  for (const node of [quick, dialog]) node.setAttribute("aria-label", "サブエージェント設定");
  for (const node of [trigger, navBtn, embed, quick, banner, notice, saBadge, saDrawer]) node.hidden = true;
  root.append(trigger, navBtn, embed, quick, banner, notice, saBadge, saBackdrop, saDrawer, dialog);

  let state, base, online = false, loading = false, saving = false, revision = 0;
  let anchor, tab = 0, draft, originalConfig, dirty = false, search = "", onlySubagent = false, previewId = 0, noticeTimer;
  let pluginTabActive = false;
  let saData = null, saFilter = "all", saTimer = null, saLoading = false;

  const providers = () => state?.catalog?.providers || [];
  const models = () => providers().flatMap(p => p.models || []);
  const key = m => m ? m.providerInstanceId + "::" + (m.slug ?? m.model) : "";
  const ref = m => m ? { providerInstanceId: m.providerInstanceId, model: m.slug } : null;
  const byKey = k => models().find(m => key(m) === k);
  const pct = n => Number.isFinite(n) ? Math.round(n * 10) / 10 + "%" : "—";
  const windows = p => "5h " + pct(p.fiveHourPct) + " · 1w " + pct(p.weeklyPct)
    + (p.monthlyPct != null ? " · 1m " + pct(p.monthlyPct) : "");
  const alerts = () => (state?.config?.enabled !== false && state?.windDown?.enabled) ? state.windDown.triggeredPools || [] : [];
  const pluginEnabled = () => state?.config?.enabled !== false;

  function tierBadge(t) {
    const s = span("t3sr-tier", t || "—");
    if (t) s.dataset.tier = t;
    return s;
  }

  function message(text) {
    const node = pluginTabActive ? embedInner.querySelector(".t3sr-status")
      : dialog.open ? dialog.querySelector(".t3sr-status") : notice;
    if (!node) return;
    node.hidden = false;
    node.textContent = text;
    clearTimeout(noticeTimer);
    noticeTimer = setTimeout(() => { node.hidden = true; }, 4500);
  }

  async function request(url, method = "GET", data) {
    const response = await fetch(url, {
      method,
      cache: "no-store",
      signal: AbortSignal.timeout(8000),
      ...(data === undefined ? {} : { headers: { "Content-Type": "application/json" }, body: JSON.stringify(data) })
    });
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
      if (!saData && state?.subagents) saData = state.subagents;
      else if (!online && snapshot?.subagents) saData = snapshot.subagents;
      if (!quick.hidden) renderQuick();
      if (!saDrawer.hidden) renderSubagents();
      if ((dialog.open || pluginTabActive) && !dirty && (!draft || dialog.dataset.online !== String(online))) renderSettings(true);
      schedule();
    } finally {
      loading = false;
    }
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
      if (dialog.open || pluginTabActive) renderSettings(true);
      if (!quick.hidden) renderQuick();
      schedule();
    } catch (error) {
      if (!quick.hidden) renderQuick();
      if ((dialog.open || pluginTabActive) && !dirty) renderSettings(true);
      message("保存できませんでした: " + error.message);
    } finally {
      saving = body.inert = quick.inert = false;
    }
  }

  function rule(m) {
    const p = state.config.providerRules?.[m.providerInstanceId] || {};
    const r = state.config.modelRules?.[m.key || key(m)] || {};
    const visible = p.visible !== false && r.visible !== false;
    return {
      visible,
      allowed: visible && p.allowSubagent !== false && r.allowSubagent !== false,
      disabled: r.disabledRoles || []
    };
  }

  function choices(role) {
    return models().filter(m => {
      const r = rule(m);
      return role ? r.allowed && !r.disabled.includes(role.id) : r.visible;
    }).map(m => [key(m), m.providerName + " / " + (m.name || m.slug)]);
  }

  function modelMeta(target, result = {}) {
    if (!target) return span("t3sr-qrole-meta", span("t3sr-pct", result.reason ? "候補なし" : "—"));
    const m = byKey(key(target));
    const rem = result.quotaRemainingPct ?? target.quotaRemainingPct ?? m?.quotaRemainingPct;
    return span("t3sr-qrole-meta",
      tierBadge(target.tier || result.tier || m?.profile?.tier),
      span("t3sr-mname", target.modelName || m?.name || target.model),
      Number.isFinite(rem) ? span("t3sr-pct", pct(rem)) : null
    );
  }

  function setQuick(open) {
    quick.hidden = !open;
    trigger.setAttribute("aria-expanded", String(open));
    if (open) { renderQuick(); schedule(); }
  }

  function renderQuick() {
    const head = box("t3sr-qhead",
      span("t3sr-qtitle", "サブエージェント"),
      iconBtn("閉じる", ICON_CLOSE, () => setQuick(false))
    );
    if (!state) {
      quick.replaceChildren(head, box("t3sr-qlist",
        box("t3sr-row", span("t3sr-muted", "設定を取得できません。"), btn("再試行", refresh))));
      return;
    }
    const scroll = box("t3sr-quick-scroll");
    for (const a of alerts()) {
      scroll.append(box("t3sr-warn", (a.label || a.pool) + "  " + windows(a)));
    }
    if (!online) {
      scroll.append(box("t3sr-warn", "オフライン（読み取り専用）"));
    }

    const controls = box("");
    controls.inert = !online;
    const patch = data => save("quick", data);

    const isOff = state.config.globalMode === "off";
    const seg = box("t3sr-seg",
      el("button", {
        type: "button",
        className: !isOff ? "is-active" : "",
        onclick: () => patch({ globalMode: "auto" })
      }, "Auto（自動）"),
      el("button", {
        type: "button",
        className: isOff ? "is-active" : "",
        onclick: () => patch({ globalMode: "off" })
      }, "Off（停止）")
    );
    controls.append(box("t3sr-seg-wrap", seg));

    const qlist = box("t3sr-qlist");
    for (const r of state.config.roles.filter(r => r.showInQuick)) {
      const result = state.resolved?.[r.id];
      const pool = result?.candidatePool || result?.tierRepresentatives || [];
      const isFlex = r.selectionMode === "auto";
      const options = [["", "Auto（候補プールから柔軟選択）"], ...choices(r)];
      if (r.selectionMode === "priority") options.unshift(["priority", "優先順位"]);
      const selVal = r.selectionMode === "pinned" ? key(r.pinned) : r.selectionMode === "priority" ? "priority" : "";
      const sel = selectField("", selVal, options, k => patch(
        k === "priority"
          ? { roleId: r.id, selectionMode: "priority" }
          : { roleId: r.id, selectionMode: k ? "pinned" : "auto", pinned: ref(byKey(k)) }
      ), true);
      sel.setAttribute("aria-label", r.name + " のモデル");

      let metaEl;
      if (isOff || !r.enabled || !result?.target) {
        metaEl = span("t3sr-qrole-meta", span("t3sr-pct", isOff || !r.enabled ? "停止" : "候補なし"));
      } else if (isFlex && pool.length > 1) {
        const extra = Math.max(0, (result.eligibleCount || pool.length) - 1);
        metaEl = span("t3sr-qrole-meta",
          tierBadge(result.tier),
          span("t3sr-mname", result.target.modelName || result.target.model),
          span("t3sr-pct", "+" + extra + "候補")
        );
        metaEl.title = pool.map(c => `[${c.tier}] ${c.modelName} (${pct(c.quotaRemainingPct)})`).join("\n");
      } else {
        metaEl = modelMeta(result.target, result);
      }

      const poolPreview = (!isOff && r.enabled && isFlex && pool.length > 1)
        ? box("t3sr-qrole-pool", "候補: " + pool.slice(0, 3).map(c => c.modelName).join(" / ") + (pool.length > 3 ? " …" : ""))
        : null;

      qlist.append(box("t3sr-qrole" + (isOff || !r.enabled ? " is-dim" : ""),
        box("t3sr-qrole-top",
          sw(r.name, r.enabled, roleEnabled => patch({ roleId: r.id, roleEnabled }), false, true),
          metaEl
        ),
        poolPreview,
        box("t3sr-qrole-ctl", sel)
      ));
    }
    controls.append(qlist);
    scroll.append(controls);

    const runningNow = currentSubagents().runningCount || 0;
    const saBtn = el("button", { type: "button", className: "t3sr-menu-item", onclick: () => { setQuick(false); setSubagentsOpen(true); } },
      span("", runningNow > 0 ? `サブエージェント一覧（稼働 ${runningNow}）` : "サブエージェント一覧"),
      span("", "")
    );
    saBtn.lastChild.innerHTML = ICON_ARROW;
    const footBtn = el("button", { type: "button", className: "t3sr-menu-item", onclick: openSettings },
      span("", "詳細設定を開く"),
      span("", "")
    );
    footBtn.lastChild.innerHTML = ICON_ARROW;
    quick.replaceChildren(head, scroll, box("t3sr-qfoot", saBtn, footBtn));
  }

  const isRunningStatus = st => /^(running|starting|queued|preparing)$/i.test(st || "");
  const isFailedStatus = st => /^(failed|error|cancelled|interrupted)$/i.test(st || "");
  const currentSubagents = () => saData || state?.subagents || { environmentId: "", runningCount: 0, totalCount: 0, items: [] };

  function fmtDuration(ms) {
    if (!Number.isFinite(ms) || ms < 0) return "";
    const sec = Math.floor(ms / 1000);
    if (sec < 60) return sec + "s";
    const min = Math.floor(sec / 60);
    if (min < 60) return min + "m " + (sec % 60) + "s";
    const hr = Math.floor(min / 60);
    return hr + "h " + (min % 60) + "m";
  }

  function fmtTime(iso) {
    if (!iso) return "";
    const t = Date.parse(iso);
    if (!Number.isFinite(t)) return "";
    const d = new Date(t);
    return String(d.getHours()).padStart(2, "0") + ":" + String(d.getMinutes()).padStart(2, "0");
  }

  function threadHref(envId, threadId) {
    if (!envId || !threadId) return "";
    return "/" + encodeURIComponent(envId) + "/" + encodeURIComponent(threadId);
  }

  function navigateToThread(href) {
    if (!href) return;
    history.pushState({}, "", href);
    window.dispatchEvent(new PopStateEvent("popstate"));
    setSubagentsOpen(false);
  }

  async function refreshSubagents(force = false) {
    if (saLoading) return;
    saLoading = true;
    try {
      if (online && base) {
        const data = await request(base + "/api/subagents" + (force ? "?refresh=1" : "")).catch(() => null);
        if (data && Array.isArray(data.items)) {
          saData = data;
          if (!saDrawer.hidden) renderSubagents();
          updateSubagentBadge();
          return;
        }
      }
      const snapshot = await request("/t3-subagent-roster-state.json?_=" + Date.now()).catch(() => null);
      if (snapshot?.subagents && Array.isArray(snapshot.subagents.items)) {
        saData = snapshot.subagents;
        if (!saDrawer.hidden) renderSubagents();
        updateSubagentBadge();
      }
    } finally {
      saLoading = false;
    }
  }

  function setSubagentsOpen(open) {
    if (open && !pluginEnabled()) return;
    saBackdrop.hidden = saDrawer.hidden = !open;
    saBadge.setAttribute("aria-expanded", String(open));
    if (saTimer) { clearInterval(saTimer); saTimer = null; }
    if (open) {
      renderSubagents();
      void refreshSubagents(true);
      saTimer = setInterval(() => {
        if (!saDrawer.hidden && !document.hidden) void refreshSubagents(false);
      }, 5000);
    }
    schedule();
  }

  function updateSubagentBadge() {
    if (!pluginEnabled() || dialog.open || pluginTabActive) {
      saBadge.hidden = true;
      if (!saDrawer.hidden && !pluginEnabled()) setSubagentsOpen(false);
      return;
    }
    const data = currentSubagents();
    const running = data.runningCount || 0;
    saBadge.hidden = false;
    saBadge.classList.toggle("is-running", running > 0);
    if (saBadge.dataset.running === String(running)) return;
    saBadge.dataset.running = String(running);
    saBadge.innerHTML = (running > 0 ? '<span class="t3sr-sa-dot"></span>' : ICON_ACTIVITY)
      + '<span>' + (running > 0 ? `Subagents ${running}` : 'Subagents') + '</span>';
    saBadge.title = running > 0 ? `稼働中のサブエージェント: ${running} 件` : "サブエージェント一覧";
  }

  function renderSubagents(resetScroll = false) {
    const data = currentSubagents();
    const envId = data.environmentId || "";
    const allItems = Array.isArray(data.items) ? data.items : [];
    const filtered = allItems.filter(it => {
      const st = (it.status || "").toLowerCase();
      if (saFilter === "running") return isRunningStatus(st);
      if (saFilter === "completed") return st === "completed";
      if (saFilter === "failed") return isFailedStatus(st);
      return true;
    });

    const groups = [];
    const gmap = new Map();
    for (const it of filtered) {
      const tid = it.threadId || "";
      let g = gmap.get(tid);
      if (!g) {
        g = { threadId: tid, parentTitle: it.parentTitle || tid || "（親スレッド不明）", running: 0, items: [] };
        gmap.set(tid, g);
        groups.push(g);
      }
      if (isRunningStatus(it.status)) g.running++;
      g.items.push(it);
    }

    const head = box("t3sr-sa-head",
      box("t3sr-row",
        span("t3sr-qtitle", "Subagents"),
        data.runningCount > 0 ? span("t3sr-pct", `稼働 ${data.runningCount}`) : null
      ),
      box("t3sr-row",
        iconBtn("更新", ICON_REFRESH, () => void refreshSubagents(true)),
        iconBtn("閉じる", ICON_CLOSE, () => setSubagentsOpen(false))
      )
    );

    const filterDefs = [
      ["all", "All"],
      ["running", "Running"],
      ["completed", "Completed"],
      ["failed", "Failed"]
    ];
    const filters = box("t3sr-sa-filters", ...filterDefs.map(([k, lbl]) => el("button", {
      type: "button",
      className: "t3sr-sa-filter" + (saFilter === k ? " is-active" : ""),
      onclick: () => { saFilter = k; renderSubagents(true); }
    }, lbl)));

    const list = box("t3sr-sa-body");
    if (data.error) {
      list.append(box("t3sr-warn", "取得エラー: " + data.error));
    }
    if (!groups.length) {
      list.append(box("t3sr-muted", "該当するサブエージェントはありません。"));
    } else {
      const now = Date.now();
      for (const g of groups) {
        const pHref = threadHref(envId, g.threadId);
        const pLink = pHref
          ? el("a", { className: "t3sr-sa-glink", href: pHref, title: g.parentTitle, onclick: e => { e.preventDefault(); navigateToThread(pHref); } }, g.parentTitle)
          : span("t3sr-sa-glink", g.parentTitle);
        const card = box("t3sr-sa-group",
          box("t3sr-sa-ghead", pLink, span("t3sr-pct", g.running > 0 ? `${g.running}/${g.items.length}` : String(g.items.length)))
        );
        for (const it of g.items) {
          const cHref = threadHref(envId, it.childThreadId || it.threadId);
          const st = (it.status || "unknown").toLowerCase();
          const startMs = Date.parse(it.startedAt || it.updatedAt || "");
          const timeLabel = isRunningStatus(st)
            ? (Number.isFinite(startMs) ? fmtDuration(now - startMs) + " 経過" : "稼働中")
            : (fmtTime(it.completedAt || it.updatedAt) || "");
          const modelLabel = [it.providerInstanceId || it.provider, it.model].filter(Boolean).join(" · ") || "—";
          const stBadge = span("t3sr-sa-st", st);
          stBadge.dataset.status = st;
          const itemEl = el(cHref ? "a" : "div", {
            className: "t3sr-sa-item",
            ...(cHref ? { href: cHref, onclick: e => { e.preventDefault(); navigateToThread(cHref); } } : {})
          },
            box("t3sr-sa-itop",
              span("t3sr-sa-title", it.title || it.subagentId || "サブエージェント"),
              stBadge
            ),
            box("t3sr-sa-meta",
              span("t3sr-sa-model", modelLabel),
              span("t3sr-sa-time", timeLabel)
            ),
            it.resultPreview ? box("t3sr-sa-preview", it.resultPreview) : null
          );
          card.append(itemEl);
        }
        list.append(card);
      }
    }

    const foot = box("t3sr-sa-foot",
      span("", online ? "5秒ごとに自動更新" : "オフライン（スナップショット）"),
      span("", `全 ${data.totalCount ?? allItems.length} 件`)
    );
    const scrollTop = saDrawer.querySelector(".t3sr-sa-body")?.scrollTop || 0;
    const scrollLeft = saDrawer.querySelector(".t3sr-sa-filters")?.scrollLeft || 0;
    saDrawer.replaceChildren(head, filters, list, foot);
    if (!resetScroll) list.scrollTop = scrollTop;
    filters.scrollLeft = scrollLeft;
  }

  const tabs = ["モデル管理", "役割 (Roster)", "残量・切り上げガード", "解決プレビュー"];
  const expanded = new Set();
  function groupDetails(id, summaryEl, ...items) {
    const d = el("details", { className: "t3sr-group", open: expanded.has(id) },
      summaryEl, box("t3sr-group-body", ...items));
    d.ontoggle = () => { if (d.isConnected) d.open ? expanded.add(id) : expanded.delete(id); };
    return d;
  }

  let resetArmed = false;

  function closeSettings() {
    dirty = false;
    resetArmed = false;
    pluginTabActive = false;
    embed.hidden = true;
    navBtn.removeAttribute("aria-current");
    if (dialog.open) {
      try { dialog.close(); } catch {}
    }
    if (dialog.hasAttribute("open")) dialog.removeAttribute("open");
    schedule();
  }

  function openPluginTab() {
    setQuick(false);
    if (dialog.open) { try { dialog.close(); } catch {} }
    pluginTabActive = true;
    dirty = false;
    resetArmed = false;
    navBtn.setAttribute("aria-current", "page");
    renderSettings();
    schedule();
  }

  function findSettingsModal() {
    return [...document.querySelectorAll('[data-slot="dialog-popup"][data-app-modal]')]
      .find(n => visible(n) && !n.hasAttribute("data-ending-style")) || null;
  }

  function openSettings() {
    setQuick(false);
    const modal = findSettingsModal();
    if (modal && modal.querySelector("[data-settings-page-scroll]")) {
      openPluginTab();
      return;
    }
    tab = 0;
    dirty = false;
    resetArmed = false;
    pluginTabActive = false;
    embed.hidden = true;
    renderSettings();
    if (!dialog.open) {
      try { dialog.showModal(); } catch { dialog.setAttribute("open", ""); }
    }
    schedule();
  }
  dialog.addEventListener("cancel", e => {
    e.preventDefault();
    closeSettings();
  });
  dialog.addEventListener("click", e => {
    if (e.target !== dialog) return;
    const r = dialog.getBoundingClientRect();
    if (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom) {
      closeSettings();
    }
  });
  dialog.onclose = () => { dirty = false; resetArmed = false; schedule(); };

  function renderSettings(keep = false) {
    const scrollTarget = pluginTabActive ? embedScroll : body;
    const scroll = keep ? scrollTarget.scrollTop : 0;
    dialog.dataset.online = String(online);
    originalConfig = state && JSON.stringify(state.config);
    draft = originalConfig && JSON.parse(originalConfig);
    const enabled = pluginEnabled();
    const status = el("output", { className: "t3sr-status", hidden: true });

    const tabBar = box("t3sr-tabs", ...tabs.map((name, i) => el("button", {
      type: "button",
      className: "t3sr-tab" + (tab === i ? " is-active" : ""),
      onclick: () => { if (i !== tab) { tab = i; dirty = false; resetArmed = false; renderSettings(); } }
    }, name)));

    body.replaceChildren();
    body.style.padding = pluginTabActive ? "14px 0 0" : "";
    body.style.overflow = pluginTabActive ? "visible" : "";

    if (pluginTabActive) {
      const hasQuota = !!state?.catalog?.quotaOk || !!document.querySelector("#t3-dsh-quota-layer");
      const pluginCard = box("t3sr-plugin-card",
        box("t3sr-plugin-row",
          box("",
            box("t3sr-plugin-name", "Subagent Roster"),
            box("t3sr-plugin-desc", "サブエージェントの役割定義・モデル 3 段階ゲート・自動ルーティング・残量切り上げガード")
          ),
          draft ? sw(enabled ? "有効" : "無効", enabled, v => save("quick", { enabled: v }), !online) : span("t3sr-muted", "…")
        ),
        hasQuota ? box("t3sr-plugin-row",
          box("",
            box("t3sr-plugin-name", "Quota Plugin"),
            box("t3sr-plugin-desc", "サブスクリプション利用枠モニター（t3code-quota-plugin）")
          ),
          span("t3sr-muted", "連携中")
        ) : null
      );
      const topRow = box("t3sr-between",
        box("", el("h1", { className: "t3sr-embed-h1" }, "プラグイン"),
          el("p", { className: "t3sr-embed-sub" }, "拡張プラグインの有効/無効と詳細設定を管理します。")),
        status
      );
      embedInner.replaceChildren(topRow, pluginCard, tabBar, body);
    } else {
      const header = box("t3sr-dhead",
        box("t3sr-dhead-top",
          box("t3sr-row",
            span("t3sr-dtitle", "サブエージェント設定"),
            draft ? sw(enabled ? "有効" : "無効", enabled, v => save("quick", { enabled: v }), !online, true) : null
          ),
          status,
          iconBtn("閉じる", ICON_CLOSE, closeSettings)
        ),
        tabBar
      );
      dialog.replaceChildren(header, body);
    }

    if (!draft) {
      body.append(box("t3sr-row", span("t3sr-muted", "設定を取得できません。"), btn("再試行", refresh)));
      return;
    }
    if (!enabled) {
      body.append(box("t3sr-warn", "Subagent Roster は無効です。モデル非表示・自動ルーティング・残量ガードは停止しています。"));
    }
    if (!online) body.append(box("t3sr-warn", "API に接続できないため読み取り専用です。"));

    body.oninput = () => {
      if (tab === 1 || tab === 2) {
        dirty = true;
        status.hidden = false;
        status.textContent = "未保存の変更があります";
      }
    };
    [modelTab, roleTab, guardTab, previewTab][tab]();
    if (!online) {
      for (const input of body.querySelectorAll("button,input:not([type=search]),textarea,select")) {
        if (input.dataset.offline !== "ok") input.disabled = true;
      }
    }
    scrollTarget.scrollTop = scroll;
  }

  function modelTab() {
    const list = box("");
    const searchInput = el("input", {
      type: "search",
      className: "t3sr-input",
      placeholder: "プロバイダ・モデルを検索…",
      value: search
    });

    function filter() {
      const q = search.trim().toLowerCase();
      for (const group of list.children) {
        let count = 0;
        for (const mrow of group.querySelectorAll(".t3sr-mrow")) {
          const matchText = !q || mrow.dataset.search.includes(q);
          const matchSub = !onlySubagent || mrow.dataset.allowed === "1";
          mrow.hidden = !(matchText && matchSub);
          if (!mrow.hidden) count++;
        }
        group.hidden = !count && (!!q || onlySubagent);
        group.open = !!q || expanded.has(group.dataset.id);
      }
    }
    searchInput.oninput = () => { search = searchInput.value; filter(); };
    const subOnlySw = sw("サブ可のみ", onlySubagent, v => { onlySubagent = v; filter(); }, false, true);
    subOnlySw.querySelector("input").dataset.offline = "ok";

    for (const p of providers()) {
      const id = p.instanceId;
      const pr = draft.providerRules?.[id] || {};
      const patchProv = data => save("provider-rule", { providerInstanceId: id, ...data });

      const provVis = sw("表示", pr.visible !== false, visible => patchProv({ visible }), false, true);
      const provSub = sw("サブ可", pr.allowSubagent !== false && pr.visible !== false,
        allowSubagent => patchProv({ allowSubagent }), pr.visible === false, true);
      for (const s of [provVis, provSub]) s.addEventListener("click", e => e.stopPropagation());

      const sum = el("summary", {},
        span("", p.displayName, span("t3sr-count", String(p.models?.length || 0))),
        box("t3sr-mrow-ctl", provVis, provSub)
      );

      const rows = (p.models || []).map(m => {
        const r = rule(m);
        const card = { ...m.profile };
        const update = data => save("model-rule", { ...ref(m), ...data });

        const mrow = box("t3sr-mrow",
          box("t3sr-mrow-main",
            box("t3sr-mrow-info",
              tierBadge(card.tier),
              span("t3sr-mname", m.name || m.slug),
              Number.isFinite(m.quotaRemainingPct) ? span("t3sr-pct", pct(m.quotaRemainingPct)) : null
            ),
            box("t3sr-mrow-ctl",
              sw("表示", r.visible, visible => update({ visible }), pr.visible === false, true),
              sw("サブ可", r.allowed, allowSubagent => update({ allowSubagent }), !r.visible || pr.allowSubagent === false, true)
            )
          )
        );
        mrow.dataset.search = [id, p.displayName, m.name, m.slug].join(" ").toLowerCase();
        mrow.dataset.allowed = r.allowed ? "1" : "0";

        if (r.allowed) {
          const sub = el("details", { className: "t3sr-sub-details", open: expanded.has(key(m)) },
            el("summary", {}, "役割・特性カード" + (card.isOverridden ? "（編集済み）" : "")),
            box("t3sr-msub",
              box("t3sr-row", ...draft.roles.map(role =>
                chipToggle(role.name, !r.disabled.includes(role.id),
                  toggleRoleAllowed => update({ toggleRoleId: role.id, toggleRoleAllowed }))
              )),
              box("t3sr-row",
                choice(card, "tier", "Tier", ["S", "A", "B"]),
                field(card, "bestFor", "得意用途"),
                field(card, "avoidFor", "避ける用途")
              ),
              box("t3sr-row",
                btn("特性を保存", () => save("model-card", {
                  ...ref(m), tier: card.tier, bestFor: card.bestFor, avoidFor: card.avoidFor
                }), "primary"),
                btn("初期値に戻す", () => save("model-card", { ...ref(m), reset: true }), "ghost")
              )
            )
          );
          sub.ontoggle = () => { if (sub.isConnected) sub.open ? expanded.add(key(m)) : expanded.delete(key(m)); };
          mrow.append(sub);
        }
        return mrow;
      });

      const grp = groupDetails(id, sum, ...rows);
      grp.dataset.id = id;
      list.append(grp);
    }

    body.append(box("t3sr-toolbar", searchInput, subOnlySw), list);
    filter();
  }

  function saveDraft() {
    if (!online) return message("API に再接続してから保存してください。");
    if (originalConfig !== JSON.stringify(state.config)) {
      return message("別画面で設定が更新されました。設定を開き直してください。");
    }
    for (const input of body.querySelectorAll("input")) {
      if (!input.validity.valid) {
        const group = input.closest("details");
        if (group) group.open = true;
        return input.reportValidity();
      }
    }
    if (draft.roles.some(r => !r.name.trim() || (r.selectionMode === "pinned" && !r.pinned))) {
      return message("役割名と固定モデルを確認してください。");
    }
    return save("config", draft, "PUT");
  }

  function roleTab() {
    const list = box("");
    function addRole(r) {
      const options = choices(r);
      const priorities = box("");
      function drawPriority() {
        priorities.replaceChildren(
          ...(r.priority || []).map((m, i) => box("t3sr-between",
            span("t3sr-muted", (i + 1) + ". " + key(m)),
            btn("削除", () => { dirty = true; r.priority.splice(i, 1); drawPriority(); }, "ghost")
          )),
          selectField("優先順位リストに追加", "", [["", "モデルを選択…"], ...options], k => {
            if (k && !(r.priority || []).some(m => key(m) === k)) {
              dirty = true;
              (r.priority ||= []).push(ref(byKey(k)));
            }
            drawPriority();
          })
        );
      }
      drawPriority();

      const sum = el("summary", {},
        span("", r.name, span("t3sr-count", r.id)),
        span("t3sr-muted", r.enabled ? r.selectionMode : "無効")
      );
      const inner = box("t3sr-mrow",
        box("t3sr-row", field(r, "name", "名前"), field(r, "description", "説明")),
        box("t3sr-row",
          toggle(r, "enabled", "有効"),
          toggle(r, "showInQuick", "クイック表示"),
          toggle(r, "preferCrossFamily", "別系統を優先"),
          toggle(r, "readOnly", "読取専用")
        ),
        box("t3sr-row",
          choice(r, "selectionMode", "選定方式", [["auto", "Auto"], ["priority", "優先順位"], ["pinned", "固定"]]),
          choice(r, "autoPolicy", "Auto 方針", [["coding", "実装 (coding)"], ["reasoning", "高推論 (reasoning)"], ["fast", "高速・節約 (fast)"], ["balanced", "バランス (balanced)"]]),
          choice(r, "isolation", "隔離", ["shared", "worktree"]),
          choice(r, "effort", "推論強度", [["", "既定"], "low", "medium", "high", "xhigh", "max"])
        ),
        selectField("固定モデル", key(r.pinned), [["", "未指定"], ...options], k => { r.pinned = ref(byKey(k)); }),
        priorities,
        field(r, "guidance", "役割プロンプト", "area")
      );
      inner.style.display = "flex";
      inner.style.flexDirection = "column";
      inner.style.gap = "10px";

      if (!["worker", "auditor", "researcher", "architect", "tester"].includes(r.id)) {
        inner.append(box("t3sr-row", btn("この役割を削除", () => {
          dirty = true;
          draft.roles = draft.roles.filter(role => role !== r);
          group.remove();
        }, "ghost")));
      }
      const group = groupDetails("role:" + r.id, sum, inner);
      list.append(group);
      return group;
    }

    draft.roles.forEach(addRole);
    body.append(
      box("t3sr-section",
        box("t3sr-row",
          field(draft, "maxConcurrent", "同時実行上限", "number"),
          toggle(draft, "allowRecursive", "孫エージェント（再委任）を許可")
        )
      ),
      list,
      box("t3sr-footer-bar",
        btn("＋ 役割を追加", () => {
          const role = {
            id: "custom-" + Date.now(), name: "新しい役割", description: "", enabled: true,
            showInQuick: true, selectionMode: "auto", autoPolicy: "balanced", isolation: "shared",
            priority: [], guidance: "", effort: "", readOnly: false, preferCrossFamily: false
          };
          dirty = true;
          draft.roles.push(role);
          const group = addRole(role);
          group.open = true;
          group.querySelector("input")?.select();
        }),
        btn("変更を保存", saveDraft, "primary")
      )
    );
  }

  function guardTab() {
    const q = draft.quota;
    const w = draft.windDown;

    const pools = Object.entries(state.catalog.quotaPools || {});
    const poolSection = box("t3sr-section",
      span("t3sr-sec-title", state.catalog.quotaOk ? "利用枠モニター（t3code-quota-plugin 連携）" : "利用枠データ未取得"),
      pools.length
        ? box("t3sr-pool-grid", ...pools.map(([k, pool]) =>
            box("t3sr-pool-card",
              box("t3sr-pool-name", pool.label || pool.pool || k),
              box("t3sr-pool-vals", windows(pool))
            )))
        : span("t3sr-muted", "残量スナップショットが見つかりません。")
    );

    const preSection = box("t3sr-section",
      box("t3sr-between",
        span("t3sr-sec-title", "起動前の残量ガード"),
        toggle(q, "enabled", "有効")
      ),
      box("t3sr-row",
        field(q, "hardSkipPct", "ハード除外しきい値 (%)", "number"),
        field(q, "avoidBelowPct", "回避・事前ブリーフィングしきい値 (%)", "number")
      )
    );

    body.append(poolSection, preSection);
    if (!w) {
      body.append(box("t3sr-section", span("t3sr-muted", "切り上げ機能は未接続です。")));
      return;
    }

    body.append(
      box("t3sr-section",
        box("t3sr-between",
          span("t3sr-sec-title", "切り上げ定型文ガード"),
          toggle(w, "enabled", "有効")
        ),
        box("t3sr-row",
          field(w, "fiveHourThresholdPct", "5h しきい値 (%)", "number"),
          field(w, "weeklyThresholdPct", "1w しきい値 (%)", "number"),
          choice(w, "subagentMode", "子スレッド動作", [["auto", "自動送信"], ["confirm", "確認バナー"]])
        ),
        toggle(w, "mainWarnEnabled", "メインスレッドにも警告バナーを表示（自動送信はしません）"),
        field(w, "subagentPromptTemplate", "子スレッドへ送る切り上げ定型文", "area"),
        field(w, "mainWarningTemplate", "メインスレッド用警告文", "area"),
        span("t3sr-muted", "利用可能な変数: {{provider}} · {{5h}} · {{1w}} · {{resetAt}}")
      ),
      box("t3sr-footer-bar", span("", ""), btn("変更を保存", saveDraft, "primary"))
    );
  }

  function previewTab() {
    const output = box("");
    let parent = "";
    let complexity = "standard";

    async function resolve() {
      const id = ++previewId;
      const m = byKey(parent);
      output.replaceChildren(span("t3sr-muted", "解決中…"));
      const cached = state.resolvedByComplexity?.[complexity] || state.resolved;
      const rows = await Promise.all(draft.roles.map(async r => {
        try {
          const result = online
            ? await request(base + "/api/resolve", "POST", {
                role: r.id, complexity,
                parentProvider: m?.providerInstanceId || "",
                parentModel: m?.slug || ""
              })
            : cached?.[r.id];
          if (!result) throw Error();
          const card = box("t3sr-prev-card",
            box("t3sr-between",
              span("t3sr-sec-title", r.name + (result.eligibleCount ? `（許可 ${result.eligibleCount} モデル）` : "")),
              modelMeta(result.target, result)
            ),
            span("t3sr-muted", result.target ? result.reason : (result.reason || "候補なし"))
          );
          const poolList = result.candidatePool || result.tierRepresentatives || result.alternatives || [];
          for (const alt of poolList) {
            if (key(alt) !== key(result.target)) {
              card.append(box("t3sr-prev-alt",
                span("t3sr-muted", "候補"),
                modelMeta(alt),
                alt.bestFor ? span("t3sr-muted", "· " + alt.bestFor) : null
              ));
            }
          }
          return card;
        } catch {
          return box("t3sr-warn", r.name + " · 解決できませんでした");
        }
      }));
      if (id === previewId) output.replaceChildren(...rows);
    }

    const levelSel = selectField("タスク難易度", complexity,
      [["light", "light（単純・量産）"], ["standard", "standard（標準）"], ["heavy", "heavy（難解・重要）"]],
      v => { complexity = v; resolve(); });
    levelSel.querySelector("select").dataset.offline = "ok";

    const resetBtn = btn("全設定を初期値に戻す", () => {
      if (!resetArmed) {
        resetArmed = true;
        resetBtn.textContent = "もう一度押すと初期化";
        return;
      }
      resetArmed = false;
      save("reset", {}, "POST");
    }, "ghost");

    body.append(
      box("t3sr-toolbar",
        selectField("親モデル（クロスファミリー確認用）", "", [["", "未指定"], ...choices()], v => { parent = v; resolve(); }),
        levelSel
      ),
      output,
      box("t3sr-footer-bar",
        resetBtn,
        span("t3sr-muted", "MCP: t3-subagent-roster")
      )
    );
    resolve();
  }

  function filterPicker() {
    if (!pluginEnabled()) {
      for (const elHidden of document.querySelectorAll('[data-t3sr-hidden="1"]')) {
        delete elHidden.dataset.t3srHidden;
      }
      return;
    }
    const selected = '[aria-pressed="true"],[aria-selected="true"],[data-state="active"],[data-active="true"]';
    const normalize = text => text?.trim().toLowerCase().replace(/\s+/g, " ");
    for (const picker of document.querySelectorAll("[data-model-picker-content]")) {
      const tabsEl = [...picker.querySelectorAll("[data-model-picker-sidebar] [data-model-picker-provider]")];
      const active = tabsEl.find(t => t.matches(selected) || t.querySelector(selected));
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

  function currentPool(btnEl) {
    const text = ((btnEl.getAttribute("aria-label") || "") + " " + (btnEl.textContent || "")).toLowerCase();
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
      if (!editor || !prompt || !safe() || (contents(editor) && (automatic || contents(editor) !== prompt))) {
        throw Error("下書き・添付・送信先を確認してください。");
      }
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
    } catch (error) {
      message(error.message);
    } finally {
      sending = "";
      schedule();
    }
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

    const actions = box("t3sr-row",
      btn("定型文をコピー", async () => {
        try { await navigator.clipboard.writeText(a.subagentPrompt); message("コピーしました"); }
        catch { message("コピーできませんでした"); }
      }),
      btn("入力欄へ挿入", () => {
        const now = context();
        if (now?.id !== id || !insert(now.editor, a.subagentPrompt)) message("入力欄を確認してください。");
      })
    );
    if (child && online) {
      const action = btn(sending ? "送信中…" : "切り上げ指示を送信", () => {
        const now = context();
        if (now?.id === id) void send(now, false);
      }, "primary");
      action.disabled = !!sending;
      actions.append(action);
    }
    banner.replaceChildren(
      box("t3sr-between",
        span("t3sr-qtitle", (a.label || a.pool) + " · " + windows(a)),
        iconBtn("閉じる", ICON_CLOSE, () => { dismissed.add(id); schedule(); })
      ),
      box("t3sr-warn", child ? a.subagentPrompt : a.mainWarning || "利用枠が残りわずかです。"),
      actions
    );
  }

  let queued = false;
  function schedule() {
    if (queued) return;
    queued = true;
    requestAnimationFrame(() => { queued = false; sync(); });
  }
  const px = n => Math.round(n) + "px";

  // Zero React DOM mutation: portal navBtn & embed aligned to T3 Settings sidebar/content rects
  function syncSettingsNav(settingsModal, settingsScroll) {
    if (!settingsModal || !settingsScroll || dialog.open) {
      if (pluginTabActive) {
        pluginTabActive = false;
        embed.hidden = true;
      }
      navBtn.hidden = true;
      navBtn.removeAttribute("aria-current");
      return;
    }

    const nav = settingsModal.querySelector('nav[role="navigation"]');
    const items = nav ? [...nav.querySelectorAll('[data-settings-section]')].filter(visible) : [];
    const lastItem = items.at(-1);
    if (nav) {
      const navRect = nav.getBoundingClientRect();
      if (navRect.width >= 36 && navRect.height >= 80) {
        const height = lastItem ? Math.max(30, Math.round(lastItem.getBoundingClientRect().height)) : 32;
        const itemRect = lastItem?.getBoundingClientRect();
        const naturalTop = itemRect ? itemRect.bottom + 4 : navRect.bottom - height - 10;
        const fitsNatural = !!itemRect && naturalTop >= navRect.top + 4 && naturalTop + height <= navRect.bottom - 6;
        const top = fitsNatural ? naturalTop : Math.max(navRect.top + 8, navRect.bottom - height - 10);
        const left = itemRect ? itemRect.left : navRect.left + 8;
        const width = itemRect ? itemRect.width : Math.max(32, navRect.width - 16);
        const compact = width < 80;
        const lbl = navBtn.querySelector(".t3sr-nav-lbl");
        if (lbl) lbl.hidden = compact;
        navBtn.style.justifyContent = compact ? "center" : "flex-start";
        navBtn.title = compact ? "プラグイン" : "";
        navBtn.classList.toggle("is-docked", !fitsNatural);
        navBtn.hidden = false;
        Object.assign(navBtn.style, {
          left: px(left),
          top: px(top),
          width: px(width),
          height: px(height)
        });
        if (pluginTabActive) navBtn.setAttribute("aria-current", "page");
        else navBtn.removeAttribute("aria-current");
      } else {
        navBtn.hidden = true;
      }
    } else {
      navBtn.hidden = true;
    }

    embed.hidden = !pluginTabActive;
    if (pluginTabActive) {
      const sr = settingsScroll.getBoundingClientRect();
      if (sr.width > 40 && sr.height > 40) {
        Object.assign(embed.style, {
          left: px(sr.left),
          top: px(sr.top),
          width: px(sr.width),
          height: px(sr.height)
        });
      }
    }
  }

  function sync() {
    // Prevent Base UI AppRouteModal from making our sibling portal inert/unclickable
    if (root.inert) root.inert = false;
    if (root.hasAttribute("inert")) root.removeAttribute("inert");
    if (root.getAttribute("aria-hidden") === "true") root.removeAttribute("aria-hidden");

    filterPicker();
    const html = document.documentElement;
    const theme = html.dataset.theme || (html.classList.contains("dark") ? "dark" : html.classList.contains("light") ? "light" : "");
    const quota = document.querySelector("#t3-dsh-quota-layer .t3dq-trigger");
    root.classList.toggle("dark", (theme || quota?.dataset.theme || getComputedStyle(html).colorScheme) === "dark"
      || (!theme && !quota?.dataset.theme && matchMedia("(prefers-color-scheme: dark)").matches));

    const v = window.visualViewport;
    const x = v?.offsetLeft || 0, y = v?.offsetTop || 0;
    const w = v?.width || innerWidth, h = v?.height || innerHeight;

    const settingsModal = findSettingsModal();
    const settingsScroll = settingsModal?.querySelector("[data-settings-page-scroll]") || null;
    syncSettingsNav(settingsModal, settingsScroll);
    const settings = !!settingsModal || !!settingsScroll || /^\/settings(?:\/|$)/.test(location.pathname);
    updateSubagentBadge();

    if (dialog.open) {
      const width = Math.min(780, w - 24);
      const height = Math.min(700, h - 28);
      Object.assign(dialog.style, {
        width: px(width), height: px(height),
        left: px(x + (w - width) / 2), top: px(y + (h - height) / 2)
      });
    }

    const enabled = pluginEnabled();
    const next = (settings || !enabled) ? null : [...document.querySelectorAll('[data-chat-provider-model-picker="true"]')]
      .filter(b => visible(b) && !b.closest('[role="dialog"],[data-slot="dialog-popup"]')).at(-1);
    if (next !== anchor) {
      anchor?.removeAttribute("data-t3-roster-pad");
      anchor = next;
    }
    if (anchor && !anchor.dataset.t3RosterPad) anchor.dataset.t3RosterPad = "1";
    const rect = anchor?.getBoundingClientRect();
    const ring = visible(quota) && quota.dataset.hidden !== "1" && getComputedStyle(quota).opacity !== "0";
    const r = ring ? quota.getBoundingClientRect() : rect;
    const left = r?.left - 32;
    const top = r?.top + (r?.height - 28) / 2;
    const hit = rect && document.elementFromPoint(rect.left + Math.min(12, rect.width / 2), rect.top + rect.height / 2);

    trigger.hidden = !enabled || !rect || !hit || (!anchor.contains(hit) && !hit.contains(anchor)) ||
      left < x || top < y || left + 28 > x + w || top + 28 > y + h || dialog.open;
    if (trigger.hidden) {
      if (!quick.hidden) setQuick(false);
      banner.hidden = true;
      return;
    }

    const mode = state?.config?.globalMode || "off";
    trigger.classList.toggle("is-off", mode === "off");
    trigger.classList.toggle("is-alert", !!alerts().length);
    trigger.title = "サブエージェント設定（" + (mode === "off" ? "停止" : "Auto") + "）";
    trigger.setAttribute("aria-label", trigger.title);
    Object.assign(trigger.style, { left: px(left), top: px(top) });

    updateBanner();
    const panel = !quick.hidden ? quick : !banner.hidden ? banner : null;
    if (panel) {
      const edge = panel === banner ? context()?.form?.getBoundingClientRect() || rect : rect;
      const width = Math.min(w - 20, panel === quick ? 316 : 480);
      const above = edge.top - y - 18;
      const below = y + h - edge.bottom - 18;
      const up = above >= below;
      Object.assign(panel.style, {
        width: px(width),
        maxHeight: px(Math.max(0, above, below)),
        left: px(Math.max(x + 10, Math.min(left + 14 - width / 2, x + w - width - 10)))
      });
      panel.style.top = px(up ? edge.top - 8 - panel.offsetHeight : edge.bottom + 8);
    }
  }

  function boot() {
    document.head.append(style);
    document.body.append(root);
    new MutationObserver(records => {
      if (records.some(m => !root.contains(m.target))) schedule();
    }).observe(document.documentElement, {
      subtree: true, childList: true, characterData: true,
      attributes: true,
      attributeFilter: ["aria-label", "aria-selected", "aria-pressed", "aria-hidden", "inert", "data-state", "data-active",
        "class", "style", "data-hidden", "data-theme", "data-t3-quota-pad", "data-model-picker-provider", "data-app-modal", "data-settings-page-scroll", "data-ending-style"]
    });
    document.addEventListener("pointerdown", e => {
      if (!quick.hidden && !quick.contains(e.target) && !trigger.contains(e.target)) setQuick(false);
      if (!saDrawer.hidden && !saDrawer.contains(e.target) && !saBadge.contains(e.target) && !quick.contains(e.target)) setSubagentsOpen(false);
      if (pluginTabActive && e.target instanceof Element && e.target.closest('nav[role="navigation"]') && !navBtn.contains(e.target)) {
        pluginTabActive = false;
        embed.hidden = true;
        navBtn.removeAttribute("aria-current");
      }
    }, true);
    document.addEventListener("keydown", e => {
      if (e.key === "Escape") {
        if (dialog.open) { e.preventDefault(); closeSettings(); }
        else if (pluginTabActive) { e.preventDefault(); closeSettings(); }
        else if (!saDrawer.hidden) { e.preventDefault(); setSubagentsOpen(false); }
        else if (!quick.hidden) { setQuick(false); trigger.focus(); }
      }
    }, true);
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
