package nodes

import (
	"context"

	"christiangeorgelucas/uri-template-tools/internal/uritemplate"

	"christiangeorgelucas/uri-template-tools/axiom"
	gen "christiangeorgelucas/uri-template-tools/gen"
)

// MatchUri reverse-matches a candidate URI against an RFC 6570 URI
// Template and extracts the variable bindings that would expand the
// template back to that URI — the inverse of Expand. matched=false (with
// variables_json="{}") is the normal, non-error result for a URI that
// does not fit the template's shape; error is set only when `template`
// itself fails to parse — a template-side problem, not a non-match.
// Extracted values are always the RFC 6570 "string" or "list" shape — the
// wrapped library's matcher never reconstructs an associative-array (KV)
// value from a match, since a matched capture carries no marker
// distinguishing "list" from "associative array" beyond element count.
func MatchUri(ctx context.Context, ax axiom.Context, input *gen.MatchUriRequest) (*gen.MatchUriResult, error) {
	tmpl, err := uritemplate.New(input.Template)
	if err != nil {
		return &gen.MatchUriResult{
			Matched:       false,
			VariablesJson: "{}",
			Error: &gen.UriTemplateError{
				Code:    "PARSE_ERROR",
				Message: err.Error(),
			},
		}, nil
	}

	matched := tmpl.Match(input.Uri)
	if matched == nil {
		return &gen.MatchUriResult{Matched: false, VariablesJson: "{}"}, nil
	}

	varsJSON, err := valuesToJSON(matched)
	if err != nil {
		// Unreachable in practice (marshaling a map[string]interface{} of
		// plain strings/[]string never fails), but never surface a raw
		// error from an internal step without a structured wrapper.
		return &gen.MatchUriResult{
			Matched:       false,
			VariablesJson: "{}",
			Error: &gen.UriTemplateError{
				Code:    "INTERNAL",
				Message: err.Error(),
			},
		}, nil
	}

	return &gen.MatchUriResult{Matched: true, VariablesJson: varsJSON}, nil
}
