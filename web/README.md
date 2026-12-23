# Holdshelf web UI

The SvelteKit single-page app for Holdshelf (Svelte 5 runes, SvelteKit 3, Tailwind, TanStack Query).
It is built with `adapter-static` into `build/` and embedded in the Go binary. See the
[root README](../README.md) and [ARCHITECTURE.md](../ARCHITECTURE.md).

```sh
bun install
bun run dev       # Vite on :5173, proxies /api to the Go server on :8080
bun run gen:api   # regenerate src/lib/api/schema.d.ts from ../api/openapi.yaml
bun run test      # vitest (component tests need: bunx playwright install chromium)
bun run lint:all && bun run check
```
