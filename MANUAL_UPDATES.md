# Manual updates

Providers whose catalog carries no context window or output limit, so `cmd/<provider>` cannot be
written for them; their config is updated by hand from the provider's documentation.

## NexRoute

`internal/providers/configs/nexroute.json`. `GET https://nexroute.run/v1/models` lists the chat
models with their prices per million tokens (no key needed); it names no context window, so
`context_window`, `default_max_tokens`, `reasoning` and `capabilities` come from the per-model
reference under `https://nexroute.run/docs`. The embeddings, image and audio models of the catalog
are not chat models and are left out.
