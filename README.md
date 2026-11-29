# Dockerwatch

A local dashboard for Docker containers. It shows live CPU, memory, network, disk, and process usage, and keeps recent resource history in SQLite.

## Desktop preview

Captured from a live Docker engine with an nginx container, a CPU-limited Alpine worker, and a completed Alpine container. These are real readings from the test workloads.

### CPU history

![Desktop dashboard showing live CPU history and the container inventory](docs/screenshots/desktop-cpu.png)

### Memory history

![Desktop dashboard showing nginx memory history and resource details](docs/screenshots/desktop-memory.png)

CPU usage is measured per core: 100% equals one fully used core. Memory uses binary units (KiB, MiB, GiB). Network and disk readings are cumulative counters, not transfer rates.

## Run

1. Start Docker.
2. From the project directory, run `go run .`.
3. Open [http://127.0.0.1:8080](http://127.0.0.1:8080).

The downloaded executable includes the UI and SQLite driver; Go is only required when building from source (`go build -o dockerwatch .`). Dockerwatch connects to the Docker daemon configured by your Docker environment. The default server address listens on the local machine only.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `DOCKERWATCH_ADDR` | `127.0.0.1:8080` | Dashboard listen address |
| `DOCKERWATCH_DB` | OS user config directory + `dockerwatch/metrics.db` | SQLite file path |

Dockerwatch samples running containers about every five seconds. It retains seven days of history and displays up to 720 points per graph. The dashboard is bundled into the executable and works from any directory. Flags `--port`, `--host`, and `--db` override the environment. Use `--help` or `--version` for CLI information.

## API

| Route | Description |
| --- | --- |
| `GET /api/containers` | Current container list |
| `GET /api/overview` | Live resource snapshot |
| `GET /api/history?id=<container-id>&minutes=60` | Stored samples for a container |

Dockerwatch is read only: it does not start, stop, or modify containers.

## Verification

Run `go test ./...`, `go vet ./...`, and `node --check web/app.js` to check the backend and frontend syntax. Node is only needed for the JavaScript syntax check.

The desktop review covered live Linux container metrics, running and stopped states, search, filters, container selection, graph ranges, refresh behavior, and SQLite history after restarting the app. Native Windows CPU calculation is covered by a unit test; it has not been exercised against a Windows container daemon.
