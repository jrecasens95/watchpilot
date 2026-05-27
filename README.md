# WatchPilot

WatchPilot is a self-hosted dashboard for Plex libraries. It syncs movies and shows from your Plex server, shows what is still unwatched, suggests what to watch next, and can use local AI through Ollama for conversational recommendations.

It is designed as a local-first tool: your Plex token, library data, feedback, and AI prompts stay on infrastructure you control.

## Features

- Plex movie and show library sync
- Dashboard with pending movies, active shows, unwatched episodes, and library stats
- Recommendation engine for movies and shows
- Optional Ollama integration for local AI recommendations
- Optional Tautulli integration for watch analytics
- Feedback tracking so recommendations can adapt over time
- Single Docker image for the API and web UI

## Status

WatchPilot is beta software. It is useful for local self-hosting, but it does not include authentication or multi-user access control yet. Do not expose it directly to the public internet. Put it behind a trusted VPN, private network, or authenticated reverse proxy.

## Quick Start

Requirements:

- Docker and Docker Compose
- A Plex server reachable from the machine running WatchPilot
- A Plex token
- Optional: Ollama if you want local AI recommendations
- Optional: Tautulli if you want richer analytics

Create your local environment file:

```bash
cp .env.example .env
```

Edit `.env` and set at least:

```bash
PLEX_URL=http://host.docker.internal:32400
PLEX_TOKEN=your-plex-token
```

By default, WatchPilot stores data in a SQLite file inside the Docker volume `watchpilot_data`.

Start the stack:

```bash
docker compose up --build
```

Open:

```text
http://localhost:3000
```

Then go to **Ajustes**, refresh Plex libraries, and sync a movie or show library.

## Docker Image

The root `Dockerfile` builds one image containing:

- the React/Vite frontend as static files
- the Go/Fiber API server
- a built-in static file server for the web UI

Build locally:

```bash
docker build -t watchpilot:local .
```

Run with Docker Compose:

```bash
docker compose up -d
```

### Database Modes

WatchPilot supports two Docker database modes.

SQLite is the default and simplest option. Data is stored at `/data/watchpilot.db` inside the container and persisted through the `watchpilot_data` Docker volume:

```env
DATABASE_URL=file:/data/watchpilot.db?cache=shared&_fk=1
```

Use this when you want a single app container plus a persistent volume.

Postgres is optional. Enable the bundled Postgres service with a Compose profile:

```env
COMPOSE_PROFILES=postgres
DATABASE_URL=postgres://watchpilot:watchpilot@db:5432/watchpilot?sslmode=disable
POSTGRES_DB=watchpilot
POSTGRES_USER=watchpilot
POSTGRES_PASSWORD=watchpilot
```

Then run the same command:

```bash
docker compose up -d
```

Postgres data is persisted through the `watchpilot_postgres` Docker volume.

### Ollama Modes

WatchPilot can use Ollama in two ways.

Use Ollama from the host machine:

```env
OLLAMA_URL=http://host.docker.internal:11434
OLLAMA_MODEL=llama3.1
```

The Compose file maps `host.docker.internal` to the Docker host with `host-gateway`, which is especially important on Linux. If Ollama is installed on the host but WatchPilot cannot reach it, make sure Ollama is listening beyond its own loopback interface. For example:

```bash
OLLAMA_HOST=0.0.0.0:11434 ollama serve
```

When running in the Docker image, WatchPilot also normalizes `localhost`, `127.0.0.1`, and `::1` service URLs for Plex, Ollama, and Tautulli to `host.docker.internal`. That protects older `.env` files where `OLLAMA_URL=http://localhost:11434` was set before moving into Docker.

Or use the bundled Ollama container:

```env
COMPOSE_PROFILES=ollama
OLLAMA_URL=http://ollama:11434
OLLAMA_MODEL=llama3.1
```

Start the stack and pull the model into the Ollama container:

```bash
docker compose up -d
docker compose exec ollama ollama pull llama3.1
```

You can combine profiles with commas:

```env
COMPOSE_PROFILES=postgres,ollama
```

### Releases

Docker images are published to GitHub Container Registry by the GitHub Actions workflow in `.github/workflows/docker.yml`.

To cut a release, create and push a semver tag:

