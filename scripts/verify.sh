#!/usr/bin/env bash
set -euo pipefail
task_root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$task_root"
source "$task_root/scripts/env.sh"
task_scope=${1:-windows}
case "$task_scope" in
  windows) export LEAGUEPINGO_VERIFY_SCOPE=windows ;;
  portable) export LEAGUEPINGO_VERIFY_SCOPE=portable ;;
  *) echo 'Usage: bash scripts/verify.sh [windows|portable]' >&2; exit 1 ;;
esac
for task_tool in go node npm; do
  command -v "$task_tool" >/dev/null || { echo "Missing tool: $task_tool" >&2; exit 1; }
done

# Game artwork is not committed to the repo; fetch it from the manifests
# (Data Dragon) before any frontend step needs it. Idempotent: files
# already present with a matching SHA-256 are skipped.
node scripts/download-game-images.mjs
if [[ "$task_scope" == windows ]]; then
  node scripts/workflow.mjs environment
  command -v wails3 >/dev/null || { echo 'Missing tool: wails3' >&2; exit 1; }
fi
echo "Verification scope: $task_scope (not real-game acceptance)"
node scripts/workflow.mjs check
# Git source archives intentionally exclude the collaboration worktree.
if [[ -d collab ]]; then
  node scripts/check-handoff.mjs
fi
node scripts/version.mjs check
go run ./cmd/functioncheck
node scripts/check-styles.mjs
node scripts/check-copy.mjs
node --test scripts/artifacts.test.mjs scripts/workflow.test.mjs scripts/environment.test.mjs scripts/version.test.mjs scripts/ci-download.test.mjs scripts/publish-release.test.mjs scripts/sbom.test.mjs scripts/champion-portraits.test.mjs scripts/ui-assets.test.mjs scripts/app-icons.test.mjs scripts/check-styles.test.mjs scripts/check-copy.test.mjs scripts/check-handoff.test.mjs
npm --prefix frontend run test:unit
npm --prefix electron test
go test -count=1 -tags electroncheck -run '^TestElectronRankedBridge$' ./internal/livegame
npm --prefix frontend run build:electron
if [[ "$task_scope" == portable ]]; then
  npm --prefix frontend run build
  go test ./internal/... ./cmd/sidecar ./cmd/liveprobe ./cmd/candidateclean ./cmd/migrate-settings ./cmd/rankedmeta
  go vet ./internal/... ./cmd/sidecar ./cmd/liveprobe ./cmd/candidateclean ./cmd/migrate-settings ./cmd/rankedmeta
  git diff --check
  echo 'PASS: portable subset only. NOT RUN: binding generation, Wails task execution, desktop packages, Windows build/process integration, browser interaction, real client/game acceptance.'
  exit 0
fi
task_runtime=$(node -p "JSON.parse(require('fs').readFileSync('frontend/package.json','utf8')).dependencies['@wailsio/runtime']")
task_backend=$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)
if [[ "v$task_runtime" != "$task_backend" ]]; then
  echo 'Wails frontend runtime and backend versions differ' >&2
  exit 1
fi
wails3 generate bindings -clean=true -ts -i
npm --prefix frontend run build
wails3 generate syso -arch amd64 -icon build/windows/icon.ico -manifest build/windows/wails.exe.manifest -info build/windows/info.json -out wails_windows_amd64.syso
go test ./...
command -v gcc >/dev/null || { echo 'Missing tool: gcc (Windows race checks)' >&2; exit 1; }
CGO_ENABLED=1 go test -race ./...
go vet ./...
if [[ -z "${BROWSER_EXECUTABLE:-}" ]]; then
  export BROWSER_EXECUTABLE="$(node scripts/environment.mjs browser)"
fi
npm --prefix frontend run test:smoke
npm --prefix frontend run test:electron
git diff --check
echo 'PASS: Windows automated verification. NOT RUN: real client/game acceptance and FPS/network measurements.'
