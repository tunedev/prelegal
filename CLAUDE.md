# Prelegal Proect
---

## Overview

> This is a SaaS product to allow users to draft legal agreements based on templates in the templates directory. The user uses an AI chat in order to establish what document they want and how to fill in the fields. The available documents are covered in catalog.json file in the project root, included here: 

@catalog.json

The AI chat is implemented — see Implementation Status below for what currently exists.

## Development process
---

When instructed to build a feature:

1. Use your Atlassian tools to read the feature instructions from Jira
2. Develop the feature - do not skip any step from the feature-dev step process
3. Thoroughly test the feature with unit and integration tests and fix any issues
4. Submit a PR using your github tools

## AI design
---

When writing code to make calls to LLMs, use your streaming ensure calls to OpenRouter is relatively looking fast to the user the model to use are `openai/gpt-oss-120b:free`, `qwen/qwen3-next-80b-a3b-instruct:free`, `openrouter/free`. you should use Structured outputs so that you can interpret the results and populate fields in the legal document.

There is an `OPENROUTER_API_KEY` in the .env file in the root.

## Technical design
---

The entire project should be packaged into a Docker container.   
The backend should be in backend/ using golang and echo.   
The frontend should still be in frontend/ 
The database should use sqlite and should be created form scratch each time the Docker container is brought up, allowing for a users table with signup and signin. 
Consider statically building the frontend and serving it via golang, if that will work.   
There should be scripts in scripts/ for:  
```bash
# Mac
scripts/start-mac.sh # Start
scripts/stop-mac.sh  # Stop

# Linux
scripts/start-linux.sh # Start
scripts/stop-linux.sh # Stop

# Windows
scripts/start-windows.ps1 # Start
scripts/stop-windows.ps1 # Stop
```
Backend available at http://localhost:8000

## Color Scheme
- Accent yellow: `#ecad0a`
- Blue Primary: `#209dd7`
- Purple Secondary: `#753991` (submit buttons)
- Dark Navy: `#032147` (headings)
- Gray Text `#888888`

## Implementation Status

- **PL-1 (done)**: Mutual NDA creator frontend (SvelteKit), form-driven, PDF export via browser print.
- **PL-2 (done)**: CommonPaper legal document template dataset added to `templates/`.
- **PL-3 (done)**: V1 technical foundation — Go/Echo backend in `backend/`, SQLite recreated from scratch on each startup with a `users` table (schema only, no signup/signin endpoints yet), frontend statically built and embedded into the Go binary via `go:embed` with SPA fallback, single multi-stage `Dockerfile`, and start/stop scripts in `scripts/` for Mac/Linux/Windows. Login is currently fake: it sets a client-side flag and does not call the backend.
- **PL-4 (done)**: Freeform AI chat replacing the NDA form. Streaming OpenRouter reply over SSE plus a structured-output extraction pass that populates the document fields.
- **PL-5 (done)**: Expanded to all supported document types via a data-driven registry (`backend/assets/documents.json` + embedded `backend/assets/templates/`). The chat first helps the user pick a document (explaining and offering the closest supported option when they ask for an unsupported one), then gathers that document's fields. Prompts and the extraction JSON schema are generated per document from the registry; the preview is one generic renderer (`GenericDocument.svelte`) that fills each template's server-rendered standard terms. Extracted values are normalized (proper nouns capitalized, job-title abbreviations like "CTO" expanded to "Chief Technology Officer").
- **PL-6 (done)**: Multiple users and final polish. Real cookie-session auth (bcrypt, `sessions` table, `/api/signup` `/api/login` `/api/logout` `/api/me`, per-route auth middleware); signup + login screens with a client-side guard via `/api/me`. Generated documents auto-save to a per-user `documents` table and appear under "My documents" (`/api/drafts` CRUD); reopening a saved document loads it back into the chat + preview editor. A draft disclaimer appears both as a UI banner and in the rendered document footer. SaaS polish across the login, chat, and history screens. The database is still recreated from scratch on each startup.
- **Not yet built**: nothing outstanding from the current PL backlog.
