# Agent instructions

Before you start any work in this repository, read [`AGENTS.local.md`](AGENTS.local.md) in the
repository root and follow it. It holds the owner's personal agent rules.

`AGENTS.local.md` is gitignored. If it is missing, download it from the owner's public gist:

```bash
gh gist view c0272794569a95c1143f8e6117320b23 --raw --filename AGENTS.local.md > AGENTS.local.md
```

(Gist URL: https://gist.github.com/ppicom/c0272794569a95c1143f8e6117320b23)

## Project context

This repository is for an MCP server that lets an LLM shop at Mercadona
(https://tienda.mercadona.es). Read these before writing code:

- [`docs/REPORT.md`](docs/REPORT.md): findings, login strategy and the proposed MCP design
- [`docs/API_SPEC.md`](docs/API_SPEC.md): the reverse-engineered API
- [`docs/samples/`](docs/samples/): real API responses

Skills and agent settings live in `.agents/`. `.claude` is a symlink to it, so Codex and
Claude Code share the same files.
