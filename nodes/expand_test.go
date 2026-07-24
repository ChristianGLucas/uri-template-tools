package nodes_test

import (
	"context"
	"encoding/json"
	"testing"

	"christiangeorgelucas/uri-template-tools/nodes"

	gen "christiangeorgelucas/uri-template-tools/gen"
)

// Independent-oracle fixtures: hand-copied VERBATIM from RFC 6570's own
// worked example — the spec's canonical variable table (§3.2.1)
//
//	count := ("one", "two", "three")
//	dom   := ("example", "com")
//	dub   := "me/too"
//	hello := "Hello World!"
//	half  := "50%"
//	var   := "value"
//	who   := "fred"
//	base  := "http://example.com/home/"
//	path  := "/foo/bar"
//	list  := ("red", "green", "blue")
//	keys  := [("semi",";"),("dot","."),("comma",",")]
//	v     := "6"
//	x     := "1024"
//	y     := "768"
//	empty := ""
//	empty_keys := []
//	undef (absent)
//
// and the exact expansions RFC 6570 §3.2.2 through §3.2.9 publish for it —
// NOT a same-library round-trip. Fetched directly from
// https://www.rfc-editor.org/rfc/rfc6570.txt and transcribed unmodified.
// Each case's rfcRef names the exact table row it reproduces.
func TestExpand(t *testing.T) {
	const varsJSON = `{
		"count": ["one", "two", "three"],
		"dom": ["example", "com"],
		"dub": "me/too",
		"hello": "Hello World!",
		"half": "50%",
		"var": "value",
		"who": "fred",
		"base": "http://example.com/home/",
		"path": "/foo/bar",
		"list": ["red", "green", "blue"],
		"keys": {"semi": ";", "dot": ".", "comma": ","},
		"v": "6",
		"x": "1024",
		"y": "768",
		"empty": "",
		"empty_keys": {}
	}`

	cases := []struct {
		name     string
		rfcRef   string
		template string
		want     string
	}{
		// §3.2.2 Simple String Expansion
		{"simple-var", "RFC6570 §3.2.2", "{var}", "value"},
		{"simple-hello", "RFC6570 §3.2.2", "{hello}", "Hello%20World%21"},
		{"simple-half", "RFC6570 §3.2.2", "{half}", "50%25"},
		{"simple-empty", "RFC6570 §3.2.2", "O{empty}X", "OX"},
		{"simple-undef", "RFC6570 §3.2.2", "O{undef}X", "OX"},
		{"simple-x-y", "RFC6570 §3.2.2", "{x,y}", "1024,768"},
		{"simple-x-hello-y", "RFC6570 §3.2.2", "{x,hello,y}", "1024,Hello%20World%21,768"},
		{"simple-q-x-empty", "RFC6570 §3.2.2", "?{x,empty}", "?1024,"},
		{"simple-q-x-undef", "RFC6570 §3.2.2", "?{x,undef}", "?1024"},
		{"simple-q-undef-y", "RFC6570 §3.2.2", "?{undef,y}", "?768"},
		{"simple-var-prefix3", "RFC6570 §3.2.2", "{var:3}", "val"},
		{"simple-var-prefix30", "RFC6570 §3.2.2", "{var:30}", "value"},
		{"simple-list", "RFC6570 §3.2.2", "{list}", "red,green,blue"},
		{"simple-list-explode", "RFC6570 §3.2.2", "{list*}", "red,green,blue"},
		{"simple-keys", "RFC6570 §3.2.2", "{keys}", "semi,%3B,dot,.,comma,%2C"},
		{"simple-keys-explode", "RFC6570 §3.2.2", "{keys*}", "semi=%3B,dot=.,comma=%2C"},
		// §3.2.3 Reserved Expansion
		{"reserved-var", "RFC6570 §3.2.3", "{+var}", "value"},
		{"reserved-hello", "RFC6570 §3.2.3", "{+hello}", "Hello%20World!"},
		{"reserved-half", "RFC6570 §3.2.3", "{+half}", "50%25"},
		{"reserved-base-noop", "RFC6570 §3.2.3", "{base}index", "http%3A%2F%2Fexample.com%2Fhome%2Findex"},
		{"reserved-base", "RFC6570 §3.2.3", "{+base}index", "http://example.com/home/index"},
		{"reserved-empty", "RFC6570 §3.2.3", "O{+empty}X", "OX"},
		{"reserved-undef", "RFC6570 §3.2.3", "O{+undef}X", "OX"},
		{"reserved-path", "RFC6570 §3.2.3", "{+path}/here", "/foo/bar/here"},
		{"reserved-here-ref", "RFC6570 §3.2.3", "here?ref={+path}", "here?ref=/foo/bar"},
		{"reserved-up-path-var", "RFC6570 §3.2.3", "up{+path}{var}/here", "up/foo/barvalue/here"},
		{"reserved-x-hello-y", "RFC6570 §3.2.3", "{+x,hello,y}", "1024,Hello%20World!,768"},
		{"reserved-path-x", "RFC6570 §3.2.3", "{+path,x}/here", "/foo/bar,1024/here"},
		{"reserved-path-prefix6", "RFC6570 §3.2.3", "{+path:6}/here", "/foo/b/here"},
		{"reserved-list", "RFC6570 §3.2.3", "{+list}", "red,green,blue"},
		{"reserved-list-explode", "RFC6570 §3.2.3", "{+list*}", "red,green,blue"},
		{"reserved-keys", "RFC6570 §3.2.3", "{+keys}", "semi,;,dot,.,comma,,"},
		{"reserved-keys-explode", "RFC6570 §3.2.3", "{+keys*}", "semi=;,dot=.,comma=,"},
		// §3.2.4 Fragment Expansion
		{"fragment-var", "RFC6570 §3.2.4", "{#var}", "#value"},
		{"fragment-hello", "RFC6570 §3.2.4", "{#hello}", "#Hello%20World!"},
		{"fragment-half", "RFC6570 §3.2.4", "{#half}", "#50%25"},
		{"fragment-empty", "RFC6570 §3.2.4", "foo{#empty}", "foo#"},
		{"fragment-undef", "RFC6570 §3.2.4", "foo{#undef}", "foo"},
		{"fragment-x-hello-y", "RFC6570 §3.2.4", "{#x,hello,y}", "#1024,Hello%20World!,768"},
		{"fragment-path-x", "RFC6570 §3.2.4", "{#path,x}/here", "#/foo/bar,1024/here"},
		{"fragment-path-prefix6", "RFC6570 §3.2.4", "{#path:6}/here", "#/foo/b/here"},
		{"fragment-list", "RFC6570 §3.2.4", "{#list}", "#red,green,blue"},
		{"fragment-list-explode", "RFC6570 §3.2.4", "{#list*}", "#red,green,blue"},
		{"fragment-keys", "RFC6570 §3.2.4", "{#keys}", "#semi,;,dot,.,comma,,"},
		{"fragment-keys-explode", "RFC6570 §3.2.4", "{#keys*}", "#semi=;,dot=.,comma=,"},
		// §3.2.5 Label Expansion with Dot-Prefix
		{"label-who", "RFC6570 §3.2.5", "{.who}", ".fred"},
		{"label-who-who", "RFC6570 §3.2.5", "{.who,who}", ".fred.fred"},
		{"label-half-who", "RFC6570 §3.2.5", "{.half,who}", ".50%25.fred"},
		{"label-dom-explode", "RFC6570 §3.2.5", "www{.dom*}", "www.example.com"},
		{"label-var", "RFC6570 §3.2.5", "X{.var}", "X.value"},
		{"label-empty", "RFC6570 §3.2.5", "X{.empty}", "X."},
		{"label-undef", "RFC6570 §3.2.5", "X{.undef}", "X"},
		{"label-var-prefix3", "RFC6570 §3.2.5", "X{.var:3}", "X.val"},
		{"label-list", "RFC6570 §3.2.5", "X{.list}", "X.red,green,blue"},
		{"label-list-explode", "RFC6570 §3.2.5", "X{.list*}", "X.red.green.blue"},
		{"label-keys", "RFC6570 §3.2.5", "X{.keys}", "X.semi,%3B,dot,.,comma,%2C"},
		{"label-keys-explode", "RFC6570 §3.2.5", "X{.keys*}", "X.semi=%3B.dot=..comma=%2C"},
		{"label-empty-keys", "RFC6570 §3.2.5", "X{.empty_keys}", "X"},
		{"label-empty-keys-explode", "RFC6570 §3.2.5", "X{.empty_keys*}", "X"},
		// §3.2.6 Path Segment Expansion
		{"path-who", "RFC6570 §3.2.6", "{/who}", "/fred"},
		{"path-who-who", "RFC6570 §3.2.6", "{/who,who}", "/fred/fred"},
		{"path-half-who", "RFC6570 §3.2.6", "{/half,who}", "/50%25/fred"},
		{"path-who-dub", "RFC6570 §3.2.6", "{/who,dub}", "/fred/me%2Ftoo"},
		{"path-var", "RFC6570 §3.2.6", "{/var}", "/value"},
		{"path-var-empty", "RFC6570 §3.2.6", "{/var,empty}", "/value/"},
		{"path-var-undef", "RFC6570 §3.2.6", "{/var,undef}", "/value"},
		{"path-var-x", "RFC6570 §3.2.6", "{/var,x}/here", "/value/1024/here"},
		{"path-var-prefix1", "RFC6570 §3.2.6", "{/var:1,var}", "/v/value"},
		{"path-list", "RFC6570 §3.2.6", "{/list}", "/red,green,blue"},
		{"path-list-explode", "RFC6570 §3.2.6", "{/list*}", "/red/green/blue"},
		{"path-list-explode-prefix4", "RFC6570 §3.2.6", "{/list*,path:4}", "/red/green/blue/%2Ffoo"},
		{"path-keys", "RFC6570 §3.2.6", "{/keys}", "/semi,%3B,dot,.,comma,%2C"},
		{"path-keys-explode", "RFC6570 §3.2.6", "{/keys*}", "/semi=%3B/dot=./comma=%2C"},
		// §3.2.7 Path-Style Parameter Expansion
		{"pstyle-who", "RFC6570 §3.2.7", "{;who}", ";who=fred"},
		{"pstyle-half", "RFC6570 §3.2.7", "{;half}", ";half=50%25"},
		{"pstyle-empty", "RFC6570 §3.2.7", "{;empty}", ";empty"},
		{"pstyle-v-empty-who", "RFC6570 §3.2.7", "{;v,empty,who}", ";v=6;empty;who=fred"},
		{"pstyle-v-bar-who", "RFC6570 §3.2.7", "{;v,bar,who}", ";v=6;who=fred"},
		{"pstyle-x-y", "RFC6570 §3.2.7", "{;x,y}", ";x=1024;y=768"},
		{"pstyle-x-y-empty", "RFC6570 §3.2.7", "{;x,y,empty}", ";x=1024;y=768;empty"},
		{"pstyle-x-y-undef", "RFC6570 §3.2.7", "{;x,y,undef}", ";x=1024;y=768"},
		{"pstyle-hello-prefix5", "RFC6570 §3.2.7", "{;hello:5}", ";hello=Hello"},
		{"pstyle-list", "RFC6570 §3.2.7", "{;list}", ";list=red,green,blue"},
		{"pstyle-list-explode", "RFC6570 §3.2.7", "{;list*}", ";list=red;list=green;list=blue"},
		{"pstyle-keys", "RFC6570 §3.2.7", "{;keys}", ";keys=semi,%3B,dot,.,comma,%2C"},
		{"pstyle-keys-explode", "RFC6570 §3.2.7", "{;keys*}", ";semi=%3B;dot=.;comma=%2C"},
		// §3.2.8 Form-Style Query Expansion
		{"query-who", "RFC6570 §3.2.8", "{?who}", "?who=fred"},
		{"query-half", "RFC6570 §3.2.8", "{?half}", "?half=50%25"},
		{"query-x-y", "RFC6570 §3.2.8", "{?x,y}", "?x=1024&y=768"},
		{"query-x-y-empty", "RFC6570 §3.2.8", "{?x,y,empty}", "?x=1024&y=768&empty="},
		{"query-x-y-undef", "RFC6570 §3.2.8", "{?x,y,undef}", "?x=1024&y=768"},
		{"query-var-prefix3", "RFC6570 §3.2.8", "{?var:3}", "?var=val"},
		{"query-list", "RFC6570 §3.2.8", "{?list}", "?list=red,green,blue"},
		{"query-list-explode", "RFC6570 §3.2.8", "{?list*}", "?list=red&list=green&list=blue"},
		{"query-keys", "RFC6570 §3.2.8", "{?keys}", "?keys=semi,%3B,dot,.,comma,%2C"},
		{"query-keys-explode", "RFC6570 §3.2.8", "{?keys*}", "?semi=%3B&dot=.&comma=%2C"},
		// §3.2.9 Form-Style Query Continuation
		{"cont-who", "RFC6570 §3.2.9", "{&who}", "&who=fred"},
		{"cont-half", "RFC6570 §3.2.9", "{&half}", "&half=50%25"},
		{"cont-fixed-x", "RFC6570 §3.2.9", "?fixed=yes{&x}", "?fixed=yes&x=1024"},
		{"cont-x-y-empty", "RFC6570 §3.2.9", "{&x,y,empty}", "&x=1024&y=768&empty="},
		{"cont-x-y-undef", "RFC6570 §3.2.9", "{&x,y,undef}", "&x=1024&y=768"},
		{"cont-var-prefix3", "RFC6570 §3.2.9", "{&var:3}", "&var=val"},
		{"cont-list", "RFC6570 §3.2.9", "{&list}", "&list=red,green,blue"},
		{"cont-list-explode", "RFC6570 §3.2.9", "{&list*}", "&list=red&list=green&list=blue"},
		{"cont-keys", "RFC6570 §3.2.9", "{&keys}", "&keys=semi,%3B,dot,.,comma,%2C"},
		{"cont-keys-explode", "RFC6570 §3.2.9", "{&keys*}", "&semi=%3B&dot=.&comma=%2C"},
	}

	ctx := context.Background()
	ax := newTestContext(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := nodes.Expand(ctx, ax, &gen.ExpandRequest{
				Template:      c.template,
				VariablesJson: varsJSON,
			})
			if err != nil {
				t.Fatalf("unexpected transport error: %v", err)
			}
			if got.Error != nil {
				t.Fatalf("unexpected node error (%s): %s", got.Error.Code, got.Error.Message)
			}
			if got.Uri != c.want {
				t.Errorf("%s: Expand(%q) = %q, want %q (%s)", c.name, c.template, got.Uri, c.want, c.rfcRef)
			}
		})
	}

	// Determinism: repeat one case and confirm identical output.
	t.Run("deterministic", func(t *testing.T) {
		in := &gen.ExpandRequest{Template: "{/list*,path:4}", VariablesJson: varsJSON}
		first, err := nodes.Expand(ctx, ax, in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		second, err := nodes.Expand(ctx, ax, in)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if first.Uri != second.Uri {
			t.Errorf("non-deterministic: %q vs %q", first.Uri, second.Uri)
		}
	})
}

