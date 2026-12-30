<h1 align="center">
    ds-lab
</h1>

<p align="center">
    Learning distributed systems by building them: from a single TCP connection up to a replicated key-value store, in Go.
</p>

<p align="right">
    <img alt="Go" src="https://img.shields.io/badge/Go-1.27.4-00ADD8" />
    <img alt="License" src="https://img.shields.io/github/license/kutaycoskuner/ds-lab" />
    <img alt="Last Update" src="https://img.shields.io/github/last-commit/kutaycoskuner/ds-lab" />
</p>

------------------------------------------------------------------------------------------

## Contents

- Setup
    - [00 Setup](docs/00-setup.md): Go, Docker, first program locally and in a container
        - [What & why](docs/00-setup.md#what--why)
        - [Steps](docs/00-setup.md#steps)
        - [Lessons](docs/00-setup.md#lessons)
        - [Problems](docs/00-setup.md#problems)
- Networking
    - [01 Networking](docs/01-networking.md): path of a web request, ports, TCP echo server, many clients at once, framing messages, length prefix, maximum message size, timeouts, UDP, chat server with a mutex
        - [What & why](docs/01-networking.md#what--why)
        - [The code](docs/01-networking.md#the-code)
        - [Steps](docs/01-networking.md#steps)
        - [How the server works](docs/01-networking.md#how-the-server-works)
        - [Lessons](docs/01-networking.md#lessons)
        - [Problems](docs/01-networking.md#problems)

------------------------------------------------------------------------------------------

## Folders

```text
ds-lab/
├── 00-setup/
│   └── hello/              # first program and its Dockerfile
├── 01-networking/          # one runnable folder per step
│   ├── 01-accept-one/      # accept one client, stop
│   ├── 02-echo/            # send back what a client sends
│   ├── 03-many-clients/    # one goroutine per client
│   ├── 04-framing/         # one message per line (server/, client/)
│   ├── 05-length-prefix/   # 4-byte length header (server/, client/)
│   ├── 06-max-size/        # refuse lengths over 1 MB (server/, client/, bad-client/)
│   ├── 07-timeouts/        # disconnect clients silent for 10 s
│   ├── 08-udp/             # echo over UDP, with a server that drops packets (server/, client/, lossy-server/)
│   └── 09-chat/            # every line goes to all clients; shared list guarded by a mutex
├── docs/                   # one page per topic: what & why, steps, lessons, problems
└── go.mod                  # Go module: github.com/kutaycoskuner/ds-lab
```

------------------------------------------------------------------------------------------

## Usage

- every step is a complete program, run from the repository root
- a server keeps running in one terminal (Ctrl+C stops it); its clients run in a second one
- example: the newest networking step

```bash
# Terminal 1 (server)
go run ./01-networking/09-chat/server

# Terminal 2 (client A) and Terminal 3 (client B): type a line in one, it appears in the other
curl.exe telnet://127.0.0.1:9000
```

- the expected output of each step is in its docs page, under Steps

------------------------------------------------------------------------------------------

## Setup

- **Go 1.27+**: [Install Go](https://go.dev/doc/install)
- **Git**: [Install Git](https://git-scm.com/downloads)
- **Docker** (optional, for running a program in a container): [Install Docker Desktop](https://docs.docker.com/get-docker/)

```bash
# 1. Clone the repository
git clone https://github.com/kutaycoskuner/ds-lab.git
cd ds-lab

# 2. Check that Go is found
#   a new terminal is needed after installing Go, so it finds the go command
go version

# 3. Check that every step compiles
go vet ./...

# 4. Run the first program
go run ./00-setup/hello
```

- step by step, with expected output and Windows / macOS / Linux variants: [00 Setup](docs/00-setup.md)
