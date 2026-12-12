#!/usr/bin/env bash
set -euo pipefail

T3_HOME="${T3CODE_HOME:-$HOME/.t3}"
PLUGIN_DIR="${T3_HOME}/subagent-roster"
SYSTEMD_USER_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"

systemctl --user disable --now t3-subagent-roster.service 2>/dev/null || true
rm -f "${SYSTEMD_USER_DIR}/t3-subagent-roster.service"
systemctl --user daemon-reload 2>/dev/null || true

if [[ -x "${PLUGIN_DIR}/t3-subagent-roster" ]]; then
  T3CODE_HOME="${T3_HOME}" "${PLUGIN_DIR}/t3-subagent-roster" uninstall || true
else
  if [[ -d "${T3_HOME}/runtime/versions" ]]; then
    for ver_dir in "${T3_HOME}/runtime/versions/"*; do
      [[ -d "${ver_dir}/client" ]] || continue
      rm -f "${ver_dir}/client/t3-subagent-roster.js" "${ver_dir}/client/t3-subagent-roster-state.json"
      if [[ -f "${ver_dir}/client/index.html" ]]; then
        sed -i '/data-t3-subagent-roster="1"/d' "${ver_dir}/client/index.html"
      fi
    done
  fi
fi

echo "Uninstalled t3-subagent-roster UI injection and stopped service (other plugins preserved; t3code.service was NOT restarted)."
echo "Config remains at ${PLUGIN_DIR}/config.json (remove manually if desired)."
