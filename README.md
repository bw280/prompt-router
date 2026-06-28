# prompt-router

Prefix router for prompt traffic. One INI file maps prompt prefixes to named
handlers, the CLI resolves a single prompt, and `serve` exposes the same table
over HTTP. Standard library only.

Source: https://github.com/bw280/prompt-router

## Quick start

    go run . route --rules routes.ini --prompt "classify: is this urgent?"

    {
      "prompt": "classify: is this urgent?",
      "route": "classify",
      "handler": "classify",
      "prefix": "classify:",
      "matched": true,
      "reason": "longest prefix matched"
    }

Serve the same table over HTTP:

    go run . serve --rules routes.ini --addr 127.0.0.1:8080

    $ curl -s -X POST http://127.0.0.1:8080/route \
        -H 'Content-Type: application/json' \
        -d '{"prompt":"summarize: v2 release notes"}'
    {"prompt":"summarize: v2 release notes","route":"summarize","handler":"summarize","prefix":"summarize:","matched":true,"reason":"longest prefix matched"}

## Rules file

Sections are routes. `prefix` and `handler` are required. Duplicate names,
duplicate prefixes, unknown keys, and sections without a prefix fail when the
file loads, not on the first request.

    [summarize]
    prefix = summarize:
    handler = summarize

## Commands and flags

| Command | Flag | Default | Purpose |
| --- | --- | --- | --- |
| route | --rules | routes.ini | rules file to load |
| route | --prompt | none | prompt text to resolve |
| serve | --rules | routes.ini | rules file to load |
| serve | --addr | 127.0.0.1:8080 | HTTP listen address |

Exit codes: 0 on success, 1 when no prefix matches or the listener stops,
2 for usage and rules file errors.

## HTTP API

`POST /route` accepts `{"prompt": "..."}` and answers with the decision JSON,
200 when a handler matched and 404 when nothing did. `GET /healthz` returns
`ok`. Every decision is appended to stderr as a single JSON line.

## Project layout

    main.go         CLI entry point, flags, HTTP handler
    rules.go        INI parser and validation
    router.go       longest prefix matching
    router_test.go  parser and router tests

## Development

    go vet ./...
    go test ./...

Licensed under MIT; see LICENSE.
