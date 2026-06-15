# prompt-router

Prefix router for prompt traffic. One INI file maps prompt prefixes to named
handlers; the CLI resolves a single prompt and `serve` exposes the table over
HTTP.

    go run . route --rules routes.ini --prompt "classify: is this urgent?"

Source: https://github.com/bw280/prompt-router
