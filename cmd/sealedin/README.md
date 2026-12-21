# SealedIn catalog sync

Run `go run ./cmd/sealedin`, followed by `go run ./cmd/format`, from the repository root. The public https://api.sealedin.ai/v1/catalog needs no key and reports exact route IDs, USD-per-million-token prices and limits. Inference uses bearer auth at https://api.sealedin.ai/v1; see https://sealedin.ai/docs.md.

The command refreshes prices and context limits for reviewed entries. Default output is the gateway's 16,384-token default, bounded by the advertised ceiling. New entries are logged for review; missing entries fail before writing so default-model replacements are reviewed together with removals. Invalid/empty catalogs and duplicate IDs also leave the configuration unchanged.

## Capability review (2026-12-22)

The catalog does not declare capabilities. The initial 14 entries were checked against exact upstream routes in https://llm.chutes.ai/v1/models and https://cloud-api.near.ai/v1/models, including members of fallback aliases. Modified variants do not inherit capabilities from their base-model names. All listed routes advertise function tools. Vision follows the served route (and all members of an alias), not the weights; audio is not advertised.

The gateway strips template thinking switches and drops direct reasoning_effort. The pinned adapter does not turn thinking off for thinking.type=disabled. Reasoning models therefore use `always` without effort levels; the three Gemma routes default to non-thinking and have no reachable enable switch. Direct NEAR routes have an indirect thinking-budget-to-effort mapping which does not fit Catwalk's toggle/effort schema and is not exposed here.

Sources:
- https://github.com/sealedin/gateway/blob/80ef441a417d7c9c6bdb967ae3cdb5a5e9532421/gateway/config.yaml
- https://github.com/sealedin/gateway/blob/80ef441a417d7c9c6bdb967ae3cdb5a5e9532421/gateway/request_guard.py
- https://github.com/BerriAI/litellm/blob/49943cd52ea46aacf8db2e5cb2b890d580fe9bb4/litellm/llms/hosted_vllm/chat/transformation.py

SealedIn does not quote cache discounts; upstream cache prices are not copied. General-purpose clients do not independently verify SealedIn attestation. No paid inference calls were made when preparing this addition.
