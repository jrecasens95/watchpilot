# Contributing

Thanks for taking a look at WatchPilot.

## Local Setup

Install frontend dependencies:

```bash
cd apps/web
npm install
```

Run the frontend:

```bash
npm run dev
```

Run the API from the repository root:

```bash
DATABASE_URL="file:watchpilot.db?cache=shared&_fk=1" \
PLEX_URL="http://localhost:32400" \
PLEX_TOKEN="your-plex-token" \
go run -C apps/api ./cmd/server
```

Or run the full Docker stack:

```bash
cp .env.example .env
docker compose up --build
```

## Checks

Before opening a pull request, run:

```bash
npm run build:web
npm run test:api
docker build -t watchpilot:local .
```

## Guidelines

- Keep changes focused and easy to review.
- Do not commit real `.env` files, Plex tokens, Tautulli keys, or private server URLs.
- Prefer local-first behavior and avoid adding hosted service dependencies unless they are optional.
- Update the README when configuration, setup, or user-facing behavior changes.
