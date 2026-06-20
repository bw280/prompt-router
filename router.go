package main

import (
	"errors"
	"sort"
	"strings"
)

// ErrNoRoute reports that no prefix matched the prompt.
var ErrNoRoute = errors.New("no route matched")

// Router dispatches prompts to the handler behind the longest matching prefix.
type Router struct {
	routes []Route
}

// NewRouter copies routes and orders them longest prefix first.
func NewRouter(routes []Route) *Router {
	sorted := make([]Route, len(routes))
	copy(sorted, routes)
	sort.SliceStable(sorted, func(i, j int) bool {
		if len(sorted[i].Prefix) != len(sorted[j].Prefix) {
			return len(sorted[i].Prefix) > len(sorted[j].Prefix)
		}
		return sorted[i].Name < sorted[j].Name
	})
	return &Router{routes: sorted}
}

// Decision is the logged outcome of routing one prompt.
type Decision struct {
	Prompt  string `json:"prompt"`
	Route   string `json:"route"`
	Handler string `json:"handler"`
	Prefix  string `json:"prefix"`
	Matched bool   `json:"matched"`
	Reason  string `json:"reason"`
}

// Route resolves prompt against the ordered table.
func (r *Router) Route(prompt string) (Decision, error) {
	decision := Decision{Prompt: prompt}
	trimmed := strings.TrimSpace(prompt)
	if trimmed == "" {
		decision.Reason = "empty prompt"
		return decision, ErrNoRoute
	}
	for _, route := range r.routes {
		if strings.HasPrefix(trimmed, route.Prefix) {
			decision.Route = route.Name
			decision.Handler = route.Handler
			decision.Prefix = route.Prefix
			decision.Matched = true
			decision.Reason = "longest prefix matched"
			return decision, nil
		}
	}
	decision.Reason = "no prefix matched"
	return decision, ErrNoRoute
}
