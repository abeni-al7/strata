# 8. Only GitHub owner/name, and git with everything risky turned off

Status: accepted

## Context

A public endpoint that runs `git clone` on user input is an obvious target. URLs can point at internal services (SSRF), `ext::` transports run commands, and repositories can carry hooks or huge histories.

## Decision

- The API accepts only a GitHub `owner/name`, checked against GitHub's own naming rules. The clone URL is always built by the server as `https://github.com/<owner>/<name>.git`. A URL with any other host is rejected before anything runs.
- git runs with `protocol.allow=never` plus `protocol.https.allow=always`, an empty credential helper, `core.hooksPath=/dev/null`, no system or global config, no terminal prompts, a low-speed abort and a 3-minute job timeout.
- Before cloning, the GitHub API reports the repository's size. Anything over 250 MB is refused with a message pointing to the CLI.
- The clone is a full single-branch clone, not a blobless one. With `--filter=blob:none`, `git log --numstat` would fetch every historical file version one network round trip at a time.
- New analyses are rate-limited to 6 per client address per hour. Requests for a repository already in the queue don't count.
- Error messages are mapped to fixed sentences, so git's stderr and server paths never reach the client.
- The container runs as an unprivileged user.

## Consequences

- No private repositories in hosted mode. That's deliberate: they need the CLI.
- Tests cover the parser with SSRF-style inputs, the error mapping, CORS and the rate limit.
