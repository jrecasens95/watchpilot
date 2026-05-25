# watchpilot

Generated with `project-starter`.

## Stack

- Frontend: react-vite
- Backend: go-fiber
- Frontend modules: tailwind, react-query, router, radix-ui
- Backend modules: gorm
- Shared modules: docker, docker-compose, git, readme, env.example

## Development

Frontend app:

```bash
cd apps/web
npm install
npm run dev
```

Backend app:

```bash
cd apps/api
go mod tidy
DATABASE_URL="postgres://watchpilot:watchpilot@localhost:5432/watchpilot?sslmode=disable" \
PLEX_URL="http://localhost:32400" \
PLEX_TOKEN="your-plex-token" \
go run ./cmd/server
```

Full local stack:

```bash
PLEX_URL="http://host.docker.internal:32400" PLEX_TOKEN="your-plex-token" docker compose up --build
```

## Environment

Each app owns its own env example:

```bash
cp apps/web/.env.example apps/web/.env
cp apps/api/.env.example apps/api/.env
```

## API

- `GET /health`
- `GET /plex/libraries`
- `POST /sync/movies/:sectionId`
- `POST /sync/shows/:sectionId`
- `GET /movies`
- `GET /shows`
- `GET /recommendations/today`
- `POST /recommendations/ask`

Example recommendation request:

```json
{
  "mood": "chill",
  "maxDuration": 120,
  "contentType": "movie",
  "genres": ["Comedy", "Adventure"],
  "onlyUnwatched": true
}
```
