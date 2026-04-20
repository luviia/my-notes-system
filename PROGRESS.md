# Progress

## Completed

### Backend
- Implemented user registration and login with JWT authentication.
- Added JWT middleware and protected API routes.
- Implemented note CRUD.
- Implemented folder tree management with nested folders.
- Added note search API.
- Added wiki-link parsing for `[[...]]`.
- Added backlinks API.
- Added graph API for note relationships.

### Frontend
- Initialized Vue 3 + Vite + TypeScript project in `frontend/`.
- Added login and register pages.
- Added auth store, router guards, token storage, and axios request wrapper.
- Built workspace layout with folder tree, note list, editor, and preview panel.
- Connected folder and note APIs.
- Added Markdown preview with `markdown-it`, `highlight.js`, and KaTeX.
- Added backlinks panel.
- Added search box and search result handling.
- Added knowledge graph page with ECharts.

## Current State
- Login, registration, folder creation, note creation, note editing, and note deletion are working.
- Markdown preview is working.
- Backlinks are displayed in the workspace.
- Graph page is available at `/graph`.
- Search is available in the workspace header.

## Next Recommended Tasks
- Make graph node click jump to the corresponding note in workspace.
- Add `[[` autocomplete for note titles.
- Implement synchronized scrolling between editor and preview.
- Improve responsive layout and UI polish.
- Add README deployment and usage documentation.

## Notes
- If backend code changes, restart backend with:

```powershell
go run main.go
```

- Frontend dev server command:

```powershell
cd frontend
npm run dev
```
