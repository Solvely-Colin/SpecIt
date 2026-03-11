#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"

MODE="manual"
PROJECT_DIR=""
SPECIT_BIN="${SPECIT_BIN:-}"
PAUSE_SECS="${DEMO_PAUSE_SECS:-0.45}"
TYPE_DELAY_SECS="${DEMO_TYPE_DELAY_SECS:-0.012}"
TYPEWRITER="${DEMO_TYPEWRITER:-1}"

usage() {
  cat <<USAGE
Usage: $(basename "$0") [--auto] [--project-dir DIR] [--specit-bin PATH]

Runs a full demo flow:
  1) Creates a realistic sample project
  2) Runs 'specit init --force' (manual or auto TUI demo)
  3) Exports AGENTS.md / CLAUDE.md / Cursor rules
  4) Runs validate and diff
  5) Prints key generated artifacts

Options:
  --auto              Run built-in TUI demo mode (fully in-app)
  --project-dir DIR   Where to create the demo project (default: /tmp/specit-demo-<timestamp>)
  --specit-bin PATH   Specit binary to use (default: SPECIT_BIN env, then PATH, then ./bin/specit)
  -h, --help          Show this help
USAGE
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --auto)
      MODE="auto"
      shift
      ;;
    --project-dir)
      PROJECT_DIR="$2"
      shift 2
      ;;
    --specit-bin)
      SPECIT_BIN="$2"
      shift 2
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage
      exit 2
      ;;
  esac
done

if [[ -z "$PROJECT_DIR" ]]; then
  PROJECT_DIR="/tmp/specit-demo-$(date +%Y%m%d-%H%M%S)"
fi

if [[ -z "$SPECIT_BIN" ]]; then
  if command -v specit >/dev/null 2>&1; then
    SPECIT_BIN="$(command -v specit)"
  elif [[ -x "$ROOT_DIR/bin/specit" ]]; then
    SPECIT_BIN="$ROOT_DIR/bin/specit"
  else
    echo "Could not find specit binary. Pass --specit-bin or set SPECIT_BIN." >&2
    exit 1
  fi
fi

if [[ ! -x "$SPECIT_BIN" ]]; then
  echo "Specit binary is not executable: $SPECIT_BIN" >&2
  exit 1
fi

maybe_sleep() {
  sleep "$PAUSE_SECS"
}

type_line() {
  local line="$1"
  if [[ "$TYPEWRITER" != "1" || ! -t 1 ]]; then
    printf '%s\n' "$line"
    return
  fi

  local i
  for ((i=0; i<${#line}; i++)); do
    printf '%s' "${line:$i:1}"
    sleep "$TYPE_DELAY_SECS"
  done
  printf '\n'
}

run_typed() {
  local cmd="$1"
  local allow_fail="${2:-0}"

  type_line "$ $cmd"
  maybe_sleep

  set +e
  bash -lc "$cmd"
  local rc=$?
  set -e

  if [[ $rc -ne 0 && "$allow_fail" != "1" ]]; then
    echo "Command failed: $cmd" >&2
    exit $rc
  fi
  if [[ $rc -ne 0 && "$allow_fail" == "1" ]]; then
    echo "(continuing after expected non-zero exit: $rc)"
  fi

  maybe_sleep
}

make_demo_project() {
  mkdir -p "$PROJECT_DIR/src/app" "$PROJECT_DIR/src/lib" "$PROJECT_DIR/.cursor/rules" "$PROJECT_DIR/.github"

  cat > "$PROJECT_DIR/package.json" <<'JSON'
{
  "name": "cozylist-demo",
  "private": true,
  "version": "0.1.0",
  "type": "module",
  "scripts": {
    "dev": "next dev",
    "build": "next build"
  },
  "dependencies": {
    "next": "14.2.0",
    "react": "18.3.0",
    "react-dom": "18.3.0"
  }
}
JSON

  cat > "$PROJECT_DIR/README.md" <<'MD'
# CozyList Demo

Tiny demo project used for recording SpecIt end-to-end flows.
MD

  cat > "$PROJECT_DIR/src/app/page.tsx" <<'TSX'
export default function Page() {
  return <main>CozyList demo app</main>;
}
TSX

  cat > "$PROJECT_DIR/src/lib/interview.ts" <<'TS'
export function summarizeAnswer(input: string): string {
  return input.trim();
}
TS

  cat > "$PROJECT_DIR/.cursor/rules/base.mdc" <<'MDC'
# Cursor Rules Placeholder
MDC

  cat > "$PROJECT_DIR/AGENTS.md" <<'MD'
# Placeholder AGENTS.md
MD

  cat > "$PROJECT_DIR/CLAUDE.md" <<'MD'
# Placeholder CLAUDE.md
MD

  cat > "$PROJECT_DIR/.github/copilot-instructions.md" <<'MD'
# Placeholder Copilot Instructions
MD
}

run_interview() {
  local demo_openai_key="${OPENAI_API_KEY:-sk-demo-key-not-real}"
  local demo_offline="${SPECIT_OFFLINE_DEMO:-1}"

  if [[ "$MODE" == "auto" ]]; then
    type_line "$ ${SPECIT_BIN} init --force --demo"
    maybe_sleep
    (
      cd "$PROJECT_DIR" && \
      OPENAI_API_KEY="$demo_openai_key" \
      SPECIT_OFFLINE_DEMO="$demo_offline" \
      SPECIT_AUTO_INTERVIEW=1 \
      "$SPECIT_BIN" init --force --demo
    )
    maybe_sleep
    return
  fi

  type_line "$ ${SPECIT_BIN} init --force"
  maybe_sleep
  echo "Manual mode: complete interview, then quit Done screen with 'q' to continue demo."
  (cd "$PROJECT_DIR" && OPENAI_API_KEY="$demo_openai_key" SPECIT_OFFLINE_DEMO="$demo_offline" "$SPECIT_BIN" init --force)
  maybe_sleep
}

main() {
  type_line "# SpecIt Soup-to-Nuts Demo"
  maybe_sleep

  run_typed "rm -rf '$PROJECT_DIR'"
  run_typed "mkdir -p '$PROJECT_DIR'"

  make_demo_project

  run_typed "cd '$PROJECT_DIR' && pwd"
  run_typed "cd '$PROJECT_DIR' && rg --files"

  run_interview

  run_typed "cd '$PROJECT_DIR' && ls -la .spec"
  run_typed "cd '$PROJECT_DIR' && sed -n '1,80p' .spec"

  run_typed "cd '$PROJECT_DIR' && '$SPECIT_BIN' export --format agents.md"
  run_typed "cd '$PROJECT_DIR' && '$SPECIT_BIN' export --format claude"
  run_typed "cd '$PROJECT_DIR' && '$SPECIT_BIN' export --format cursor"

  run_typed "cd '$PROJECT_DIR' && '$SPECIT_BIN' validate" 1
  run_typed "cd '$PROJECT_DIR' && '$SPECIT_BIN' diff"

  run_typed "cd '$PROJECT_DIR' && ls -la AGENTS.md CLAUDE.md .cursor/rules"
  run_typed "cd '$PROJECT_DIR' && sed -n '1,80p' AGENTS.md"

  type_line "Demo complete. Project artifacts are in: $PROJECT_DIR"
}

main "$@"
