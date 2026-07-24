package nodes

import (
	"context"

	"christiangeorgelucas/uri-template-tools/internal/uritemplate"

	"christiangeorgelucas/uri-template-tools/axiom"
	gen "christiangeorgelucas/uri-template-tools/gen"
)

// Expand parses an RFC 6570 URI Template and expands it against a set of
// variable bindings into a concrete URI reference, honoring all four
// operator levels (simple {var}, reserved {+var}, fragment {#var}, label
// {.var}, path-segment {/var}, path-style {;var}, query {?var},
// query-continuation {&var}) plus prefix ({var:3}) and explode ({var*})
// modifiers — exactly as written in the template text; there is no
// separate "operator level" input. A syntactically invalid template
// returns a structured PARSE_ERROR; variable bindings that don't decode to
// a string, an array of strings, or an object of strings return
// INVALID_VARIABLES. A variable the template references but that is
// absent from variables_json (or explicitly null) expands as RFC 6570
// "undefined" — never an error.
func Expand(ctx context.Context, ax axiom.Context, input *gen.ExpandRequest) (*gen.ExpandResult, error) {
	tmpl, err := uritemplate.New(input.Template)
	if err != nil {
		return &gen.ExpandResult{Error: &gen.UriTemplateError{
			Code:    "PARSE_ERROR",
			Message: err.Error(),
		}}, nil
	}

	vars, err := parseVariablesJSON(input.VariablesJson)
	if err != nil {
		return &gen.ExpandResult{Error: &gen.UriTemplateError{
			Code:    "INVALID_VARIABLES",
			Message: err.Error(),
		}}, nil
	}

	uri, err := tmpl.Expand(vars)
	if err != nil {
		// Not reachable via any JSON-decoded string (encoding/json never
		// produces invalid UTF-8), but the underlying escaper does have an
		// error return — surface it structurally rather than dropping it.
		return &gen.ExpandResult{Error: &gen.UriTemplateError{
			Code:    "INTERNAL",
			Message: err.Error(),
		}}, nil
	}

	return &gen.ExpandResult{Uri: uri}, nil
}
