module christiangeorgelucas/uri-template-tools

go 1.23

require (
	github.com/yosida95/uritemplate/v3 v3.0.2
	google.golang.org/protobuf v1.36.11
)

// Locally patched copy of github.com/yosida95/uritemplate/v3 — fixes a
// correctness bug in pctEncode (percent-encodes a rune's raw code point
// instead of its UTF-8 byte sequence, corrupting any non-ASCII variable
// value). See third_party/uritemplate/escape.go and the package
// retrospective for the full repro and rationale. BSD-3-Clause, same as
// upstream; LICENSE and copyright notice preserved in third_party/uritemplate.
replace github.com/yosida95/uritemplate/v3 => ./third_party/uritemplate
