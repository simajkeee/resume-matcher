# Resume Matcher

An AI-powered tool that scores a resume against a job description and rewrites it to pass ATS filters – built end-to-end in Go and Nuxt 3.

A full-stack web app that scores resumes against job descriptions using Google Gemini, then suggests targeted rewrites to help job seekers get past Applicant Tracking Systems (ATS).

## Features

- **AI match score (0–100)** — Gemini analyzes a resume against a job description and returns a compatibility score, missing keywords, and a list of bullet-point suggestions.
- **Resume optimization** — generates a rewritten version of the resume tailored to the target role; the optimized version is persisted so users can come back to it.
- **Authentication** — email/password with verification, Google OAuth2, JWT access (15 min) + refresh (24 h) tokens with transparent refresh on the client.
- **Crypto payments** — NOWPayments integration with webhook-verified credit top-ups.
- **Dual credit system** — 5 free credits/day reset every 24 h; purchased tokens used once dailies are spent. Optimization costs 5 tokens.
- **Hardened endpoints** — Cloudflare Turnstile CAPTCHA, per-IP rate limits (5 req/s general, 1 req/30 s for email ops, 5 req/10 min for login).
- **Observability** — OpenTelemetry traces + metrics shipped to Grafana Cloud.

## Tech stack

**Backend** — Go 1.24, Gorilla Mux, GORM, PostgreSQL 15, JWT, `google.golang.org/genai` (Gemini), Resend / Mailtrap, OpenTelemetry.

**Frontend** — Nuxt 3, Vue 3, TypeScript, Tailwind CSS, PrimeVue, Pinia (with `pinia-plugin-persistedstate`), Zod, `vue-sonner`.

**Infra** — Docker Compose, Air (Go hot-reload in dev), Delve (debugger), Cloudflare Turnstile.

## Architecture

```
┌──────────────┐   HTTPS    ┌──────────────┐   SQL    ┌────────────┐
│  Nuxt 3 SPA  │ ─────────► │  Go API      │ ───────► │ PostgreSQL │
│  (Pinia,     │            │ (Gorilla Mux)│          │            │
│   PrimeVue)  │            │              │          └────────────┘
└──────────────┘            │  ├ Auth (JWT + OAuth)
                            │  ├ Rate limit / Turnstile
                            │  ├ Gemini client
                            │  ├ NOWPayments webhook
                            │  └ Mailer (Resend / Mailtrap)
                            └──────────────┘
```

**Backend pattern:** `Handlers → Services → Repositories → DB`.
See `CLAUDE.md` for a deeper walk-through of layout and flows.

## Project structure

```
backend/
  cmd/server/main.go         # entrypoint & routing
  internal/
    auth/                    # JWT, OAuth2 (goth)
    handlers/                # HTTP handlers (auth, resume, payment, user)
    middleware/              # CORS, auth, rate limit, logging
    models/                  # GORM models + repositories
    llm/                     # Gemini integration
    payment/                 # NOWPayments client + webhook verification
    services/
      mail/                  # Resend / Mailtrap
      verification/          # email-verification tokens
  migrations/                # raw SQL migrations

frontend/
  pages/                     # index, verify, reset-password, payment/
  components/                # AnalysisForm, AnalysisResults, LoginModal, ...
  stores/                    # Pinia stores (user, analysis)
  composables/               # useApi (auto token refresh)
```

## Getting started

### Prerequisites

- Docker + Docker Compose
- (Local dev only) Go 1.24+ and Node 20+

### 1. Configure environment

Copy the template and fill in your own credentials:

```bash
cp .env.example .env   # if .env.example is present; otherwise create .env from the list below
```

Required variables:

| Variable | Purpose |
|----------|---------|
| `GEMINI_API_KEY` | Google Gemini API key |
| `JWT_SECRET` | random base64 string used to sign JWTs |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` / `GOOGLE_CALLBACK_URL` | Google OAuth2 |
| `TURNSTILE_SECRET_KEY` | Cloudflare Turnstile server-side secret |
| `RESEND_API_KEY` *or* `MAILTRAP_API_KEY` | transactional email |
| `MAIL_FROM` | sender address |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | database creds |
| `FRONTEND_URL` | CORS allow-list origin (e.g. `http://localhost:3000`) |
| `HOST` | backend public URL (e.g. `http://localhost:8080`) |
| `NOWPAYMENTS_API_KEY` / `NOWPAYMENTS_IPN_SECRET` / `NOWPAYMENTS_API_PUBLIC_KEY` | payments |
| `NOWPAYMENTS_SANDBOX` | `true` for testnet |
| `ACCESS_TOKEN_EXPIRY` / `REFRESH_TOKEN_EXPIRY` | JWT TTLs (default `15m` / `24h`) |

### 2. Run with Docker (recommended)

```bash
make up        # production-like: backend + Postgres + frontend
make logs      # tail backend logs
make down      # stop everything
```

Dev mode adds backend hot-reload via Air:

```bash
make dev               # uses .env
make dev-sandbox       # layers .env.local on top of .env (sandbox creds)
make debug             # attaches Delve on port 4000
```

After `make up` (or `make dev`):

- Frontend → http://localhost:3000
- Backend → http://localhost:8080
- Postgres → localhost:5432

### 3. Run locally (without Docker)

```bash
# Backend
cd backend
go run ./cmd/server/main.go

# Frontend (new shell)
cd frontend
npm install
npm run dev
```

You still need a running PostgreSQL — easiest path is `docker compose up postgres` and pointing `DB_HOST=localhost` in `.env`.

### Database migrations

GORM auto-migrates schemas on startup. Data-changing migrations live in `backend/migrations/` and are applied manually:

```bash
docker exec -i resume-matcher-postgres psql -U resume_user -d resume_db \
  < backend/migrations/<file>.sql
```

## Tests

```bash
cd backend && go test ./...
```

Coverage focuses on handlers (auth, login, register, payment) and the verification flow.

## Make targets

| Command | Description |
|---------|-------------|
| `make up` | Start everything (uses `.env`) |
| `make dev` | Start with backend hot-reload |
| `make dev-sandbox` | Dev mode with `.env.local` overrides |
| `make sandbox` | Production-like build with sandbox creds |
| `make debug` | Start with Delve attached on port 4000 |
| `make down` | Stop all containers |
| `make logs` | Follow backend logs |
| `make rebuild-backend` / `make rebuild-frontend` | Rebuild a single service |

## License

Not currently licensed for redistribution. Contact the author for use beyond evaluation.