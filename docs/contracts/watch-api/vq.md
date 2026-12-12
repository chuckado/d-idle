# GET /api/vault query parameters

The parameter table (every parameter of `parseVaultQuery` in `internal/watch/vaultapi.go`, with default and range, each
cited to code) lives in `docs/watch-api.md`, section "Vault list query"; `TestDocVaultQueryParams` fails when a
parameter in the code is missing from it. Reply shapes a client may pin are the goldens in
`internal/watch/testdata/contract/` (`vault-tabs-on`, `vault-tabs-off`, `vault-item-*`, `hero-*`, `config-*`,
`events-*`); a reply may add paths, never lose one (`UPDATE_CONTRACT=1` rewrites them, read the diff).

## Event stream resume (contract 1.4)

`GET /api/events` honours `Last-Event-ID` (or `?since=N`): the retained bumps after the cursor are replayed, `hello` gains
`resumed` or `gap`. Rules and tests: `docs/watch.md` ("SSE resume"), `internal/watch/events_resume_test.go`.
