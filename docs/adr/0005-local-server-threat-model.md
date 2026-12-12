# 5. Lock down the local server

Status: accepted

## Context

`strata` serves on 127.0.0.1. That sounds private, but any web page the user has open can make the browser send requests to localhost. The server can also show source excerpts, so a careless version would let a malicious page read the user's code.

## Decision

Every request goes through these checks:

1. Bind to 127.0.0.1 only.
2. GET and HEAD only.
3. The `Host` header must be exactly `127.0.0.1:<port>` or `localhost:<port>`. This blocks DNS rebinding, where an attacker's domain starts resolving to 127.0.0.1 after the page loads.
4. Requests marked `Sec-Fetch-Site: cross-site` are refused.
5. Source excerpts are served only for paths that appear in the report's file list (an exact allow-list). Reads go through `os.Root`, so `..`, absolute paths and symlinks pointing outside the repository fail even if the allow-list were wrong.
6. A strict Content-Security-Policy. The only outside origin the page may contact is Google's Gemini API.

## Consequences

- No login or token is needed for a single-user local tool.
- `server_test.go` covers each rule, including a rebinding Host header and a traversal path.
