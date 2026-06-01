Project: Family Tree Builder — Project Requirements & Onboarding

Purpose

This file captures the project goals, functional and non-functional requirements, architecture decisions, data model notes, useful artifact locations, and next steps. Reference this file in future chats to let the assistant and collaborators understand the current scope and how to proceed.

Implementation in this repository
- **Backend:** `backend_app/` — Go, chi, SQLite (`REST /api/...`).
- **Frontend:** `frontend_app/` — TypeScript, React, Vite, React Flow (proxies API in dev).

High-level project summary

Build an application that allows users to collect, store, and visually explore family tree (genealogy) data, with local SQLite storage. Core features: person records, relationships (parent/child, spouse, etc.), and tree visualization. Additional goals below (events, GEDCOM, rich media) may be phased beyond the current MVP.

Checklist (what this file will help track)
- [ ] Functional requirements captured
- [ ] Non-functional requirements captured
- [ ] Data model sketch included
- [ ] Architecture and tech-stack decisions listed
- [ ] Test and deployment notes included
- [ ] Next prioritized tasks (MVP) listed

Functional requirements (MVP)
- Create/read/update/delete Person records (names, DOB, DOD, notes, photo path).
- Define Relationships between Person records (Parent-Child, Spouse, Sibling).
- Add Events and Sources attached to Persons (text, files, citations).
- Visualize family tree in an interactive canvas (pan/zoom/select person, show immediate family and ancestors/descendants).
- Import/Export GEDCOM files; Export JSON for backups.
- Attach and view images/documents; store paths in DB and copy media to an app media folder.
- Basic search/filter for people by name/date/place.

Non-functional requirements
- Local-first; API + SPA can run on one machine (dev) or be deployed separately later.
- Local storage with SQLite; single-file DB preferred for portability.
- Responsive UI for medium-sized trees (hundreds of nodes); design for scalability later.
- Clear separation: domain/service logic in backend; UI in frontend.
- Automated tests for core rules (e.g. genealogy validation, cycle detection) — backend tests recommended.

Data model sketch
- Person: Id (GUID), GivenName, FamilyName, BirthDate, DeathDate, Notes, PhotoPath
- Relationship: Id, SourcePersonId, TargetPersonId, RelationshipType (ParentChild, Spouse, Sibling, Custom)
- Event: Id, PersonId, EventType, Date, Place, Notes
- Source/Attachment: Id, PersonId, FilePath, Description

Architecture & Tech choices (current codebase)
- **Backend:** Go 1.26+, chi router, PostgreSQL via `github.com/jackc/pgx/v5`, REST JSON under `/api`.
- **Frontend:** TypeScript, React 19, Vite, `@xyflow/react` for the graph; dev server proxies `/api` to the backend.

Run locally
- Start PostgreSQL (e.g. from repo root: `docker compose up -d`). Default URL matches `DATABASE_URL` fallback in `cmd/server/main.go` (`postgres://postgres:postgres@127.0.0.1:5432/familytree?sslmode=disable`).
- Terminal 1: `cd backend_app && go run ./cmd/server`
- Terminal 2: `cd frontend_app && npm install && npm run dev`

MVP prioritized tasks (next actions — align with goals above)
1. Harden validation and error responses on the API; add backend tests for genealogy rules.
2. Improve tree UX (zoom, labels, optional orthogonal edges) and loading/error states in the UI.
3. Optional: GEDCOM import/export; events/sources; media folder — as separate milestones.

Quality gates (how we'll validate)
- `go build ./...` in `backend_app`; `npm run build` in `frontend_app`.
- Backend tests for core service logic where implemented.
- Manual smoke test: create people and relationships, verify graph and panels.

Open questions / assumptions
- GEDCOM version/support: minimal GEDCOM v5.5.1 fields if/when implemented.
- Media storage: store file paths and optionally copy files into an app media folder for portability.

How to use this file in future chats
- Reference `PROJECT_REQUIREMENTS.md` in your prompt or paste relevant sections.
