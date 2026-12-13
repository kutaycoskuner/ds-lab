# 00 Setup

Go and Docker installed, and a first program running both locally and in a container.

## What & why

- **Go**: a compiled programming language with one command, `go`, for running, building and managing code
    - why: networking is in the standard library, and running many things at once is cheap (goroutines)
- **Module**: a folder of Go code with a name, marked by a `go.mod` file
    - why: code in one folder can import code from another by its full name
- **Docker**: runs programs in containers, isolated from each other, each with its own files and network address
    - why: a distributed system needs several machines; containers stand in for them on one computer
- **Image**: a read-only template with a program and everything it needs
- **Container**: one running copy made from an image
- **Dockerfile**: the recipe an image is built from

## Steps

1. **Install Go.**
    - <windows>
        ```powershell
        winget install --id GoLang.Go -e
        ```
    - <macos>
        ```bash
        brew install go
        ```
    - <linux>
        - follow the official guide: <https://go.dev/doc/install>
    - restart the terminal (and the editor, if the terminal is inside it), then check:
        ```bash
        go version
        ```
    - expect: `go version go1.27.4 windows/amd64` (version and platform differ per machine)
2. **Install Docker and start it.**
    - official guide for Windows, macOS and Linux: <https://docs.docker.com/get-started/get-docker/>
    - Docker Desktop has to be running before any `docker` command that uses the engine
        ```bash
        docker run hello-world
        ```
    - expect: `Hello from Docker!`
3. **Create the module** (done once; `go.mod` is already in this repository).
    ```bash
    go mod init github.com/kutaycoskuner/ds-lab
    ```
    - expect: a `go.mod` file with a `module` line and a `go` line
4. **Run the first program**: [00-setup/hello/main.go](../00-setup/hello/main.go)
    ```bash
    go run ./00-setup/hello
    ```
    - expect: `hello from node 1  8080`
5. **Build its image and run it as a container**: [00-setup/hello/Dockerfile](../00-setup/hello/Dockerfile)
    ```bash
    docker build -t ds-hello -f 00-setup/hello/Dockerfile .
    docker run --rm ds-hello
    ```
    - run from the repository root: the final `.` is the folder Docker may copy files from
    - expect: the same line as in step 4, printed from inside a Linux container

## Lessons

- a program reads environment variables such as `PATH` when it starts; later changes need a restart
- `go.mod` is a file, not a folder; the module is the folder that contains it
- an import path is the module name plus the folder path
- Go error format: `file:line:column: problem`
- unused imports and variables are errors in Go, not warnings
- a compile error stops the whole program, not only the broken line
- `Println` puts a space between its values by itself
- an image is a snapshot: after a code change, run `docker build` again before `docker run`

## Problems

- `go: The term 'go' is not recognized...` → the terminal in VS Code still had the old `PATH` → close VS Code completely and reopen it
- `declared and not used: port` → a variable was created but never read → use it or remove it
- `error during connect: ... dockerDesktopLinuxEngine` → Docker Desktop wasn't running → start it and wait for the engine

## Changes

- 2026-12-13 — page created: Go, module, first program, Docker
