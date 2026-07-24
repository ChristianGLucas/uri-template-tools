package nodes_test

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"

	"christiangeorgelucas/uri-template-tools/nodes"

	gen "christiangeorgelucas/uri-template-tools/gen"
)

// Independent-oracle fixtures: expected extractions are hand-computed from
// RFC 6570's own expansion semantics (§3.2.6/§3.2.8), not produced by first
// running Expand and copying its output. "/red/green/blue" is exactly the
// RFC 6570 §3.2.6 published expansion of {/list*} against list=(red,green,
// blue) — matching it back against the same template must recover
// list=["red","green","blue"] by construction of the RFC's own semantics,
// independent of which code path (Expand vs Match) computes it.
func TestMatchUri_Match(t *testing.T) {
	cases := []struct {
		name     string
		template string
		uri      string
		want     map[string]interface{}
	}{
		{
			name:     "simple-query-vars",
			template: "/search{?q,lang}",
			uri:      "/search?q=hello&lang=en",
			want:     map[string]interface{}{"q": "hello", "lang": "en"},
		},
		{
			name:     "path-segment-explode-list",
			template: "{/list*}",
			uri:      "/red/green/blue",
			want:     map[string]interface{}{"list": []interface{}{"red", "green", "blue"}},
		},
		{
			name:     "single-path-var",
			template: "{/who}",
			uri:      "/fred",
			want:     map[string]interface{}{"who": "fred"},
		},
	}

	ctx := context.Background()
	ax := newTestContext(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := nodes.MatchUri(ctx, ax, &gen.MatchUriRequest{Template: c.template, Uri: c.uri})
			if err != nil {
				t.Fatalf("unexpected transport error: %v", err)
			}
			if got.Error != nil {
				t.Fatalf("unexpected node error (%s): %s", got.Error.Code, got.Error.Message)
			}
			if !got.Matched {
				t.Fatalf("MatchUri(%q, %q).Matched = false, want true", c.template, c.uri)
			}

			var gotVars map[string]interface{}
			if err := json.Unmarshal([]byte(got.VariablesJson), &gotVars); err != nil {
				t.Fatalf("VariablesJson %q did not decode as JSON: %v", got.VariablesJson, err)
			}
			if !reflect.DeepEqual(gotVars, c.want) {
				t.Errorf("MatchUri(%q, %q).VariablesJson = %v, want %v", c.template, c.uri, gotVars, c.want)
			}
		})
	}
}

func TestMatchUri_NoMatch(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.MatchUri(ctx, ax, &gen.MatchUriRequest{
		Template: "/search{?q}",
		Uri:      "/completely/different/path",
	})
	if err != nil {
		t.Fatalf("unexpected transport error: %v", err)
	}
	if got.Error != nil {
		t.Fatalf("a non-match must not be an error: %s: %s", got.Error.Code, got.Error.Message)
	}
	if got.Matched {
		t.Fatalf("Matched = true, want false for a non-matching URI")
	}
	if got.VariablesJson != "{}" {
		t.Errorf("VariablesJson = %q, want %q on no-match", got.VariablesJson, "{}")
	}
}

func TestMatchUri_ParseError(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.MatchUri(ctx, ax, &gen.MatchUriRequest{
		Template: "{unterminated",
		Uri:      "/anything",
	})
	if err != nil {
		t.Fatalf("expected a structured error result, not a transport error: %v", err)
	}
	if got.Error == nil {
		t.Fatalf("expected a structured error for an unterminated template")
	}
	if got.Error.Code != "PARSE_ERROR" {
		t.Errorf("Error.Code = %q, want PARSE_ERROR", got.Error.Code)
	}
	if got.Matched {
		t.Errorf("Matched = true, want false when the template itself fails to parse")
	}
}

// Round-trip determinism: invoking MatchUri twice on the same input
// produces byte-identical output.
func TestMatchUri_Deterministic(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)
	in := &gen.MatchUriRequest{Template: "{/list*}", Uri: "/red/green/blue"}

	first, err := nodes.MatchUri(ctx, ax, in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	second, err := nodes.MatchUri(ctx, ax, in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if first.VariablesJson != second.VariablesJson {
		t.Errorf("non-deterministic: %q vs %q", first.VariablesJson, second.VariablesJson)
	}
}
