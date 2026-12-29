# Watchtower — Agent Instructions

Watchtower is an open-source incident monitoring platform for civil society organizations. It enables structured incident reporting with geolocation, real-time alerting, interactive dashboards, and AI-powered analysis across 10 languages.

## Repo structure

```
watchtower/
├── backend/      Go 1.26 REST API (Clean Architecture)
└── web/     Next.js 15 + TypeScript + tRPC (also serves the Sanity Studio at /studio)
```

## Documentation map

Before making changes, know where to look. Before finishing, know where to write.

```
watchtower/
├── README.md                        # Project overview, setup, CI/CD, branching
├── AGENTS.md                        # AI context — architecture, commands, conventions (this file)
├── CONTRIBUTING.md                  # Contributor guide including AI tooling setup
├── backend/
│   ├── README.md                    # Backend overview, architecture decisions, env vars
│   └── docs/
│       ├── API.md                   # Route groups, rate limits, error format
│       ├── BOOTSTRAP.md             # Startup sequence and DI wiring
│       ├── PACKAGES.md              # pkg/ service wrappers
│       └── SCRIPTS.md               # All make commands
└── web/
    ├── README.md                    # Frontend overview, project structure, stack
    └── docs/
        ├── README.md                # Docs index
        ├── CLEAN_ARCHITECTURE_MIGRATION.md  # Feature layer patterns and migration status
        ├── TRPC.md                  # tRPC setup, procedures, auth middleware
        ├── SCRIPTS.md               # All pnpm scripts
        ├── DYNAMIC_MAP.md           # Dynamic map component approaches and data shape
        ├── CMS.md                   # Sanity: setup, embedded Studio, translation approach, seed
        └── SEO.md                   # Metadata, JSON-LD, robots, sitemap, llms.txt, share image
```

**Where to put new documentation:**
- New project-wide concept or decision → root `README.md` or a new root-level doc
- Backend architecture decision or service → `backend/docs/`
- Frontend pattern, feature guide, or component reference → `web/docs/`
- Do **not** create READMEs inside `src/features/` or component folders — those belong in `web/docs/`

## Working across sessions

AI agents have no persistent memory — every session starts cold. Documentation is the only reliable way to share context between sessions and prevent regressions.

**Before making changes:**
- Read `AGENTS.md` (this file) and any relevant handler, usecase, or router files before editing them
- If a feature already exists, read its implementation before adding to it — don't assume, verify

**After making changes:**
- If you introduce a new architectural pattern, convention, or integration, update the relevant section of `AGENTS.md` so future sessions inherit it
- If you add a new domain entity or tRPC router, add it to the structure sections below
- If you change how auth, caching, or rate limiting works, update the description here
- If a "what not to do" rule is violated and causes a bug, add it to the conventions list

**Why this matters:**
An agent that skips reading docs and writes code based on assumptions will eventually break something that a previous session intentionally designed. Keeping `AGENTS.md` current is the equivalent of updating a team wiki — it protects everyone's work.

## Commands

### Root Makefile (run from the repo root)
```
make setup           # first-run: prereq checks, installs deps, copies env files, starts Postgres
make dev              # Postgres + Go backend (hot-reload) + frontend, all in one terminal
make test / build / lint            # both services
make test-backend / test-frontend   # (also build-*, lint-*)
make deploy-prod                    # rebase production onto main, force-push-with-lease (staging auto-syncs)
```
Thin wrapper around the per-service commands below — see `Makefile` and `scripts/` at the repo root.

### Backend (run from `backend/`)
```
make build        # compile
make run          # start server
make test         # unit tests
make itest        # integration tests (requires Docker for Postgres)
make watch        # live reload with air
make swagger      # regenerate Swagger docs after changing annotations
make migrate      # apply schema changes in backend/migrations (goose)
make migrate-status  # list applied and pending migrations
make seed         # one-time DB seed (skips tables that already have rows)
make refresh      # insert a fresh batch of weekly anonymous reports (safe to re-run)
make topup TARGET=90962 [APPLY=1]  # bring demo reports up to a total (dry run without APPLY)
```

**Schema changes are goose migrations** in `backend/migrations/` (`NNNNN_name.sql`, each with a `-- +goose Up` and a `-- +goose Down` section), embedded into `cmd/migrate` and run with `make migrate` against `DATABASE_URL`. goose records what it applied in `goose_db_version`. The schema before `00001` was made by Drizzle from the frontend, whose migrations were deleted, so it exists only in the databases; new tables and columns go through a migration. goose is pinned to v3.27.0; it was held there while CI built with Go 1.25, and later releases (which need Go 1.26) can now be adopted deliberately.

