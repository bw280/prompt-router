package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// Route is one prefix to handler mapping loaded from the rules file.
type Route struct {
	Name    string
	Prefix  string
	Handler string
}

// LoadRules opens path and parses the rules it contains.
func LoadRules(path string) ([]Route, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open rules: %w", err)
	}
	defer f.Close()
	return ParseRules(f)
}

// ParseRules reads INI style sections. Unknown keys and missing fields are
// rejected so a typo in the rules file fails at load time, not on the first
// request.
func ParseRules(r io.Reader) ([]Route, error) {
	var routes []Route
	seen := make(map[string]bool)
	current := -1
	scanner := bufio.NewScanner(r)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(text, ";") {
			continue
		}
		if strings.HasPrefix(text, "[") {
			if !strings.HasSuffix(text, "]") {
				return nil, fmt.Errorf("line %d: malformed section header", line)
			}
			name := strings.TrimSpace(text[1 : len(text)-1])
			if name == "" {
				return nil, fmt.Errorf("line %d: empty section name", line)
			}
			if seen[name] {
				return nil, fmt.Errorf("line %d: duplicate route %q", line, name)
			}
			seen[name] = true
			routes = append(routes, Route{Name: name})
			current = len(routes) - 1
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok || current < 0 {
			return nil, fmt.Errorf("line %d: expected key = value inside a route section", line)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch key {
		case "prefix":
			routes[current].Prefix = value
		case "handler":
			routes[current].Handler = value
		default:
			return nil, fmt.Errorf("line %d: unknown key %q", line, key)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return routes, validateRoutes(routes)
}

func validateRoutes(routes []Route) error {
	if len(routes) == 0 {
		return fmt.Errorf("rules define no routes")
	}
	prefixes := make(map[string]string, len(routes))
	for _, route := range routes {
		if route.Prefix == "" {
			return fmt.Errorf("route %q has no prefix", route.Name)
		}
		if route.Handler == "" {
			return fmt.Errorf("route %q has no handler", route.Name)
		}
		if other, ok := prefixes[route.Prefix]; ok {
			return fmt.Errorf("route %q reuses the prefix of %q", route.Name, other)
		}
		prefixes[route.Prefix] = route.Name
	}
	return nil
}
