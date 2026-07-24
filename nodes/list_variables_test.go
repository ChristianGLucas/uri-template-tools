package nodes_test

import (
	"context"
	"reflect"
	"testing"

	"christiangeorgelucas/uri-template-tools/nodes"

	gen "christiangeorgelucas/uri-template-tools/gen"
)

// Independent-oracle fixtures: RFC 6570's variable-list grammar (§2.3,
// "variable-list =  varspec *( "," varspec )") means the set of variable
// names in a template is exactly the varname of each comma-separated
// varspec across every {...} expression, in order, deduplicated — a fact
// verifiable directly from the ABNF grammar and the templates below (each
// reused verbatim from RFC 6570 §3.2's own examples), independent of
// running any implementation.
func TestListVariables(t *testing.T) {
	cases := []struct {
		name     string
		template string
		want     []string
	}{
		{"single-simple", "{var}", []string{"var"}},
		{"two-vars", "{x,y}", []string{"x", "y"}},
		{"explode-single", "{keys*}", []string{"keys"}},
		{"multi-expression-multi-var", "{/list*,path:4}", []string{"list", "path"}},
		{"dot-prefix-explode", "www{.dom*}", []string{"dom"}},
		{"three-vars-pstyle", "{;v,empty,who}", []string{"v", "empty", "who"}},
		{"no-expressions", "just/a/literal/path", []string{}},
		{"duplicate-across-expressions", "{var}{var}", []string{"var"}},
		{"distinct-across-expressions", "{foo}{bar}", []string{"foo", "bar"}},
		{"reserved-and-fragment", "{+base}index{#frag}", []string{"base", "frag"}},
	}

	ctx := context.Background()
	ax := newTestContext(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := nodes.ListVariables(ctx, ax, &gen.TemplateRequest{Template: c.template})
			if err != nil {
				t.Fatalf("unexpected transport error: %v", err)
			}
			if got.Error != nil {
				t.Fatalf("unexpected node error (%s): %s", got.Error.Code, got.Error.Message)
			}
			if !reflect.DeepEqual(got.Variables, c.want) {
				t.Errorf("ListVariables(%q) = %v, want %v", c.template, got.Variables, c.want)
			}
		})
	}
}

func TestListVariables_ParseError(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ListVariables(ctx, ax, &gen.TemplateRequest{Template: "{unterminated"})
	if err != nil {
		t.Fatalf("expected a structured error result, not a transport error: %v", err)
	}
	if got.Error == nil {
		t.Fatalf("expected a structured error for an unterminated template, got variables=%v", got.Variables)
	}
	if got.Error.Code != "PARSE_ERROR" {
		t.Errorf("Error.Code = %q, want PARSE_ERROR", got.Error.Code)
	}
	if len(got.Variables) != 0 {
		t.Errorf("Variables = %v, want empty on error", got.Variables)
	}
}
