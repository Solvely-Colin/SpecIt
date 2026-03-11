# specit-cli

**One interview. One spec. Every AI tool.**

SpecIt runs an adaptive AI conversation in your terminal, captures everything into a structured `.spec` file, and exports to any AI coding tool's native format.

## Install

```bash
npm install -g specit-cli
```

## Usage

```bash
# Run the interview
specit init

# Export to your tools
specit export --format claude
specit export --format cursor
specit export --format agents.md

# Validate your codebase against the spec
specit validate
```

## Supported Exports

AGENTS.md, CLAUDE.md, Cursor, Windsurf, Cline, GitHub Copilot, SpecIt, GSD, GSD-2

## More

Full documentation: [github.com/Solvely-Colin/SpecIt](https://github.com/Solvely-Colin/SpecIt)
