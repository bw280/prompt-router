package main

import (
	"errors"
	"strings"
	"testing"
)

const sampleRules = `
[summarize]
prefix = summarize:
handler = summarize

[classify]
prefix = classify:
handler = classify

[summarize-long]
prefix = summarize:long:
handler = summarize_deep
`

func TestParseRules(t *testing.T) {
	routes, err := ParseRules(strings.NewReader(sampleRules))
	if err != nil {
		t.Fatalf("ParseRules: %v", err)
	}
	if len(routes) != 3 {
		t.Fatalf("got %d routes, want 3", len(routes))
	}
	first := routes[0]
	if first.Name != "summarize" || first.Prefix != "summarize:" || first.Handler != "summarize" {
		t.Fatalf("unexpected first route: %+v", first)
	}
}

func TestParseRulesRejectsBadInput(t *testing.T) {
	cases := []struct{ name, input string }{
		{"missing handler", "[a]\nprefix = a:\n"},
		{"missing prefix", "[a]\nhandler = h\n"},
		{"duplicate name", "[a]\nprefix = a:\nhandler = h\n[a]\nprefix = b:\nhandler = h\n"},
		{"duplicate prefix", "[a]\nprefix = x:\nhandler = h\n[b]\nprefix = x:\nhandler = h\n"},
		{"unknown key", "[a]\nprefix = a:\nhandler = h\ntimeout = 3\n"},
		{"orphan key", "prefix = a:\n"},
		{"empty file", "\n\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseRules(strings.NewReader(tc.input)); err == nil {
				t.Fatalf("expected an error for %s", tc.name)
			}
		})
	}
}

func TestRouterPicksLongestPrefix(t *testing.T) {
	routes, err := ParseRules(strings.NewReader(sampleRules))
	if err != nil {
		t.Fatalf("ParseRules: %v", err)
	}
	decision, err := NewRouter(routes).Route("summarize:long: the release notes")
	if err != nil {
		t.Fatalf("Route: %v", err)
	}
	if decision.Handler != "summarize_deep" {
		t.Fatalf("handler = %q, want summarize_deep", decision.Handler)
	}
	if !decision.Matched || decision.Route != "summarize-long" {
		t.Fatalf("unexpected decision: %+v", decision)
	}
}

func TestRouterUnmatched(t *testing.T) {
	router := NewRouter([]Route{{Name: "summarize", Prefix: "summarize:", Handler: "summarize"}})
	for _, prompt := range []string{"", "   ", "translate: hello"} {
		decision, err := router.Route(prompt)
		if !errors.Is(err, ErrNoRoute) {
			t.Fatalf("Route(%q) err = %v, want ErrNoRoute", prompt, err)
		}
		if decision.Matched {
			t.Fatalf("Route(%q) should not be matched", prompt)
		}
	}
}