### Sanity (run from `web/`)
```
pnpm sanity:setup       # one-time: log in, create/pick the Sanity project, CORS, import the seed, add env vars
pnpm sanity:validate    # validate the content schema
pnpm sanity:seed:build  # regenerate sanity/seed/seed.ndjson from its sources
```
The Studio is part of the site: `pnpm dev`, then `/studio`. See `web/docs/CMS.md`. The root Makefile has `make sanity-setup`.

### Weekly data refresh (Railway cron)
The public maps run on demonstration data: anonymous reports written by `pkg/demoreports` (believable descriptions per incident type, towns in six countries), topped up to a target with `make topup` and added to weekly by the cron. **Staging and production share one Neon database**, and `backend/.env` points at it too. See `backend/docs/SCRIPTS.md`.
`cmd/refresh/main.go` fills the time since the newest report at the pace of the 28 days before it, so it can run on any schedule (daily keeps the "recent" count steady) and two crons on one database don't double up.
Locations are spread across the supported countries: Kenya, Uganda, Tanzania, Ethiopia, Rwanda, Pakistan.

To schedule on Railway:
1. Add a new **Cron Job** service pointing at the same repo.
2. Set the start command to `go run ./cmd/refresh/main.go` (run from `backend/`).
3. Set the schedule to `0 0 * * 0` (every Sunday at midnight UTC).
4. Add the `DATABASE_URL` environment variable (same value as the main API service).

### Frontend (run from `web/`)
```
pnpm dev          # start dev server on :3000
pnpm build        # production build
pnpm lint         # ESLint
pnpm test         # Jest
pnpm test:watch   # Jest watch mode
pnpm i18n:check   # fail if any marketing string is still English (see web/docs/SCRIPTS.md)
```

**Local env:** the frontend needs `NEXT_PUBLIC_API_URL` (the Go API, e.g. `http://localhost:8080/api/v1` — plain `http` for a local Go server) and `NEXT_PUBLIC_MAPBOX_ACCESS_TOKEN`. It has no database connection, so no `DATABASE_URL`, and no storage credentials: the R2 settings (`CLOUDFLARE_*`) go in `backend/.env`. The chat assistant's model still runs in Next and needs `GOOGLE_GENERATIVE_AI_API_KEY` there (optionally `GEMINI_MODEL_CHAIN` to change the fallback order); its knowledge-base search runs in Go and needs the same key on the backend. Location search (the report forms and alert sign-up) needs `GOOGLE_MAPS_API_KEY` (server-only, with Places API (New) enabled). For the case study and privacy policy pages it also needs `NEXT_PUBLIC_SANITY_PROJECT_ID` and `NEXT_PUBLIC_SANITY_DATASET` (`pnpm sanity:setup` adds them). Pull the dev envs with `vercel env pull .env.development.local --environment=development` (project `watchtower`, team `monarc-engineering`); `.env*` is gitignored.

