#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
T3_HOME="${T3CODE_HOME:-$HOME/.t3}"
PLUGIN_DIR="${T3_HOME}/subagent-roster"
SYSTEMD_USER_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user"
BIND_HOST="${T3_ROSTER_BIND_HOST:-0.0.0.0}"
BIND_PORT="${T3_ROSTER_BIND_PORT:-18794}"

if ! command -v go >/dev/null 2>&1; then
  echo "Error: Go compiler (go) is required to build t3-subagent-roster." >&2
  exit 1
fi

mkdir -p "${PLUGIN_DIR}" "${SYSTEMD_USER_DIR}"

echo "[1/3] Building Go binary (zero external dependencies)..."
(
  cd "${SCRIPT_DIR}"
  go build -trimpath -ldflags="-s -w" -o "${PLUGIN_DIR}/t3-subagent-roster.new" ./cmd/t3-subagent-roster
)
mv -f "${PLUGIN_DIR}/t3-subagent-roster.new" "${PLUGIN_DIR}/t3-subagent-roster"
chmod +x "${PLUGIN_DIR}/t3-subagent-roster"

cp -a "${SCRIPT_DIR}/web/t3-subagent-roster.js" "${PLUGIN_DIR}/t3-subagent-roster.js"
cp -a "${SCRIPT_DIR}/uninstall.sh" "${PLUGIN_DIR}/uninstall.sh"
chmod +x "${PLUGIN_DIR}/uninstall.sh"

echo "[2/3] Installing systemd user service (t3-subagent-roster.service)..."
cat <<UNIT_EOF > "${SYSTEMD_USER_DIR}/t3-subagent-roster.service"
[Unit]
Description=T3 Code Subagent Roster & Auto-Router
After=network-online.target

[Service]
Type=simple
WorkingDirectory=${PLUGIN_DIR}
Environment=T3CODE_HOME=${T3_HOME}
Environment=T3_ROSTER_BIND_HOST=${BIND_HOST}
Environment=T3_ROSTER_BIND_PORT=${BIND_PORT}
ExecStart=${PLUGIN_DIR}/t3-subagent-roster serve
Restart=always
RestartSec=5
Nice=10

[Install]
WantedBy=default.target
UNIT_EOF

echo "[3/3] Starting service and syncing T3 Code client..."
systemctl --user daemon-reload
systemctl --user enable --now t3-subagent-roster.service
systemctl --user restart t3-subagent-roster.service

echo ""
echo "Installed and started t3-subagent-roster.service (http://${BIND_HOST}:${BIND_PORT})."
echo "Reload T3 Code in your browser to use the composer quick menu and Settings panel (no t3code.service restart needed)."
echo ""
echo "MCP server command for T3 Code agents:"
echo "  command: ${PLUGIN_DIR}/t3-subagent-roster"
echo "  args:    [\"mcp\"]"
