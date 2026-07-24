package nodes

import (
	"context"

	"christiangeorgelucas/uri-template-tools/internal/uritemplate"

	"christiangeorgelucas/uri-template-tools/axiom"
	gen "christiangeorgelucas/uri-template-tools/gen"
)

// ValidateTemplate checks whether a string is syntactically valid RFC 6570
// URI Template syntax, without expanding or matching it. Returns
// valid=true on success; valid=false with a structured PARSE_ERROR naming
// the parse failure otherwise. The underlying parser is a linear
// hand-written scanner over the template text (no recursion whose depth is
// driven by input structure), so it never panics on malformed input — a
// bad template is always a normal (valid=false) result, not an error path
// fault.
func ValidateTemplate(ctx context.Context, ax axiom.Context, input *gen.TemplateRequest) (*gen.ValidateTemplateResult, error) {
	_, err := uritemplate.New(input.Template)
	if err != nil {
		return &gen.ValidateTemplateResult{
			Valid: false,
			Error: &gen.UriTemplateError{
				Code:    "PARSE_ERROR",
				Message: err.Error(),
			},
		}, nil
	}

	return &gen.ValidateTemplateResult{Valid: true}, nil
}
