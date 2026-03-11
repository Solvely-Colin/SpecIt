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
specit export --format specit
specit export --format gsd
specit export --format gsd-2

# Validate your codebase against the spec
specit validate
```

## Supported Exports

SpecIt (.specit/), GSD (.planning/), GSD-2 (.gsd/)

## More

Full documentation: [github.com/Solvely-Colin/SpecIt](https://github.com/Solvely-Colin/SpecIt)
