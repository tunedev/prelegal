# Prelegal

Draft common business legal agreements through a conversation. Instead of
filling out a form, you chat with an AI assistant that figures out which
document you need, asks for the relevant details, and fills in a
lawyer-reviewed template you can preview and export as a PDF.

Templates are the [Common Paper](https://commonpaper.com) standard agreements —
created by a committee of 40+ attorneys — so the output is grounded in
real, widely-used legal language rather than generated from scratch.

> **Disclaimer:** Documents produced by Prelegal are drafts for convenience and
> do not constitute legal advice. Have any agreement reviewed by a qualified
> attorney before signing.

## Features

- **Conversational drafting.** A freeform chat picks the right document and
  gathers its fields; no rigid forms.
- **A catalog of document types.** Mutual NDA, Cloud Service Agreement, DPA,
  Professional Services Agreement, SLA, Software License, Partnership, Pilot,
  Design Partner, BAA, and AI Addendum (see [`catalog.json`](catalog.json)).
  Ask for an unsupported document and the assistant explains and offers the
  closest supported one.
- **Live preview and PDF export.** The filled document renders as you chat and
  exports via the browser's print dialog.
- **Accounts and history.** Sign up, and your documents auto-save to
  "My documents" so you can reopen and keep editing them.

## How it works

```
Browser (SvelteKit SPA)
   |  chat messages
   v
Go / Echo backend  ---->  OpenRouter (free LLMs)
   |  1. stream a conversational reply (SSE)
   |  2. structured-output pass extracts the document's fields
   v
Document registry (backend/assets/documents.json + templates)
   |  fields + rendered standard terms
   v
Generic renderer fills the template -> preview -> PDF
```

Each supported document is described once in a data-driven registry; the chat
prompt, the extraction JSON schema, and the preview are all generated from that
description. The SvelteKit frontend is built to static assets and embedded into
the Go binary, so the whole app ships as a single container.

## Tech stack

| Layer     | Choice                                                              |
| --------- | ------------------------------------------------------------------ |
| Backend   | Go 1.25, [Echo](https://echo.labstack.com), pure-Go SQLite (`modernc.org/sqlite`), [goldmark](https://github.com/yuin/goldmark) |
| Frontend  | [SvelteKit](https://kit.svelte.dev) (Svelte 5), Tailwind CSS, static adapter |
| AI        | [OpenRouter](https://openrouter.ai) — streaming replies + structured outputs |
| Packaging | Single multi-stage Docker image; SQLite recreated on each start     |

## Quick start (Docker)

You need [Docker](https://docs.docker.com/get-docker/) and an
[OpenRouter API key](https://openrouter.ai/keys) (the app uses free models).

```bash
cp .env.example .env
# edit .env and set OPENROUTER_API_KEY=...

# macOS
scripts/start-mac.sh
# Linux
scripts/start-linux.sh
# Windows (PowerShell)
scripts/start-windows.ps1
```

The app is served at **http://localhost:8000**. Stop it with the matching
`scripts/stop-*` script.

## Local development

For hot-reload while developing, run the two processes separately. Vite proxies
`/api` to the backend, so cookies and API calls work across both.

**Requirements:** Go 1.25+ and Node 24+.

**Terminal 1 — backend** (serves the API on `:8000`):

```bash
cd backend
set -a; source ../.env; set +a   # loads OPENROUTER_API_KEY
go run .
```

**Terminal 2 — frontend** (Vite dev server on `:5173`):

```bash
cd frontend
npm install
npm run dev
```

Open the Vite URL that's printed (http://localhost:5173).

Notes:

- The backend embeds `backend/web/static` at compile time. A small placeholder
  is committed so `go run`/`go build` work without a frontend build; the Docker
  image builds the real frontend and copies it in.
- The server honors a `PORT` env var (default `8000`) if you need to run it on a
  different port.

## Project structure

```
backend/           Go + Echo API, SQLite, OpenRouter client
  assets/          documents.json registry + embedded templates
  web/static/      embedded SvelteKit build (placeholder in the repo)
frontend/          SvelteKit SPA (chat, preview, auth, history)
templates/         Common Paper source templates (the dataset)
scripts/           per-OS start/stop wrappers around Docker
catalog.json       the list of supported document types
Dockerfile         multi-stage build (frontend -> Go binary -> alpine)
```

## Testing

```bash
cd backend && go test ./...     # backend unit + integration tests
cd frontend && npm test         # Vitest component/logic tests
```

Both suites run without network access; the OpenRouter client is mocked.

## Contributing

1. Create a feature branch: `git checkout -b feature/<short-description>`.
2. Make focused, incremental changes and keep functions small and clearly named.
3. Prefer the latest library APIs; avoid over-engineering and defensive code.
4. Add or update tests, and make sure both suites pass.
5. Open a pull request against `main` describing what changed and why.

Please keep the codebase free of emojis in code, logs, and print statements, and
keep this README concise.

## License

[MIT](LICENSE) © Sanusi Babatunde
