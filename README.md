# Laravel Go - Todolist Demo

A small full-stack todolist app I built to try out [Laravel Go](https://laravel.com/go/docs) and see what building with it feels like day to day.

Instead of spinning up a separate REST API and frontend router, the Go backend serves [Svelte 5](https://svelte.dev) pages directly through [Inertia](https://inertiajs.com), backed by SQLite so anyone can clone and run it locally with zero database setup.

## Why this project exists

If you're curious about Laravel for Go and want a compact, real codebase to poke around in (beyond a "hello world" welcome page), this repo walks through the basics in one place:

- **Routing & resource handlers:** standard CRUD actions in `handlers/tasks/` plus single-purpose handler packages (`completedtasks`, `taskrestores`, `taskbatchrestores`) for clearing and undoing deletes.
- **Validation & database queries:** typed request validation (`r.Validate`), soft deletes with `deleted_at`, and reusable model scopes (`Active`, `Trashed`, `Completed`) in [`models/Task.go`](models/Task.go).
- **Inertia + Svelte 5 UI:** optimistic updates, inline title editing, a 5-second undo bar, dark/light theme switching (using `startViewTransition` where supported), and a Liquid Glass UI adapted from [`danilofiumi/liquid-glass-svelte`](https://github.com/danilofiumi/liquid-glass-svelte) with a press-and-hold draggable filter bar.
- **Feature tests:** HTTP, validation, seeder, and command tests in [`tests/feature/`](tests/feature) running against an in-memory SQLite database.

> **Note on browser rendering:** The Liquid Glass refraction effect uses SVG `feDisplacementMap` filters over `backdrop-filter`. Chromium browsers render full grid refraction behind the glass; Safari and Firefox fall back to frosted translucency with specular borders.

---
## Getting Started

You only need two things installed to run the project locally:

- **[Go 1.27+](https://go.dev/dl/)**
- **[Node.js](https://nodejs.org/) 22.18+** (or 24.11+ / 26+)

*(Optional: you can install the [Laravel CLI](https://laravel.com/go/docs) on macOS/Linux with `curl -fsSL https://laravel.com/install.sh | sh`, or just use `go run .` for every command below.)*

### 1. Install dependencies & configure `.env`

```sh
git clone https://github.com/skiupace/laravel-go-todolist-demo.git
cd todolist
npm install
```

Generate your `.env` file and application key (`key:generate` copies `.env.example` for you if `.env` doesn't exist yet):

```sh
go run . key:generate
# or: laravel key:generate
```

### 2. Switch `.env` to SQLite

The starter `.env.example` defaults to PostgreSQL, while this demo is wired in [`bootstrap/app.go`](bootstrap/app.go) to use SQLite (`go.laravel.com/db/sqlite`). Open `.env` and update `DATABASE_URL`:

```ini
DATABASE_URL=sqlite:storage/database.sqlite
```

Laravel creates `storage/database.sqlite` automatically on first connection (no external database server needed).

### 3. Migrate & optionally seed sample tasks

```sh
# Create tables (users, cache, jobs, tasks)
go run . migrate

# Optional: populate a few sample tasks right away
go run . db:seed tasks
```

*(You can also combine both in one command: `go run . migrate --seeder tasks`.)*

### 4. Start the dev servers

```sh
npm run dev
# or, if you installed the Laravel CLI:
laravel dev
```

This runs the Go server, queue worker, and Vite dev server together. Open **`http://127.0.0.1:8000`** in your browser.

<details>
<summary>Shortcuts & UI controls once the app is open</summary>

- **Create a task:** Type and submit, or press `/` anywhere to jump to the input (`Escape` unfocuses). Tasks default to `pending`, or `in_progress` when added inside the **In Progress** tab.
- **Edit or toggle state:** Double-click a title (or hover a row and click edit), press `Enter` to save or `Escape` to cancel.
- **Switch tabs:** Click any tab, press `1`–`4`, use `ArrowLeft` / `ArrowRight` when focused, or **press and hold** on the tab bar and drag your cursor/finger across tabs.
- **Undo:** Deleting a task or clicking **Clear completed** shows a 5-second undo pill backed by `POST /tasks/{task}/restore` and `POST /tasks/restore-batch`.

</details>

---
## How the Code Is Organized

If you're new to Laravel Go, requests flow cleanly from top to bottom:

1. [`bootstrap/app.go`](bootstrap/app.go) wires routes, session + Inertia middleware, SQLite, migrations, and seeders.
2. [`routes/web.go`](routes/web.go) maps URLs to handlers (`/` renders `tasks.Index`, `/tasks` handles creates/updates/deletes/restores, and unknown routes return `404` using `Error.svelte`).
3. [`handlers/tasks/`](handlers/tasks/tasks.go) queries [`models/Task.go`](models/Task.go) and returns `inertia.Render("Tasks/Index", ...)` or redirects back to `tasks.index`.
4. [`resources/js/pages/Tasks/Index.svelte`](resources/js/pages/Tasks/Index.svelte) receives `tasks` directly as props via `@inertiajs/svelte` and renders the UI components under `resources/js/components/`.

<details>
<summary>Full route list and folder breakdown</summary>

| Method | URI | Name | Handler |
| --- | --- | --- | --- |
| `GET` | `/` | `tasks.index` | `tasks.Index` |
| `POST` | `/tasks` | `tasks.store` | `tasks.Store` |
| `PATCH` | `/tasks/{task}` | `tasks.update` | `tasks.Update` |
| `DELETE` | `/tasks/{task}` | `tasks.destroy` | `tasks.Destroy` |
| `DELETE` | `/tasks/completed` | `tasks.completed.destroy` | `completedtasks.Destroy` |
| `POST` | `/tasks/{task}/restore` | `tasks.restore` | `taskrestores.Store` |
| `POST` | `/tasks/restore-batch` | `tasks.restore-batch` | `taskbatchrestores.Store` |
| `GET` | `/up` | — | Health check |
| `GET` | `/api/version` | — | JSON `{"laravel": "..."}` (`routes/api.go`) |

Key folders:
- `handlers/` — `tasks/`, `completedtasks/`, `taskrestores/`, `taskbatchrestores/`
- `database/` — `migrations/`, `factories/task.go`, `seeders/seeders.go`, `schema/`
- `resources/` — `views/app.html`, `css/app.css`, `js/pages/`, `js/components/`, `js/lib/theme.ts`
- `tests/` — `tests.go` (`RefreshDatabase` setup) and `feature/` tests

</details>

---
## Running Tests & Building

Tests run automatically against an in-memory SQLite database (no extra test database config needed):

```sh
# Backend tests and Go checks
go test -v ./...
go vet ./...

# Frontend typecheck and lint/formatting check
npm run types:check
npm run check
```

To compile a production build, set `APP_ENV=production` and `APP_DEBUG=false` in `.env`, then run:

```sh
npm run build
go build -o app .
./app
```

Run `./app` alongside `public/` (where Vite puts built assets in `public/build/`) and `storage/`. It serves on `127.0.0.1:8000` by default (`SERVER_HOST` and `SERVER_PORT` in `.env` override that), and `./app migrate --force` runs migrations in production.

---
## Learn More

- [Laravel for Go Documentation](https://laravel.com/go/docs)
- [Inertia.js Documentation](https://inertiajs.com)
- [`danilofiumi/liquid-glass-svelte`](https://github.com/danilofiumi/liquid-glass-svelte): inspiration and SVG filter approach for the glass UI

---
## License

MIT ([`LICENSE.md`](LICENSE.md))
