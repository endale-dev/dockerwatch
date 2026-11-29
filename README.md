# Dockerwatch

A local Docker dashboard with resource history, container controls, and image management.

## Install

Download an archive from [Releases](https://github.com/endale-dev/dockerwatch/releases/latest) and extract it. Choose `amd64` for x64 processors or `arm64` for ARM processors, including Apple Silicon. Binaries are provided for Windows, Linux, and macOS (`darwin`).

Start Docker, then run the executable:

```sh
dockerwatch --port 9000
```

From the extracted directory, use `./dockerwatch --port 9000` on Linux/macOS or `.\dockerwatch.exe --port 9000` in PowerShell. On Linux/macOS, run `chmod +x dockerwatch` if needed. Put the executable in a directory on your PATH to use `dockerwatch` from anywhere.

Open [localhost:9000](http://localhost:9000). The executable includes the UI and SQLite driver. No Go installation, source checkout, or web folder is needed. Docker Engine must be installed and accessible to your user.

## CLI

| Option | Default |
| --- | --- |
| `--port` | `8080` |
| `--host` | `127.0.0.1` |
| `--db` | User config directory + `dockerwatch/metrics.db` |
| `--version` | Print the version and exit |
| `--help` | Show command options |

`DOCKERWATCH_ADDR` and `DOCKERWATCH_DB` are supported; command flags take precedence. Standard Docker environment settings, including `DOCKER_HOST`, select the engine. The default address is local only. The app has no login system, so keep it on a trusted interface.

The default database lives under `%AppData%` on Windows, `~/.config` on Linux (or `XDG_CONFIG_HOME`), and `~/Library/Application Support` on macOS. Use `--db` to choose another location or an existing database.

## Desktop

The overview shows CPU, memory, network, disk, and process readings. The sidebar collapses and remembers its state.

![Desktop overview with live CPU history and container controls](docs/screenshots/desktop-cpu.png)

![Desktop memory history](docs/screenshots/desktop-memory.png)

The Containers tab supports start, stop, restart, pause, and resume. Stop and restart require confirmation. The Images tab supports search, copying IDs, and confirmed removal. Removal never uses Docker's force option.

![Desktop image management](docs/screenshots/desktop-images.png)

CPU is measured per core: 100% equals one fully used core. Memory uses binary units. Network and disk values are cumulative counters. Running containers are sampled about every five seconds. SQLite retains seven days of history, with up to 720 samples displayed per graph.

## API

| Method and route | Purpose |
| --- | --- |
| `GET /api/containers` | Container list |
| `GET /api/overview` | Resource snapshot |
| `GET /api/history?id=<id>&minutes=60` | Stored samples |
| `GET /api/images` | Local images |
| `POST /api/containers/<id>/<action>` | `start`, `stop`, `restart`, `pause`, or `resume` |
| `DELETE /api/images/<id>` | Remove an image without forcing |

Mutation requests require `X-Dockerwatch-Request: 1`. Browser requests must come from the same origin.

## Build and verify

Go 1.27.2 or newer is required to build from source:

```sh
go test ./...
go vet ./...
go build -o dockerwatch .
node --check web/app.js
```

Node is only used for the optional JavaScript syntax check. Pushing a version tag such as `v0.2.0` builds all six OS/architecture targets, packages them with SHA-256 checksums, and publishes a GitHub release.

Verified with real Linux containers: metrics, pause/resume/start/stop/restart, cancellation, image deletion conflicts, image removal, filtering, search, SQLite persistence, and the bundled Windows executable launched outside the repository. Linux x64 and ARM64 binaries also execute in Docker. Native Windows container CPU calculation has unit coverage. macOS and Windows ARM64 are cross-compiled; native runtime testing remains unverified.
