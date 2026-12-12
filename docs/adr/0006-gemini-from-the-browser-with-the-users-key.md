# 6. Call Gemini from the browser with the user's own key

Status: accepted

## Context

"Explain this file" is optional and needs an LLM. A server-side key would make the hosted version cost money per visitor and would mean storing a secret. Sending the user's key to our server would mean handling someone else's secret.

## Decision

The user pastes their own Gemini key. It is stored in `sessionStorage`, or in `localStorage` only if they tick "Remember on this device". The browser calls `generativelanguage.googleapis.com` directly, which the CSP allows explicitly. Strata's servers never see the key or the prompt.

The model is `gemini-flash-lite-latest` with `thinkingLevel: low`, streamed over server-sent events. Measured on 2026-12-12: the default flash model with unlimited thinking spent 865 of a 900-token budget on thinking and returned 31 words. With low thinking it took 35 seconds to the first token. Flash-Lite with low thinking started in about 4 seconds and finished every answer.

## Consequences

- No per-visitor cost, and no secret in our infrastructure.
- The prompt contains metrics, partner file names, commit subjects and, only in the local CLI and only if the box is ticked, the first 300 lines of the file. The hosted version never has source to send.
