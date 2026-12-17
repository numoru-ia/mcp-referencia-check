# mcp-referencia-check

Read-only check of the **MCP reference servers** (`github.com/modelcontextprotocol/servers`) that your
MCP client configuration files launch. It lists every reference server it finds, the version pinned in
the config, and whether that version is below the lowest release with every published fix.

Companion to the Numoru article
[«Los avisos de los servidores de referencia de MCP no llegan a tu escáner»](https://numoru.com/en/contributions/servidores-referencia-mcp-avisos-sin-escaner).

## Why

Between 2026-11-11 and 2026-12-11 the reference servers repository published 55 security advisories,
34 of them for `mcp-server-git`; release v2.7.0 alone fixed 32 (5 critical). They are repository
advisories: on 2026-12-17 the OSV API, PyPI's JSON API and npm's bulk advisory endpoint returned no
vulnerabilities for affected versions such as `mcp-server-git` 2026.11.27 or
`@modelcontextprotocol/server-filesystem` 2.4.1. A dependency scanner that relies on those sources stays
silent, so this tool compares versions against a catalog taken from the release notes instead.

It also catches the trap described in the v2.8.0 release notes: the TypeScript servers moved from date
versions (2025.x, 2026.x) to semantic versions, so package managers rank 2.4.3 *below* 2026.8.31 and never
offer the fix as an upgrade.

## What it does and does not do

- Reads JSON files with an `mcpServers` or `servers` object whose entries have `command` and `args`.
- Recognises `npx` package specs (`@modelcontextprotocol/server-filesystem@2.4.1`), `uvx`/pip specs
  (`mcp-server-git==2026.11.27`, `mcp-server-git@2026.11.27`, `--from …`), `python -m mcp_server_git`
  and paths to an installed `mcp-server-git` binary.
- Never runs the configured servers and makes **no network calls**. Unpinned entries are reported as
  `unpinned`: pass what is really installed with `-installed package=version`.
- Does not cover Docker images, forks, or community servers. The catalog is a snapshot (see
  `internal/catalog`); check the [advisories page](https://github.com/modelcontextprotocol/servers/security/advisories)
  for anything newer.

## Usage

```sh
go install github.com/numoru-ia/mcp-referencia-check/cmd/mcp-referencia-check@latest

mcp-referencia-check -catalog                  # minimum fixed versions and their release
mcp-referencia-check path/to/mcp-config.json   # plain table
mcp-referencia-check -md -ci a.json b.json     # Markdown; exit 2 if anything is below the fix
mcp-referencia-check -installed mcp-server-git=2026.12.5 .mcp.json
```

Statuses: `ok`, `vulnerable`, `date-versioned` (npm 2025.x/2026.x line, fails `-ci`), `unpinned`,
`latest-tag`, `no-advisory`.

## Demo

```sh
go build -o bin/ ./cmd/...
./examples/demo.sh
```

The configs in `examples/configs` are fictitious.

## License

Apache 2.0. See `LICENSE` and `NOTICE`. Not affiliated with the Model Context Protocol project or Anthropic.
