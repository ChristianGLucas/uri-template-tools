package nodes

import (
	"context"

	"christiangeorgelucas/uri-template-tools/internal/uritemplate"

	"christiangeorgelucas/uri-template-tools/axiom"
	gen "christiangeorgelucas/uri-template-tools/gen"
)

// ListVariables parses an RFC 6570 URI Template and returns every distinct
// variable name it references, in first-encountered order, deduplicated
// (a name used in two expressions is reported once). It does NOT report a
// variable's modifiers (explode "*" / prefix-length ":N") — the wrapped
// library's public API exposes names only (Varnames); Expand and MatchUri
// still honor modifiers correctly, since they operate on the library's own
// internal parsed form. A syntactically invalid template returns a
// structured PARSE_ERROR with an empty variable list.
func ListVariables(ctx context.Context, ax axiom.Context, input *gen.TemplateRequest) (*gen.ListVariablesResult, error) {
	tmpl, err := uritemplate.New(input.Template)
	if err != nil {
		return &gen.ListVariablesResult{Error: &gen.UriTemplateError{
			Code:    "PARSE_ERROR",
			Message: err.Error(),
		}}, nil
	}

	return &gen.ListVariablesResult{Variables: tmpl.Varnames()}, nil
}
