# Progress

## 2026-04-20 Update

### Today Completed

#### Backend
- Added admin role support to the user system.
- Extended JWT payload to include user role information.
- Added admin-only APIs:
  - `GET /api/admin/users`
  - `DELETE /api/admin/users/:id`
  - `PUT /api/admin/users/:id/password`
- Added admin permission middleware and route protection.
- Added default admin bootstrap on startup.
- Fixed admin user deletion logic:
  - delete user with hard delete instead of soft delete
  - delete related notes, folders, and note references together
- Fixed the issue where a deleted username could not be registered again.

#### Frontend
- Added admin login flow and role-based redirect.
- Added admin user management page:
  - view total user count
  - view username, role, and created time
  - delete user
  - reset user password
- Added folder right-click action for creating child folders.
- Replaced the old textarea editor with `CodeMirror 6`.
- Added better code editing experience in the editor:
  - line numbers
  - syntax highlighting
  - bracket completion
  - basic Go code block enhancement
- Added text paste cleanup logic for copied article/question content.
- Added fixed-height scroll containers for both editor and preview.
- Reworked editor/preview synchronized scrolling to use proportional scroll mapping.
- Fixed the bug where editing an existing note title could cause the note to leave its original folder.
- Continued adjusting `[[...]]` wiki-link suggestion behavior and panel position.

### Current Implemented Features

#### Core System
- User registration and login
- JWT authentication
- Admin login and admin user management
- Note CRUD
- Folder tree with nested folders
- Search in workspace
- Markdown preview with:
  - `markdown-it`
  - `highlight.js`
  - `KaTeX`
- Backlinks display
- Knowledge graph page with ECharts

#### Knowledge Features
- Parse wiki-links in `[[note title]]` format
- Store note reference relationships
- Display backlinks of the current note
- Display graph nodes and edges for note relationships
- Graph node click jump to workspace note

#### Editor Features
- `CodeMirror 6` editor integration
- Better code block editing experience than plain textarea
- Basic fold markers for markdown structure
- Paste cleanup for copied Chinese text/question content
- Fixed-height editor and preview areas with their own scrollbars

### Current State
- The main product flow is available: login, create folder, create note, edit note, preview note, backlinks, search, and graph view.
- Admin account can log in and manage users.
- The graph page is already connected with note navigation.
- The editor has been upgraded to `CodeMirror`, but editor interaction details still need polish.
- Sync scroll now has a usable structure, but the scrolling experience still needs tuning.
- The `[[...]]` suggestion panel is partially available, but the interaction is not stable enough yet.

### Known Problems To Continue Next Time
- `[[...]]` completion still has usability issues:
  - keyboard confirm behavior has been removed
  - click-to-complete still needs verification and polish
  - panel position near current line still needs adjustment
- Synchronized scrolling between editor and preview is still not accurate enough for long documents.
- Paste formatting for copied web/article text still needs further optimization.
- Long-document editing experience still needs more UI and interaction tuning.

## Overall Plan

### Phase 1: Core Functions
- [x] User registration and login
- [x] JWT authentication
- [x] Note CRUD
- [x] Folder tree management
- [x] Markdown preview
- [x] Code highlighting
- [x] Math formula rendering
- [x] Search

### Phase 2: Knowledge Network Features
- [x] Wiki-link parsing
- [x] Backlinks
- [x] Knowledge graph API
- [x] Knowledge graph page
- [x] Graph click jump to note
- [ ] Stable and polished `[[...]]` autocomplete interaction

### Phase 3: Editor Experience
- [x] Replace textarea with `CodeMirror`
- [x] Add fixed editor/preview scroll areas
- [ ] Improve synchronized scrolling accuracy
- [ ] Improve copied text formatting and paragraph recognition
- [ ] Continue polishing long-document editing experience

### Phase 4: Management and Completion
- [x] Admin login
- [x] Admin user list
- [x] Admin delete user
- [x] Admin reset password
- [ ] Add README deployment and usage documentation
- [ ] Clean up environment variables and sensitive configuration
- [ ] Prepare testing records and screenshots for midterm / thesis

## Next Recommended Tasks

1. Finish and verify `[[...]]` autocomplete:
   - keep click-to-complete stable
   - place the suggestion panel near the current line without blocking content
2. Continue improving synchronized scrolling for long notes.
3. Improve pasted text normalization so copied reading materials render with proper paragraph spacing.
4. Add README documentation for deployment, startup, default admin account, and main features.
5. Organize testing materials and screenshots for the midterm report and later thesis writing.

## Notes

### Default Admin Account
- Default username: `admin`
- Default password: `admin123`
- Can be overridden with:
  - `ADMIN_USERNAME`
  - `ADMIN_PASSWORD`

### Restart Commands
- If backend code changes, restart backend with:

```powershell
go run main.go
```

- Frontend dev server command:

```powershell
cd frontend
npm run dev
```

- Frontend production build check:

```powershell
cd frontend
npm run build
```
