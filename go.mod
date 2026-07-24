module christiangeorgelucas/uri-template-tools

go 1.23

require google.golang.org/protobuf v1.36.11

// internal/uritemplate is a vendored, locally patched copy of
// github.com/yosida95/uritemplate/v3 v3.0.2 (BSD-3-Clause; LICENSE and
// copyright notices preserved in internal/uritemplate/). It is NOT an
// external module dependency (deliberately not a `replace` directive) —
// a Go `replace ... => ./local/dir` target must exist BEFORE `go mod
// download` runs, which the Axiom build pipeline's generated Dockerfile
// does in an early `COPY go.mod ./` layer, before the rest of the repo is
// copied in; that ordering makes any local-path replace fail the build
// with "no such file or directory". Vendoring as an ordinary internal
// package sidesteps the whole layer-ordering problem. See
// internal/uritemplate/escape.go for the one-line correctness patch
// (pctEncode now percent-encodes a rune's UTF-8 byte sequence instead of
// its raw code point) and the package retrospective for the full story.
