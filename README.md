# uri-template-tools

RFC 6570 URI Templates for the [Axiom](https://axiomide.com) marketplace — expand a template plus variable bindings into a concrete URI, reverse-match a URI against a template to extract its variables, list a template's variable names, and validate template syntax. Wraps the BSD-3-Clause [`github.com/yosida95/uritemplate/v3`](https://github.com/yosida95/uritemplate) Go library, a pure (zero-dependency) implementation of the full URI Template Level 4 grammar.

## Use it from your agent or app

Every node in this package is a **live, auto-scaling API endpoint** on the
[Axiom](https://axiomide.com) marketplace — call it from an AI agent or your
own code, with nothing to self-host.

**📦 See it on the marketplace:**
https://dev.axiomide.com/marketplace/christiangeorgelucas/uri-template-tools@0.1.0

**Hook it up to an AI agent (MCP).** Add Axiom's hosted MCP server to any MCP
client and every node becomes a typed tool your agent can call — search the
catalog, inspect a schema, and invoke it directly.

```bash
# Claude Code
claude mcp add --transport http axiom https://api.axiomide.com/mcp \
  --header "Authorization: Bearer $AXIOM_API_KEY"
```

Claude Desktop, Cursor, or any config-based client:

```json
{
  "mcpServers": {
    "axiom": {
      "type": "http",
      "url": "https://api.axiomide.com/mcp",
      "headers": { "Authorization": "Bearer YOUR_AXIOM_API_KEY" }
    }
  }
}
```

**Call it from the CLI.**

```bash
axiom invoke christiangeorgelucas/uri-template-tools/Expand --input '{"template": "/search{?q,lang}", "variables_json": "{\"q\":\"hello\",\"lang\":\"en\"}"}'
```

**Call it over HTTP.**

```bash
curl -X POST https://api.axiomide.com/invocations/v1/nodes/christiangeorgelucas/uri-template-tools/0.1.0/Expand \
  -H "Authorization: Bearer $AXIOM_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{"template": "/search{?q,lang}", "variables_json": "{\"q\":\"hello\",\"lang\":\"en\"}"}'
```

### Get started free

Install the CLI:

```bash
# macOS / Linux — Homebrew
brew install axiomide/tap/axiom

# macOS / Linux — install script
curl -fsSL https://raw.githubusercontent.com/AxiomIDE/axiom-releases/main/install.sh | sh
```

**Windows:** download the `windows/amd64` `.zip` from the
[releases page](https://github.com/AxiomIDE/axiom-releases/releases), unzip
it, and put `axiom.exe` on your `PATH`.

Then `axiom version` to verify, `axiom login` (GitHub or Google) to
authenticate, and create an API key under **Console → API Keys**. Docs and
sign-up at **[axiomide.com](https://axiomide.com)**.

## Nodes

- **Expand** — parse an RFC 6570 URI Template and expand it against a set of variable bindings into a concrete URI reference. Honors all four operator levels (simple `{var}`, reserved `{+var}`, fragment `{#var}`, label `{.var}`, path-segment `{/var}`, path-style `{;var}`, query `{?var}`, query-continuation `{&var}`) plus prefix (`{var:3}`) and explode (`{var*}`) modifiers, exactly as written in the template text.
- **ListVariables** — parse a template and return every distinct variable name it references, in first-encountered order, deduplicated.
- **ValidateTemplate** — check whether a string is syntactically valid RFC 6570 URI Template syntax, without expanding or matching it.
- **MatchUri** — reverse-match a candidate URI against a template and extract the variable bindings that would expand the template back to that URI (the inverse of Expand).

### Variable value shape

Every node represents variable bindings as `variables_json`, a JSON object whose values are one of the three shapes RFC 6570 §2.3 defines:

- a JSON **string** → RFC 6570 "string" value
- a JSON **array of strings** → RFC 6570 "list" value
- a JSON **object of strings** → RFC 6570 "associative array" (KV) value

A variable the template references but that's absent (or explicitly `null`) expands as RFC 6570 "undefined" — never an error.

## Design notes

- **Pure string transforms.** No node performs a network fetch, filesystem access, or shell/eval of any kind.
- **Zero transitive dependencies.** The wrapped library's own `go.sum` is empty — its whole dependency tree is the Go standard library.
- **Structured errors.** A malformed template or malformed `variables_json` always returns a structured `UriTemplateError{code, message}`, never a raw panic or crash.
- **Deliberate omissions** from the wrapped library's surface (see the package's proto doc-comments and the retrospective for full reasoning): a panic-on-error convenience constructor, a trivial template-echo getter, and the library's internal unnamed-capture-group regexp (superseded by `MatchUri`'s safe, name-keyed extraction).
- **Vendored with a correctness patch.** `internal/uritemplate/` is a locally patched copy of `github.com/yosida95/uritemplate/v3` v3.0.2 (BSD-3-Clause, attribution preserved) — upstream's `pctEncode` percent-encodes a variable value's raw Unicode code point instead of its UTF-8 byte sequence, corrupting any non-ASCII value (e.g. `"café"` expanded to `"caf%E9"` instead of the RFC 3986/6570-correct `"caf%C3%A9"`). Fixed with a one-line change to `pctEncode`; see `internal/uritemplate/escape.go` and the package retrospective for the full repro and why it's vendored as an ordinary internal package rather than a `go.mod` `replace` directive (a local-path `replace` target isn't present early enough in the Axiom build pipeline's generated Dockerfile layer order).

## License

MIT — see [LICENSE](./LICENSE). Built for the Axiom marketplace.
