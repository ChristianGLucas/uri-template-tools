package nodes_test

import (
	"context"
	"testing"

	"christiangeorgelucas/uri-template-tools/nodes"

	gen "christiangeorgelucas/uri-template-tools/gen"
)

// Independent-oracle fixtures: valid cases are RFC 6570 §3.2 example
// templates (Level 1-4 grammar all satisfied). Invalid cases are grounded
// directly in the RFC 6570 ABNF (§2.2/§2.3): an empty expression violates
// "1*( varspec )" (variable-list requires at least one varspec — RFC's own
// grammar comment for expression: "operator, if present, MUST be one of
// the reserved values (rejects op-reserved: '=', ',', '!', '@', '|', which
// §2.2 explicitly reserves for future extension and disallows in a
// conforming template today), and a "{" with no closing "}" fails the URI
// Template's own top-level production entirely.
func TestValidateTemplate(t *testing.T) {
	cases := []struct {
		name     string
		template string
		want     bool
	}{
		{"rfc-simple", "{var}", true},
		{"rfc-reserved", "{+path}/here", true},
		{"rfc-fragment", "{#path,x}/here", true},
		{"rfc-label-explode", "www{.dom*}", true},
		{"rfc-path-segment-prefix", "{/list*,path:4}", true},
		{"rfc-pathstyle", "{;x,y}", true},
		{"rfc-query", "{?x,y,empty}", true},
		{"rfc-query-continuation", "?fixed=yes{&x}", true},
		{"literal-only-no-expression", "just/a/literal/path", true},
		{"empty-template", "", true},
		{"unclosed-brace", "{unterminated", false},
		{"empty-expression", "{}", false},
		{"op-reserved-equals", "{=var}", false},     // RFC 6570 §2.2 op-reserved
		{"op-reserved-comma", "{,var}", false},      // RFC 6570 §2.2 op-reserved
		{"op-reserved-bang", "{!var}", false},       // RFC 6570 §2.2 op-reserved
		{"invalid-prefix-length", "{var:0}", false}, // RFC 6570 §2.4.1: max-length must be [1,9999]
		{"leading-dot-varname", "{.foo.}", false},
	}

	ctx := context.Background()
	ax := newTestContext(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := nodes.ValidateTemplate(ctx, ax, &gen.TemplateRequest{Template: c.template})
			if err != nil {
				t.Fatalf("unexpected transport error: %v", err)
			}
			if got.Valid != c.want {
				t.Errorf("ValidateTemplate(%q).Valid = %v, want %v (error=%v)", c.template, got.Valid, c.want, got.Error)
			}
			if c.want && got.Error != nil {
				t.Errorf("ValidateTemplate(%q): unexpected error on a valid template: %s: %s", c.template, got.Error.Code, got.Error.Message)
			}
			if !c.want {
				if got.Error == nil {
					t.Fatalf("ValidateTemplate(%q): expected a structured error for an invalid template", c.template)
				}
				if got.Error.Code != "PARSE_ERROR" {
					t.Errorf("ValidateTemplate(%q): Error.Code = %q, want PARSE_ERROR", c.template, got.Error.Code)
				}
			}
		})
	}
}
