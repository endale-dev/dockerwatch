# Dockerwatch

A local dashboard for Docker containers. It shows live CPU, memory, network, disk, and process usage, and keeps recent resource history in SQLite.

## Run

1. Start Docker.
2. From the project directory, run `go run .`.
3. Open [http://127.0.0.1:8080](http://127.0.0.1:8080).

Go 1.27.2 or newer is required. Dockerwatch connects to the Docker daemon configured by your Docker environment. The default server address listens on the local machine only.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `DOCKERWATCH_ADDR` | `127.0.0.1:8080` | Dashboard listen address |
| `DOCKERWATCH_DB` | `data/dockerwatch.db` | SQLite file path |

Dockerwatch samples running containers about every five seconds. It retains seven days of history and displays up to 720 points per graph. The dashboard and its assets are served from the `web` directory, so start the app from the project directory.

## API

| Route | Description |
| --- | --- |
| `GET /api/containers` | Current container list |
| `GET /api/overview` | Live resource snapshot |
| `GET /api/history?id=<container-id>&minutes=60` | Stored samples for a container |

Dockerwatch is read only: it does not start, stop, or modify containers.