```bash
git tag v0.1.0
git push origin v0.1.0
```

That publishes the image as both:

```text
ghcr.io/jrecasens95/watchpilot:0.1.0
ghcr.io/jrecasens95/watchpilot:latest
```

Then replace the `build` block in `docker-compose.yml` with:

```yaml
image: ghcr.io/jrecasens95/watchpilot:latest
```

## Configuration

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `PLEX_URL` | Yes | `http://host.docker.internal:32400` | Base URL for your Plex server. |
| `PLEX_TOKEN` | Yes | empty | Plex access token used to read libraries and metadata. |
| `DATABASE_URL` | No | `file:/data/watchpilot.db?cache=shared&_fk=1` | Gorm database URL. Supports SQLite and Postgres. |
| `COMPOSE_PROFILES` | No | empty | Set to `postgres` to start the bundled Postgres service. |
| `POSTGRES_DB` | No | `watchpilot` | Compose database name. |
| `POSTGRES_USER` | No | `watchpilot` | Compose database user. |
| `POSTGRES_PASSWORD` | No | `watchpilot` | Compose database password. |
| `OLLAMA_URL` | No | `http://host.docker.internal:11434` | Ollama base URL for local AI recommendations. |
| `OLLAMA_MODEL` | No | `llama3.1` | Ollama model name. |
| `TAUTULLI_URL` | No | empty | Tautulli base URL. |
| `TAUTULLI_API_KEY` | No | empty | Tautulli API key. |
| `CORS_ORIGINS` | No | local origins | Allowed browser origins for development. |
| `PORT` | No | `3000` in Docker, `4000` locally | API/web server port. |
| `WEB_DIR` | No | `/app/web` in Docker | Static frontend directory served by the API. |
| `WATCHPILOT_CONTAINER` | No | `true` in Docker | Enables Docker-friendly host URL normalization. |

## Troubleshooting Docker

Check whether the backend is alive:

```bash
curl http://localhost:3000/health
docker compose ps
docker compose logs -f watchpilot
```

If `GET /health` does not respond, the app container is not running correctly or port `3000` is already in use.

Check whether WatchPilot can see Ollama:

```bash
curl http://localhost:3000/ai/status
```

If it returns an Ollama connection error, either:

- keep using host Ollama and make sure `OLLAMA_URL=http://host.docker.internal:11434`
- start host Ollama with `OLLAMA_HOST=0.0.0.0:11434 ollama serve`
- or enable the bundled container with `COMPOSE_PROFILES=ollama` and `OLLAMA_URL=http://ollama:11434`

If `/ai/status` connects but says the model is unavailable, pull the configured model:

```bash
ollama pull llama3.1
```

or, for the bundled container:

```bash
docker compose exec ollama ollama pull llama3.1
```

## Development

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

For frontend development, keep:

```bash
VITE_API_URL=http://localhost:4000
```

in `apps/web/.env`.

## API

Current public endpoints:

- `GET /health`
- `GET /plex/libraries`
- `POST /sync/movies/:sectionId`
- `POST /sync/shows/:sectionId`
- `GET /movies`
- `GET /shows`
- `GET /recommendations/today`
- `GET /recommendations/shows`
- `POST /recommendations/ask`
- `GET /recommendations/feedback/stats`
- `POST /recommendations/feedback`
- `GET /ai/status`
- `POST /ai/recommend`

Example AI recommendation request:

```json
{
  "mood": "chill",
  "maxDuration": 120,
  "contentType": "movie",
  "genres": ["Comedy", "Adventure"],
  "onlyUnwatched": true
}
```

## Privacy

WatchPilot stores synced metadata and recommendation feedback in its database. It does not need cloud services to run. If Ollama is configured, recommendation prompts are sent to your Ollama server. If Tautulli is configured, WatchPilot reads analytics from your Tautulli server.

Protect your `.env` file and never commit real Plex or Tautulli tokens.

## Roadmap

- First-run setup flow in the UI
- Authentication for shared deployments
- Scheduled library sync
- Better recommendation explanations
- Release images published to GHCR
- English and Spanish UI language support

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for local setup and contribution guidelines.

## Security

Please do not open public issues containing tokens, private URLs, or library data. See [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE).