func TestExpand_ParseError(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.Expand(ctx, ax, &gen.ExpandRequest{
		Template:      "{unterminated",
		VariablesJson: `{}`,
	})
	if err != nil {
		t.Fatalf("expected a structured error result, not a transport error: %v", err)
	}
	if got.Error == nil {
		t.Fatalf("expected a structured error for an unterminated template, got uri=%q", got.Uri)
	}
	if got.Error.Code != "PARSE_ERROR" {
		t.Errorf("Error.Code = %q, want PARSE_ERROR", got.Error.Code)
	}
	if got.Uri != "" {
		t.Errorf("Uri = %q, want empty on error", got.Uri)
	}
}

func TestExpand_InvalidVariables(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	cases := []struct {
		name          string
		variablesJSON string
	}{
		{"not-json", `not json at all`},
		{"top-level-array", `["a","b"]`},
		{"non-string-scalar", `{"x": 42}`},
		{"mixed-array", `{"x": ["a", 2, "c"]}`},
		{"non-string-object-value", `{"x": {"a": 1}}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := nodes.Expand(ctx, ax, &gen.ExpandRequest{
				Template:      "{x}",
				VariablesJson: c.variablesJSON,
			})
			if err != nil {
				t.Fatalf("expected a structured error result, not a transport error: %v", err)
			}
			if got.Error == nil {
				t.Fatalf("expected a structured error for variables_json=%q, got uri=%q", c.variablesJSON, got.Uri)
			}
			if got.Error.Code != "INVALID_VARIABLES" {
				t.Errorf("Error.Code = %q, want INVALID_VARIABLES", got.Error.Code)
			}
		})
	}
}

func TestExpand_BlankVariablesIsNoVariables(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.Expand(ctx, ax, &gen.ExpandRequest{
		Template:      "/search{?q}",
		VariablesJson: "",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Error != nil {
		t.Fatalf("unexpected node error: %s: %s", got.Error.Code, got.Error.Message)
	}
	if got.Uri != "/search" {
		t.Errorf("Uri = %q, want %q (undefined var omits the whole expression)", got.Uri, "/search")
	}
}

// TestExpand_NonASCII is a regression test for a CRITICAL bug found in
// third-party peer review (2026-07-24): the wrapped library's upstream
// v3.0.2 percent-encodes a variable value's raw Unicode CODE POINT instead
// of its UTF-8 BYTE SEQUENCE, corrupting every non-ASCII character (e.g.
// "café" expanded to the meaningless "caf%E9" instead of the correct
// "caf%C3%A9"). Fixed by a local vendored patch (third_party/uritemplate,
// go.mod replace directive) to escape.go's pctEncode. The oracle values
// below are INDEPENDENT of the wrapped library: they are Python's stdlib
// urllib.parse.quote("café") == "caf%C3%A9" and
// urllib.parse.quote("日本語") == "%E6%97%A5%E6%9C%AC%E8%AA%9E" — verified by
// running `python3 -c "import urllib.parse; print(urllib.parse.quote(...))"`
// — which implements the same RFC 3986 §2.1 pct-encoding rule (encode each
// UTF-8 octet) via a wholly separate implementation.
func TestExpand_NonASCII(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	cases := []struct {
		name     string
		template string
		value    string
		want     string
	}{
		{"latin-accented", "{q}", "café", "caf%C3%A9"},
		{"cjk", "{q}", "日本語", "%E6%97%A5%E6%9C%AC%E8%AA%9E"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			varsJSON, err := json.Marshal(map[string]string{"q": c.value})
			if err != nil {
				t.Fatalf("failed to build fixture JSON: %v", err)
			}

			got, err := nodes.Expand(ctx, ax, &gen.ExpandRequest{
				Template:      c.template,
				VariablesJson: string(varsJSON),
			})
			if err != nil {
				t.Fatalf("unexpected transport error: %v", err)
			}
			if got.Error != nil {
				t.Fatalf("unexpected node error (%s): %s", got.Error.Code, got.Error.Message)
			}
			if got.Uri != c.want {
				t.Errorf("Expand(%q, %q) = %q, want %q", c.template, c.value, got.Uri, c.want)
			}

			// Round-trip: MatchUri must recover the original string exactly.
			matchGot, err := nodes.MatchUri(ctx, ax, &gen.MatchUriRequest{Template: c.template, Uri: got.Uri})
			if err != nil {
				t.Fatalf("unexpected transport error from MatchUri: %v", err)
			}
			if matchGot.Error != nil {
				t.Fatalf("unexpected MatchUri error: %s: %s", matchGot.Error.Code, matchGot.Error.Message)
			}
			if !matchGot.Matched {
				t.Fatalf("MatchUri did not match its own Expand output %q against %q", got.Uri, c.template)
			}
			var extracted map[string]string
			if err := json.Unmarshal([]byte(matchGot.VariablesJson), &extracted); err != nil {
				t.Fatalf("VariablesJson %q did not decode: %v", matchGot.VariablesJson, err)
			}
			if extracted["q"] != c.value {
				t.Errorf("round-trip: MatchUri extracted %q, want original %q", extracted["q"], c.value)
			}
		})
	}
}
