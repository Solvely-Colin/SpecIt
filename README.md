# SpecIt

[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8?style=flat&logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Built with Charm](https://raw.githubusercontent.com/charmbracelet/charm/refs/heads/main/img/badge.svg)](https://charm.sh)

**The AI interview that writes your project spec.**

SpecIt runs an adaptive AI interview in your terminal, extracts a structured `.spec` YAML file from your answers, and exports it to any AI coding tool's native format. One source of truth for every tool.

---

## What is SpecIt?

Every AI coding tool invented its own format for the same information: what you're building and how you want it built. You end up maintaining an `AGENTS.md` for one tool, a `CLAUDE.md` for another, `.cursorrules` for a third, and they all drift apart.

SpecIt fixes this by sitting one layer above all of them. You answer questions about your project once, in a conversational terminal interview. SpecIt writes a structured `.spec` file. From that single file, you export to whatever format any tool expects.

The interview is the product. The `.spec` file is the artifact. The exports are just consequences.

---

## Why?

Without SpecIt, you're in an N×M situation: N projects times M tools means N×M config files to write and keep in sync.

With SpecIt, it's N+M: one interview per project, one exporter per tool. Add a new tool to your workflow and run `specit export`. Switch tools entirely and your project context travels with you.

```
Without SpecIt:
  project-a/AGENTS.md      ← write it
  project-a/CLAUDE.md      ← write it again
  project-a/.cursorrules   ← write it a third time
  project-b/AGENTS.md      ← start over

With SpecIt:
  project-a/.spec          ← one interview
  project-a/AGENTS.md      ← generated
  project-a/CLAUDE.md      ← generated
  project-a/.cursorrules   ← generated
  project-b/.spec          ← one interview
```

---

## Features

- **Adaptive AI interview** — starts with vision, not tech stack. Follows up on your specific answers, not a fixed script
- **Codebase auto-detection** — scans existing projects for languages, frameworks, databases, and directory structure across 12+ languages
- **Export to any format** — generates `AGENTS.md`, `CLAUDE.md`, and Cursor `.mdc` rules files from one source
- **Validation engine** — checks your codebase against the spec with 6 built-in rules; CI-friendly exit codes
- **Drift detection** — notices when your code diverges from the spec and offers to reconcile
- **Git-based plugin system** — install community exporters, validators, and interview extensions with `specit plugin add <repo>`

---

## Quick Start

```bash
# Install
go install github.com/Solvely-Colin/specit@latest

# Run the interview
specit init

# Export to your AI tool of choice
specit export --format agents.md
specit export --format claude
specit export --format cursor

# Validate your codebase against the spec
specit validate
```

---

## Commands

| Command | Description |
|---------|-------------|
| `specit init` | Run the AI interview and generate a `.spec` file |
| `specit export` | Export `.spec` to one or all supported tool formats |
| `specit validate` | Check codebase against spec rules; use `--ci` for pipelines |
| `specit diff` | Detect drift between your spec and current codebase |
| `specit plugin` | Manage plugins: `add`, `list`, `remove` |
| `specit version` | Print version information |

---

## .spec Format

The `.spec` file is YAML with a strict JSON Schema for core sections. It's machine-readable for tools and human-editable when you need to make quick changes.

```yaml
project:
  name: my-app
  description: A real-time collaboration tool for small teams
  goals:
    - Sub-100ms latency for live cursors
    - Works offline with sync on reconnect
  non_goals:
    - Mobile apps (web only for v1)

domain:
  context: B2B SaaS, teams of 2-20 people
  key_concepts:
    - workspace: isolated environment per organization
    - presence: real-time awareness of who's online

architecture:
  patterns: [event-driven, CQRS]
  directory_structure: feature-based under src/
  data_flow: client → WebSocket → event bus → projections

stack:
  languages: [TypeScript]
  frameworks: [Next.js 14, tRPC]
  databases: [PostgreSQL, Redis]
  deployment: Vercel + Railway

style:
  formatting: Prettier defaults
  naming: camelCase functions, PascalCase components
  imports: absolute paths from src/

constraints:
  - never use class components
  - max file length 300 lines
  - no direct database access from UI components
  - all API routes must validate with Zod
```

---

## Supported Exports

| Format | File | Description |
|--------|------|-------------|
| `agents.md` | `AGENTS.md` | OpenAI/Linux Foundation standard, compatible with 20+ tools |
| `claude` | `CLAUDE.md` | Claude Code project instructions |
| `cursor` | `.cursor/rules/*.mdc` | Cursor IDE rule files |

Run `specit export` with no flags to generate all detected formats at once.

---

## AI Providers

SpecIt auto-detects available providers from your environment:

- **OpenAI** — detected from `OPENAI_API_KEY`
- **Anthropic** — detected from `ANTHROPIC_API_KEY`
- **Ollama** — detected from a running local instance

On first run, SpecIt shows what it found and lets you pick. No configuration file needed. Bring your own keys.

---

## Installation

**Go install (recommended):**

```bash
go install github.com/Solvely-Colin/specit@latest
```

Requires Go 1.22+.

**Build from source:**

```bash
git clone https://github.com/Solvely-Colin/specit
cd specit
make build
```

**Binary releases:** Coming soon.

---

## Contributing

Issues and PRs are welcome. If you're building an exporter for a tool that isn't supported yet, the plugin system is the right place for it.

[Open an issue](https://github.com/Solvely-Colin/specit/issues) to report bugs, request features, or discuss ideas before opening a large PR.

---

## License

MIT. See [LICENSE](LICENSE).
