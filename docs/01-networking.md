# 01 Networking

How two programs find each other and exchange messages, built up to a server that handles many clients at once.

## What & why

- **IP address**: the number of a machine on a network
    - `127.0.0.1` (also `localhost`) always means "this machine"
- **DNS**: turns a name such as `example.com` into an IP address
    - why: people remember names, computers need numbers
- **Port**: a number from 0 to 65535 that picks one program on a machine
    - why: many programs share one IP address; `https` uses 443 by default, our server uses 9000
- **TCP**: a reliable two-way channel for bytes between two programs
    - opened by the **TCP handshake**, three short messages
    - why: HTTP and most other protocols are built on top of it
- **TLS**: proves who the server is and encrypts the channel; the `s` in `https`
- **HTTP**: the request "give me the page" and its answer
- **Round trip**: one message to the other machine and the answer back
    - why it matters: waiting for round trips is often what makes a distributed system slow
- **Protocol**: the rules two programs agree on for talking to each other
    - ours: one message per line
- **Framing**: the part of a protocol that says where a message begins and ends
    - why: TCP delivers bytes in order, but doesn't mark where one message stops
- **Goroutine**: a function that runs alongside the rest of the program, started with `go`
    - why: each client gets its own, so a slow client doesn't block the others

## Steps

1. **Measure what happens before a page appears.**
    - order: DNS → TCP → TLS → HTTP
    - <windows>
        ```powershell
        curl.exe -s -o NUL -w "dns: %{time_namelookup}\ntcp: %{time_connect}\ntls: %{time_appconnect}\nfirst byte: %{time_starttransfer}\n" https://example.com
        ```
    - <macos, linux>
        ```bash
        curl -s -o /dev/null -w "dns: %{time_namelookup}\ntcp: %{time_connect}\ntls: %{time_appconnect}\nfirst byte: %{time_starttransfer}\n" https://example.com
        ```
    - expect: four numbers in seconds, each larger than the one before
    - the numbers are running totals: subtract the previous one to get a step's own time

        | Step | Run 1 | Run 2 |
        |---|---|---|
        | DNS | 62 ms | 66 ms |
        | TCP | 24 ms | 21 ms |
        | TLS | 232 ms | 49 ms |
        | First byte | 24 ms | 22 ms |
        | Total | 341 ms | 158 ms |

2. **Start the echo server**: [01-networking/echo-server/main.go](../01-networking/echo-server/main.go)
    - Terminal 1 (server), from the repository root; it keeps running, Ctrl+C stops it
        ```bash
        go run ./01-networking/echo-server
        ```
    - expect: `listening on 127.0.0.1:9000`
3. **Connect as a client and send text.**
    - Terminal 2 (client); type a line and press Enter
    - <windows>
        ```powershell
        curl.exe telnet://127.0.0.1:9000
        ```
    - <macos, linux>
        ```bash
        nc 127.0.0.1 9000
        ```
    - expect in Terminal 2: the same line comes back
    - expect in Terminal 1: `client connected from 127.0.0.1:54223`, then `127.0.0.1:54223 sent: "asdf"`
4. **Connect a second client while the first stays connected.**
    - Terminal 3 (client B): the same command as in step 3
    - expect: both clients get their own text back; Terminal 1 shows two different client ports
5. **See what `go` does.**
    - in `main`, change `go handle(conn)` to `handle(conn)`, restart the server, repeat step 4
    - expect: client B gets nothing back while client A is connected
    - change it back to `go handle(conn)` afterwards
6. **Send two messages from a program**: [01-networking/echo-client/main.go](../01-networking/echo-client/main.go)
    - Terminal 1 (server): the echo server is running
    - Terminal 2 (client); it sends `hello` and `world`, prints nothing and ends by itself
        ```bash
        go run ./01-networking/echo-client
        ```
    - expect in Terminal 1: `sent: "hello"` and `sent: "world"` on two lines

## How the echo server works

1. `net.Listen` reserves port 9000
2. `listener.Accept()` waits for a client and returns the connection
3. `go handle(conn)` gives that client its own goroutine; `main` returns to `Accept()` at once
4. `bufio.NewScanner` collects the incoming bytes and cuts them at each newline; `Scan` waits for the next full line
5. `fmt.Fprintln` sends the line back, with its newline
6. `defer conn.Close()` closes the connection when `handle` ends

- why a goroutine per client

    | | one client at a time: `handle(conn)` | one goroutine each: `go handle(conn)` |
    |---|---|---|
    | client B while A is connected | connected, but gets no answer | served at once |
    | code | simpler: one thing happens at a time | clients run at the same time; shared data needs care |
    | good enough when | there is only ever one short-lived client | any real server |

- why framing: the same two messages, before and after

    | Server | Client sends | Server sees |
    |---|---|---|
    | reads raw bytes (`conn.Read`) | `hello` `world` | one message: `helloworld` |
    | reads one message per line | `hello\n` `world\n` | two messages: `hello`, `world` |

- two common ways to frame

    | | Newline after each message | Length before each message |
    |---|---|---|
    | looks like | `hello\nworld\n` | `5hello5world` |
    | good for | text that people type or read | any data, also text that contains newlines |
    | cost | a message can't contain a newline | hard to type by hand |

## Lessons

- a connection is identified by both ends: client address and port + server address and port
- the server's port is fixed so clients can find it; the operating system picks a free one for the client (an **ephemeral port**)
- the server must be listening before a client connects; otherwise the connection is refused
- setting up a connection can cost more time than the answer itself, so real systems reuse connections
- one measurement tells little: network times vary on every run
- TCP delivers bytes, not messages: several sends can arrive as one, and one send can arrive in pieces
- client and server must follow the same framing rule
- in Go, errors are ordinary return values: check `err != nil` after every network call
- connected doesn't mean served: the operating system completes the handshake before the program accepts the client
- a bug that needs two clients at the same time can't be seen with one

## Problems

- the server seems to hang after `listening on` → it waits in `Accept()` for a client → not an error; connect from another terminal
- client B gets no answer → the server handles one client at a time → start `handle` with `go`
- removing `go` seems to change nothing → only one client is connected → keep client A connected while testing client B
- `sent 10 bytes: "helloworld"` → two messages were sent with nothing between them → end each message with `\n` and read by line
- `wsarecv: An established connection was aborted` → the client ended before the server's echo reached it → harmless; only that client's goroutine ends

## Changes

- 2026-12-13 — framing added: one message per line, echo client, server reads lines instead of raw bytes
- 2026-12-13 — page created: path of a web request, ports, echo server, many clients