**Dependencies and vulnerabilities:** `web/pnpm-workspace.yaml` holds the overrides. Besides the two that keep a single `@opentelemetry/instrumentation` and `import-in-the-middle` (both are `serverExternalPackages`, so there must be one copy; the instrumentation version follows what `@sentry/node` asks for), a commented block of **security floors** (`'pkg@<patched': ^patched`) raises transitive packages that a parent pins below a fix (Next's exact `postcss`, Sanity CLI tooling's `undici`/`adm-zip`/`js-yaml`/`smol-toml`, the AI SDK's `undici` 5). One floor crosses a major: `tar` is raised to 8 under `@sanity/cli`, which still asks for `^7.5.23` while every 7.x is vulnerable; the CLI only calls tar's `c` and `x`, which v8 keeps, and v8 needs Node 22+ (CI runs 22). Dependabot's own lockfile bumps don't fix a range like that: it moved tar to 7.5.24 (#131), still vulnerable, and the merge surfaced 18 more alerts. Each is a no-op once the parent catches up; remove one when `pnpm why <pkg>` shows only patched versions without it. pnpm enforces a `minimumReleaseAge`, but `pnpm add pkg@<exact version>` of a too-new release silently writes a `minimumReleaseAgeExclude` list into `pnpm-workspace.yaml` instead of refusing, so add with a range and don't commit that list. pnpm audit and Dependabot both missed `undici` 5.29.0 here; to check properly, also query OSV for every `name@version` in the lockfile (`api.osv.dev/v1/querybatch`). Backend: `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` from `backend/`. Known open, dev-tooling only: `glob` and `minimatch` under jest/eslint/Sentry's build plugin (fixed only in new majors those tools don't accept yet) and `deepmerge` under jest (no fix).

## Backend architecture — Clean Architecture (strict)

Layers, in dependency order (inner layers must not import outer):

```
domain/          entities, repository interfaces, domain errors — no framework deps
usecase/         business logic — depends only on domain interfaces
adapter/         handler, middleware, repository implementations, presenter
bootstrap/       wires everything together
server/          Gin router setup
```

**Rules:**
- Business logic lives in `usecase/` only. Handlers orchestrate, never decide.
- Handlers call usecase methods and use `presenter.Error()` / `presenter.Success()` for responses.
- Every new domain entity needs: `domain/entity/`, `domain/repository/` interface, `adapter/repository/postgres/` impl, optionally `adapter/repository/cache/` decorator.
- Repository interfaces are defined in `domain/repository/` and injected in `server/server.go` (`NewServer` builds the repositories, cache decorators, usecases and handlers). `bootstrap/bootstrap.go` only starts the infrastructure services (Postgres, Redis) — despite CLAUDE.md's checklist, new wiring goes in `server.go`.
- Cache repositories wrap postgres repositories — they never own business logic.
- **Map data** (`/api/v1/map/points`, `/map/summary`, `/map/reports/:id`, in `handler/map.go` + `usecase/incident/map.go`) is the only source for the public maps. Points are GeoJSON with a `bbox`, deliberately slim (id, place name, country, date); descriptions and casualty figures come from `/map/reports/:id` when a marker is clicked. The summary counts the same rows as the points, so counts always match the markers, but counts them in SQL (`CountForMap`, one query with grouping sets) rather than loading the rows: it covers every report (~90k), where the points are usually a 30-day window. Its "has a place on the map" clause must stay in step with `Location.MapCoordinates`. The home page's sidebar shows these same numbers, so it never drifts from the map. Reports stored at 0,0 are placed at their country's centre (`entity/geo.go`).
- **Map cache invalidation:** `FindForMap` results are cached per filter under `anon:map:v{N}:{hash}`. Creating an anonymous report `INCR`s `anon:map:version`, which strands every old entry at once instead of deleting keys by pattern. Relative periods ("24h") are passed down as tokens, not timestamps, so the cache key stays stable; the TTL (5 min) bounds how far they drift.
- **An anonymous report needs a description, a voice note or both** (`POST /api/v1/incidents/anonymous`): the public form lets people speak instead of typing, so `description` isn't `binding:"required"`; `SubmitAnonymousReport` in the incident usecase rejects a report with neither (400) and stores a voice-only report's description as `""`. The form mirrors it: `descriptionSchema` in the anonymous report schema drops the 10-character minimum once a voice note is recorded.
- **Files** (`POST /api/v1/files`, `GET /api/v1/files/download`; `handler/file.go`, `usecase/file`, `pkg/r2`) are the only access to Cloudflare R2. Uploads are public (anonymous reporters and organization applicants attach files) under the strict limit, capped at 50 MB, with HTML/SVG/script/executable types refused; each file gets a random `<uuid>.<ext>` key that the record using it stores. These handlers extend their own read/write deadlines past the server's 10s/30s timeouts, which a slow connection can't upload 10 MB inside. Keys that are full URLs (older dataset records) redirect if the host is in `ALLOWED_EXTERNAL_DOMAINS`.
- **Deployments are the platform's centre** (direction set October 2026). An approved organization's admin creates deployments: each is the organization's own map, with a theme (the incident types it tracks, `deployment_incident_types`), an area (`country` as report locations store it, and `region`), a `draft`/`live`/`closed` status with optional dates, and a platform-unique `slug` for its public URL, made from the name by the usecase. API: `GET`/`POST /admin/deployments` (the admin's organization, from the session), `GET /superadmin/deployments?organizationId=`, and `GET /superadmin/organizations` (organizations with `deploymentCount`). Frontend: the admin's and super admin's Deployments pages share `features/deployments/components/deployments-table.tsx`; the super admin's filter lives in the URL (`?organization=<id>`), which the Organizations table links to. Watchers, and the super admin's Reports and Incidents, belong to the older model and are being retired: the super admin no longer has those pages (their Go routes remain). The dashboards' homes are built on this model: the super admin's from `GET /superadmin/dashboard/stats` (organizations, pending applications, deployments by status, public reports this month against last; the weekly trend counts public reports only), plus the five most active deployments this month; the admin's from `GET /admin/deployments/stats` (their deployments by status, and the reports through their links: ever, this month against last, by type, per week) and their deployment list. Every deployment in a response carries `reportCount`. Neither home shows watcher-era numbers. **Each deployment has a public map and reporting link**: `/d/<slug>` (the full-screen live map given the deployment: only reports sent through its link, only its incident types; the site header hides there as on `/maps/*`) and `/d/<slug>/report` (the public form, its incident types limited to the theme, sending `deploymentId`). Both read the deployment on the server with `getPublicDeployment` (`GET /deployments/:slug`, live or closed; a draft 404s). Go accepts a report's `deploymentId` only while `Deployment.AcceptsReports` (live, inside its dates; the end date is inclusive) and only for a tracked incident type; responses carry `acceptingReports` so pages don't repeat the rule. Reports through a deployment stay public and show on the global maps too. The map and analytics filters take `deploymentId`; **any new `MapFilter` field must be added to `mapRowsKey`** (cache), or filtered maps would share cached points. Admins change status with `PATCH /admin/deployments/:id/status` from the table's menu, which also copies the reporting link; the old single "Reporting Link" page redirects to Deployments.
- **Datasets were removed** (October 2026): no longer kept, so the super admin page, the public `/datasets-page`, the tRPC router and the Go entity, repository, usecase, handler and routes are gone. Only the code: the `datasets` table and the files its rows point to in R2 are untouched (this repo has no migration for the table); drop them deliberately, against each environment, if they're not wanted.
- **Analytics** (`GET /api/v1/analytics/incidents`, `/analytics/overview`; `handler/analytics.go`, `usecase/analytics`) aggregates the same public anonymous reports the maps draw — counts of reports, injuries and fatalities, optionally grouped by country, type, day, week or month. `groupBy` values map to a fixed table of SQL expressions (`groupExpressions`), so no caller-supplied text reaches the query; that, plus the bucket limit, is what makes it safe to expose to the chat assistant. The filter clauses are shared with the maps through `mapFilterSQL`, so both always count the same rows — its columns are qualified `r.` because the aggregates join `incident_types`, which has `created_at` and `description` columns of its own. Results are cached under the existing `anon:map:version`, so a new report strands stale aggregates too.
- Rate limiting middleware is applied per-route group in `server/routes.go` (public: 60/min, strict: 10/min, authed: 200/min). It counts visitors by IP (`middleware/visitorip.go`): the `X-Real-IP` Railway sets, which it takes from Cloudflare only when Cloudflare made the connection. Never read `CF-Connecting-IP` or `X-Forwarded-For` instead; callers can forge the first, and the second held Cloudflare's own address. Calls from the Next server would all share Vercel's addresses, so `lib/api/client.ts` sends the visitor's in `X-Visitor-IP`, trusted only with the matching `VISITOR_IP_SECRET` (set in both Vercel and Railway; unset, those calls are limited by Vercel address). The request log keeps the connecting address, not the forwarded one, so anonymous reporters' addresses aren't logged from reports sent through Next.
- Global middleware order in `server/routes.go` is `gin.Recovery()`, then `middleware.VisitorIP` (it strips its two headers so they never reach Sentry), then `sentrygin` (with `Repanic: true`), then `middleware.Logger()`. Recovery must come first (outermost): placed inside `sentrygin`, it swallowed every handler panic before Sentry saw it. `Logger` reports handled 4xx/5xx responses to Sentry as messages, except 401 and 404, which it only logs (expired sessions and internet scanners probing for `/.env` and the like buried the real errors); panics reach Sentry only through `sentrygin`.

## Frontend architecture

```
src/
├── app/                  Next.js App Router — pages and API routes
│   ├── api/              Server-only API routes (AI chat)
│   └── (main)/           Authenticated app shell
├── _trpc/
│   └── routers/          tRPC routers — one file per domain
├── features/             Feature modules (incidents, maps, alerts, etc.)
├── lib/
│   └── api/              HTTP client wrappers for the Go backend
```

**tRPC procedure types** (use the correct one — they enforce auth):
- `publicProcedure` — unauthenticated
- `protectedProcedure` — any authenticated user
- `watcherProcedure` — watcher role or above
- `adminProcedure` — admin or organization user
- `superAdminProcedure` — super-admin only

**Rules:**
- All mutations go through a tRPC procedure. Never call the Go backend directly from a component.
- `lib/api/` functions are called from tRPC routers, not from components.
- **The Go backend is the source of truth.** tRPC routers are pass-throughs: they validate input and forward it; they don't filter, group, geocode or reshape backend data. If a page needs a new shape, add it to the Go response. Components don't aggregate lists either — the maps get GeoJSON, counts and country lists ready-made from `/map/*` (`lib/api/map.ts`, the `map` tRPC router) and hand the GeoJSON to Mapbox as-is.
- ESLint (`no-restricted-imports`) blocks `@/db`, `drizzle-orm`, `@neondatabase/*`, `@aws-sdk/*` and `@/lib/aws/*` in `src/`. `@/lib/auth` and `better-auth` are blocked too. Nothing in `src/` is exempt.
- **No work at import time in anything tRPC reaches.** All routers share one route handler, so a module that throws when imported (Better Auth opening Neon without `DATABASE_URL`, an SDK client validating credentials in its constructor) takes down *every* procedure, public ones included, and `next build` with it. Create clients lazily on first use. Admin user invites go through Go's `POST /admin/watchers` for this reason.
- The frontend has no AWS/SNS code and needs no AWS credentials. The unused SNS publishing (tRPC `notifications` router, `/api/sns/publish`, `lib/aws/sns.ts`) was removed; if alert notifications are built, publish from the Go backend.
- The Epilogue font is declared in `src/app/globals.css`, not imported from `@fontsource-variable/epilogue`, so its vertical metrics can be overridden (`ascent-override`/`descent-override`) to centre capitals in every line box. Without that, text sits ~0.1em high in small pills and buttons. The woff2 files are copied into `public/fonts/epilogue/` because the bundler drops `@font-face` rules whose `url()` points into `node_modules`. Re-copy them when upgrading the package.
- **The chat assistant answers data questions through tools, not SQL.** `app/api/chat/route.ts` gives the model four tools over the Go API — `getDataOverview`, `queryIncidentStats` (`lib/api/analytics.ts`), `findIncidents` and `getIncidentDetail` (`lib/api/map.ts`) — alongside the knowledge-base `getInformation`. A text-to-SQL agent was considered and rejected: the same database holds accounts, sessions and organization-internal reports, and the public shapes deliberately omit evidence keys. The tool schemas mirror the Go handler's accepted values, so the model can't ask for a grouping or window the backend would reject. **Each tool call is a separate model request**, so one data question can cost three to nine requests against the Gemini quota (the free tier allows 20 requests per day per model).
- **The chat runs through a model chain, not one model** (`lib/ai/model-fallback.ts`). Because the free tier's daily allowance is per model, a 429 sets that model aside for a cooldown (6 hours for a per-day quota, a minute for a burst limit) and the next model in the chain answers — mid-conversation if need be. The order defaults to `gemini-3.8-flash,gemini-3.7-flash,gemini-3.6-flash,gemini-3.5-flash` and is overridable with `GEMINI_MODEL_CHAIN`. Cooldowns live in the server process, so they are a way to stop wasting requests, not a record of quota; each instance learns on its own and forgets on restart. Non-quota errors are passed straight through rather than burning the chain.
- **File bytes are the one exception to "never call Go from a component".** `utils/file-upload.ts` posts the file straight from the browser to Go's `/files`, and `utils/file-download.ts` links to `/files/download`, both using `API_BASE` from `lib/api/base.ts`. tRPC only carries JSON, and a Next route in between would hit Vercel's 4.5 MB function body limit. Only the returned key goes through tRPC, on the mutation that saves the record. The frontend holds no R2 credentials.
- **The three dashboards (admin, watcher, super admin) share one shell.** `components/dashboard/dashboard-shell.tsx` is the layout: a grey frame (`bg-background`), a see-through sidebar, and the content as a white (`bg-card`) card with rounded corners. The card is a viewport: the shell is locked to the screen height, so the card's bottom corners are always visible, and pages scroll inside the card (its content `div`), not the window. So in a dashboard page, `window` scroll events and `window.scrollTo` do nothing; listen to and scroll the content `div` instead. Inside the card, `<Container>` (marked `data-slot="container"`) loses its max width and its 64px viewport-based padding, so pages fill the card at their normal size. The content is deliberately not zoomed to the card's width (as `--viewport-scale` does on the public site): that was tried and made everything look too large. The stat cards at the top of each dashboard home are 3:2 tiles (`StatsCard`) in a `StatsGrid`, whose columns follow the grid's own width (container queries), not the viewport's, so the cards keep their shape as the sidebar opens and closes. The breakpoints are tied to the card's minimum content height, so change them together. Dashboard cards are filled with `--muted`, not outlined: unlayered rules at the end of `globals.css`, scoped to `[data-slot="dashboard-content"]` (the shell's scroll area), set every card's background and hide its border, and turn muted-grey surfaces inside a card (skeletons, `bg-muted`, `bg-accent`) white so they don't vanish. A dashed card (an "add" placeholder) keeps its outline. Don't fight these with per-card `bg-`/`border-` classes: an unlayered rule beats any utility. The super admin's incident types page is its own component (`features/super-admin/components/incident-types/`), not the admin's: it lists every type on the platform and creates through `POST /superadmin/incident-types` (the admin handler, re-registered because `/admin` requires an organization). The shared `CreateIncidentTypeDialog` picks the route with its `scope` prop.
- **`--muted` is a surface, `--muted-foreground` the text grey.** `--muted` (`oklch(0.97 0 0)`, the sidebar accent's grey) sits behind skeletons, avatar fallbacks and muted panels; nothing uses it for text. The rebrand once set it to `#6b6b6b` and every skeleton went dark. `components/dashboard/dashboard-sidebar.tsx` is the sidebar, which collapses to an icon rail (⌘/Ctrl+B or the header toggle). Each dashboard keeps only its nav list, in `features/<role>/components/*-dashboard/app-sidebar.tsx`, so restyle the shell or sidebar rather than a dashboard's own files. The dashboard layouts are server components so they can read the `sidebar_state` cookie, which keeps a collapsed sidebar collapsed on reload; `RouteGuard` inside them is still a client component. Watch the colour tokens: here `--background` is the grey (not white), so the shell uses `bg-card` for white where shadcn examples use `bg-background`.
- **React Compiler**: the lint run must stay free of `react-hooks/*` warnings. Read values from React Hook Form with `useWatch`, never `form.watch()` during render — `watch()` makes the compiler skip the whole component, which also hides every other compiler warning in it. TanStack Table's `useReactTable` has no compatible pattern, so the five data tables carry a line-level suppression explaining why; that is safe only while nothing passes a `table` or `row` into a memoized child, and there is no `React.memo` in `src/` today. Vendored `animate-ui` files carry file-level suppressions so a library upgrade stays a clean overwrite.
- **Editorial content comes from Sanity, not Go**, the one deliberate exception to "the Go backend is the source of truth". The Home page (including its partner logos) and About page, case studies and their categories, the privacy policy, terms of use, security policy and code of conduct, and the footer are edited in the Studio embedded at `/studio` (schema in `src/sanity/`, config in `sanity.config.ts`) and read by **server components** through `lib/sanity/` (`content.ts` → `live.ts`), never through tRPC or the browser: it is public, read-only, published content with no per-user logic, and the Go backend would only proxy it. Incident data, accounts and anything organisation-internal stay in Go. UI copy stays in `messages/*.json`; Sanity holds content that editors write, not interface strings (navigation, the sign-in pages' small footer, forms, the map widget, labels around a value such as "Step {number}", and language names stay in messages; see `docs/CMS.md`). Pages read Sanity in a server `page.tsx` and pass plain content to client components; page queries return empty strings rather than null. The exception is the footer, which client page components render: the `(main)` layout fetches it (`getFooter`, null on any failure so pages that don't otherwise need Sanity never break) and provides it through `FooterContentProvider` (`components/layout/footer/footer-content.tsx`).
- **Sanity content is translated field by field** (`sanity-plugin-internationalized-array`): the site has no locale in its URLs (the locale is a cookie), so one document holds every language and shares its slug, category, date and images. Queries take `$locale` and fall back to English per field through `localized()` in `lib/sanity/queries.ts`; always use it for translatable fields. When a body falls back, the page marks it `lang="en"`. The Studio's languages (`src/sanity/languages.ts`) are built from `src/i18n/locales.ts`, so adding a locale adds it to the Studio. Why field-level and not one document per language: `docs/CMS.md`.
- **Sanity queries are tested against the seed** with groq-js (`lib/sanity/queries.test.ts`), Sanity's own query engine, so no project is needed in CI. groq-js is ESM-only, which is why `jest.config.js` transforms it.
- **Sanity content updates live** (Sanity Live, `lib/sanity/live.ts`, `defineLive` from `next-sanity/live`): fetches are cached under Sanity's sync tags, and `<SanityLive />` in the browser revalidates exactly those tags and soft-refreshes the page when a document is published. **`<SanityLive />` is rendered once, by the `(main)` layout**, since the footer puts Sanity content on every public page; pages don't render their own. A Sanity-backed page outside `(main)` would need it. Fallbacks for publishes no open page sees: every fetch also carries the `sanity` tag, which a Sanity webhook (`POST /api/revalidate`, signed with `SANITY_REVALIDATE_SECRET`) drops, and fetches expire after 60 s. `next-sanity` is pinned to 11.6.13, the last release supporting Next 15; its `sanity ^5` peer warning is expected (only `/live` is used). Without `NEXT_PUBLIC_SANITY_PROJECT_ID` nothing is defined and the pages render empty, so builds and tests don't need Sanity. Images go through `components/common/sanity-image.tsx` (Sanity's CDN resizes them; it's a client component because next/image's `loader` is a function).
- **The Studio is embedded at `/studio` as the app's only Pages Router page** (`src/pages/studio/[[...tool]].tsx`, rendering Sanity's `<Studio>`, not next-sanity's `NextStudio`, which needs Next 16). Sanity v6 imports React 19.2's `Activity`; the React that Next 15 bundles for the App Router (a 19.2 canary) lacks it, so a Studio under `app/` passes `next dev` but fails `next build`. The Pages Router uses the installed `react` (19.2.8). Because `pages/` exists, Next types `useParams`/`useSearchParams`/`usePathname` as nullable app-wide: handle `null` in new App Router code (it never is null there). The Studio loads in the browser only (`next/dynamic`, `ssr: false`) and on that route only. Every origin serving the site must be a Sanity CORS origin with credentials, for the Studio and for Sanity Live. On Next 16, move the Studio to `app/studio/`, drop the null handling and upgrade `next-sanity`. Files the Sanity CLI also loads (`sanity.config.ts`, `src/sanity/`) import each other relatively: the CLI doesn't know the `@/` alias.
- **Search, link previews and AI discoverability go through `lib/seo/`** (see `web/docs/SEO.md`). Every public page exports `generateMetadata` built with `pageMetadata()` / `codePageMetadata()` (canonical URL on `https://www.thewatchtower.tech`, Open Graph, X card) and renders one JSON-LD `@graph` with `<JsonLd>` (`pageJsonLd()` / `codePageJsonLd()`). Search titles, descriptions and share images are editable per language in Sanity ("Search and sharing": the `seoSettings` singleton, plus a `seo` field on Home, About, case studies and policy pages), falling back to the English in `lib/seo/defaults.ts`. Because `"use client"` pages can't export metadata, public `page.tsx` files stay server components and the interactive body lives in `features/`. Next merges metadata shallowly, so `pageMetadata()` repeats the site name, locale and image in every page's `openGraph`. Only production is indexed (`isIndexable()`, from `VERCEL_ENV`): staging and previews get a disallow-all `robots.txt` and `noindex`. `robots.ts`, `sitemap.ts`, `manifest.ts`, `og-image.png/` and the `llms.txt` / `llms-full.txt` routes (generated from Sanity) live in `app/`. The publisher in structured data is Amplified Access, under the `@id` amplifiedaccess.org uses, so both sites describe one organisation.
- **Location search is Google Places** (Places API (New)) on every form that asks where something is: the public report form, the organisation report forms (quick report and the watcher's new incident) and the alert sign-up. `lib/google/places.ts` calls Google from the server through the `places` tRPC router (`autocomplete`, then `details` for the place picked), `hooks/use-place-search.ts` debounces the search, and `components/common/place-search-combobox.tsx` is the picker the forms use; the forms store its value with `locationSchema`, `emptyLocation` and `pickedLocation` from the anonymous report schema. The key (`GOOGLE_MAPS_API_KEY`) is server-only on purpose: there is no Google map on the page, so the browser never needs it, and a `NEXT_PUBLIC_` key would ship in every visitor's JavaScript. Autocomplete and details share a session token, so Google bills each search as one session. Details are requested in English, so reports store an English address and country name (the maps group by it) whatever language the reporter searched in. Google requires a "Google Maps" attribution when its results are shown without a map; the suggestion list carries one. LocationIQ, used before, is gone.
- **Submitting a form is the agreement**: the report form and alert sign-up have no consent checkbox; a line by the button says submitting (or subscribing) means agreeing to the privacy policy (`IncidentReporting.submitAgreement`, `Alerts.subscribeAgreement`). Don't add tick-to-agree boxes to new forms.
- **Create Mapbox maps with `createMap` (`lib/mapbox.ts`), never `new mapboxgl.Map`.** Mapbox throws `Failed to initialize WebGL.` from its constructor when the browser can't give it a WebGL2 context (hardware acceleration off, a blocklisted GPU or driver, a headless browser). Thrown from an effect, that took down the whole home page (Sentry WATCHTOWER-FRONTEND-3). A browser can also hand over a context without WebGL2's methods, which fails as `texStorage2D is not a function` (WATCHTOWER-FRONTEND-7). `createMap` returns null for those two failures and rethrows anything else; the component then renders `<MapUnavailable />` (`components/common/map-unavailable.tsx`) in the map's frame. The thematic map goes through `react-map-gl`, which catches the throw and passes it to `onError` instead (left alone, the frame stays empty): its `onError` checks `isWebGLFailure` and shows the same notice.
- **Public pages have their own error boundary**, `app/(main)/error.tsx`. It keeps the header, styles and translations, reports to Sentry and PostHog, and offers a retry. `global-error.tsx` replaces the whole document, so it should only see crashes in the root layouts.
- Server-only code (API keys, DB access) must import `server-only`.
- State: Zustand for client state, React Query (via tRPC) for server state.

## Authentication

- The Go backend owns accounts and sessions: login, logout, `/me`, forgot/reset password and admin invites (`POST /admin/watchers`). The frontend has no auth library; tRPC's `authMiddleware` forwards the session cookie to Go's `/me`.
- The session cookie is still named `better-auth.session_token` (Go sets and reads it). Go accepts `Authorization: Bearer <token>` or the cookie, and strips the `.<signature>` suffix Better Auth used to append, so sessions it issued keep working.
- **Password hashes:** Go writes argon2id. Accounts created under Better Auth have scrypt hashes (`<saltHex>:<keyHex>`, N=16384, r=16, p=1, 64-byte key, NFKC-normalised password, the hex salt string used as the salt bytes — `usecase/auth/legacy_password.go`). Go verifies both and re-hashes a Better Auth hash as argon2id on the next successful login. Keep the scrypt path until no `account.password` rows lack the `$argon2id$` prefix.
- Roles: `super-admin`, `admin`, `watcher`, `independent-reporter`.

## External services

| Service | Purpose |
|---------|---------|
| Neon (Postgres + pgvector) | Primary database, accessed only by the Go backend |
| Railway (Redis) | Caching + rate limiting |
| Cloudflare R2 | Evidence file storage (S3-compatible) |
| Mailjet (from the Go backend) | Email notifications |
| Google Generative AI | Chat model (Gemini 3.8 Flash, in Next) and knowledge-base embeddings (`gemini-embedding-2` at 768 dimensions, in Go: `pkg/gemini`, `POST /assistant/knowledge/search`) |
| Sentry | Error monitoring (org `watchtower-us`, US region: projects `watchtower-server` for Go and `watchtower-frontend` for Next). Traces: 100% in development, 10% in production. |
| PostHog | Product analytics, exceptions and logs in Next (`posthog-js` in `instrumentation-client.ts`, `posthog-node` in `lib/posthog-server.ts`, OTLP logs in `lib/posthog-logs.ts`), plus AI observability: the chat route wraps its model with `@posthog/ai`'s `withTracing`, and Go sends an OpenTelemetry `gen_ai.embeddings` span for each knowledge-base embedding (`pkg/gemini`). The chat's session id (`chat-<first UIMessage id>`) travels to Go in the `X-PostHog-AI-Session-Id` header, so both halves of a turn share one session. Env: `NEXT_PUBLIC_POSTHOG_KEY` and `NEXT_PUBLIC_POSTHOG_HOST` in Next, `POSTHOG_API_KEY` and `POSTHOG_HOST` in Go. Without them each side warns in development and sends nothing. Staging and production share one PostHog project. |
| Mapbox | Geospatial visualization |
| Google Maps Platform | Location search on the report and alert forms (Places API (New), server-side via the `places` tRPC router) |
| Sanity | Editorial content (case studies, legal pages), edited in the Studio at `/studio` and read by Next server components |

## CI

Two path-scoped pipelines, each only runs when its area changed:
- **`backend-pipeline.yml`** — PRs to `main`/`staging`/`production` touching `backend/**`: `go vet` + `make build` + `make test` (Redis sidecar) + `make itest`. Pushes to `staging`/`production` re-run the same job, then deploy to Railway on success.
- **`frontend-pipeline.yml`** — PRs touching `web/**`: `pnpm lint` + `pnpm test` + `pnpm build`. No deploy job yet — Vercel deploys from its own git integration on push to `staging`/`production` — but named/structured to match `backend-pipeline.yml` in case one's added later.

`staging` auto-syncs from `main` on every push (`sync-staging.yml`); `production` is promoted deliberately via `make deploy-prod`.

Always ensure `make test` and `pnpm test` pass before marking work done.

## Conventions

- Commits and PR titles use Conventional Commits **with scope**: `feat(scope): description`, `fix(auth): ...`, `docs(api): ...`
- Common scopes: `auth`, `incidents`, `alerts`, `reports`, `insights`, `admin`, `superadmin`, `map`, `i18n`, `api`, `db`, `ci`
- No attribution trailer in commits — do not add `Co-authored-by` or any AI attribution lines
- New API routes require Swagger annotations — run `make swagger` after adding them.
- New i18n strings must be added to all language files in `web/messages/`. Run `pnpm i18n:check` (from `web/`) to catch English strings left in marketing sections.
- Never commit `.env` files or credentials.
- No business logic in adapter layer. No direct DB access from usecases (use repository interfaces).
