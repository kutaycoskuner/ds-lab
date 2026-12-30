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

## The code

- one folder per step in [01-networking/](../01-networking/); each is a complete program that still runs
- a new step starts as a copy of the previous folder
- to see what a step changed: in VS Code, right-click one `main.go` → Select for Compare, right-click the other → Compare with Selected

    | Folder | What it adds | Problem it shows or solves |
    |---|---|---|
    | [01-accept-one](../01-networking/01-accept-one/main.go) | listen on a port, accept one client, stop | what a connection and a port are |
    | [02-echo](../01-networking/02-echo/main.go) | read bytes and send them back | a second client gets no answer |
    | [03-many-clients](../01-networking/03-many-clients/main.go) | accept in a loop, one goroutine per client | many clients at once; messages can melt together |
    | [04-framing](../01-networking/04-framing/) | `server/` reads one message per line; `client/` sends two | where one message ends; a message can't contain a newline |
    | [05-length-prefix](../01-networking/05-length-prefix/) | a 4-byte length header before each message | messages may contain anything, newlines included |
    | [06-max-size](../01-networking/06-max-size/) | `server/` refuses lengths over 1 MB; `bad-client/` announces 4 GB and sends nothing | a number from the network can't be trusted |
    | [07-timeouts](../01-networking/07-timeouts/) | a read deadline before every message: 10 s of silence closes the connection | a silent client holds a connection forever |
    | [08-udp](../01-networking/08-udp/) | the echo over UDP: `server/`, `client/` with a 1 s answer deadline, `lossy-server/` that drops about 30% of packets | what TCP did for us: no handshake, no resend, lost packets stay lost |
    | [09-chat](../01-networking/09-chat/server/main.go) | a shared list of clients, guarded by a mutex; every line goes to all other clients | goroutines that share data |

## Steps

- every server step: Terminal 1 (server), from the repository root; it keeps running, Ctrl+C stops it
- every client step: Terminal 2 (client), or Terminal 3 for a second client
- only one server can use port 9000 at a time: stop the running one before starting another step's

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

2. **Accept one client**: [01-accept-one](../01-networking/01-accept-one/main.go)
    - Terminal 1 (server)
        ```bash
        go run ./01-networking/01-accept-one
        ```
    - expect in Terminal 1: `listening on 127.0.0.1:9000`; the server waits in `Accept()`
    - Terminal 2 (client)
        - <windows>
            ```powershell
            Test-NetConnection 127.0.0.1 -Port 9000
            ```
        - <macos, linux>
            ```bash
            nc -z 127.0.0.1 9000
            ```
    - expect in Terminal 1: `client connected from 127.0.0.1:56108`, then the server ends
3. **Echo what a client sends**: [02-echo](../01-networking/02-echo/main.go)
    - Terminal 1 (server)
        ```bash
        go run ./01-networking/02-echo
        ```
    - Terminal 2 (client): type a line and press Enter
        - <windows>
            ```powershell
            curl.exe telnet://127.0.0.1:9000
            ```
        - <macos, linux>
            ```bash
            nc 127.0.0.1 9000
            ```
    - expect in Terminal 2: the same line comes back
    - expect in Terminal 1: `received 6 bytes: "hello\n"`
    - then Terminal 3 (client B), the same command, while client A stays connected
    - expect in Terminal 3: nothing comes back until client A disconnects
4. **Serve many clients at once**: [03-many-clients](../01-networking/03-many-clients/main.go)
    - Terminal 1 (server)
        ```bash
        go run ./01-networking/03-many-clients
        ```
    - Terminal 2 (client A) and Terminal 3 (client B): connect as in step 3 and type in both
    - expect: both get their own text back; Terminal 1 shows two different client ports
    - try: remove `go` in front of `handle(conn)` and repeat; client B waits again
5. **Frame messages: one per line**: [04-framing](../01-networking/04-framing/)
    - Terminal 1 (server)
        ```bash
        go run ./01-networking/04-framing/server
        ```
    - Terminal 2 (client): sends `hello` and `world`, prints nothing and ends by itself
        ```bash
        go run ./01-networking/04-framing/client
        ```
    - expect in Terminal 1: `sent: "hello"` and `sent: "world"` on two lines
    - the same client against [03-many-clients](../01-networking/03-many-clients/main.go), with the newlines removed, gave `sent 10 bytes: "helloworld"`
    - a two-line poem sent as one message, `"roses are red\nviolets are blue\n"`, arrives as 2 messages: the end marker is inside the data
6. **Frame messages with a length header**: [05-length-prefix](../01-networking/05-length-prefix/)
    - the client sends 4 bytes with the message length, then the message
    - first the new client against the old `04-framing` server
        - Terminal 1 (server)
            ```bash
            go run ./01-networking/04-framing/server
            ```
        - Terminal 2 (client)
            ```bash
            go run ./01-networking/05-length-prefix/client
            ```
        - expect in Terminal 2: `sent header [0 0 0 31] and 31 bytes of message`
        - expect in Terminal 1: `sent: "\x00\x00\x00\x1froses are red"` and `sent: "violets are blue"`: the old server glues the header to the text and still splits at newlines
    - then both sides on the new protocol
        - Terminal 1 (server): Ctrl+C, then
            ```bash
            go run ./01-networking/05-length-prefix/server
            ```
        - Terminal 2 (client): the same client command as above
        - expect in Terminal 1: one line, `sent 31 bytes: "roses are red\nviolets are blue\n"`
7. **Refuse messages that are too big**: [06-max-size](../01-networking/06-max-size/)
    - Terminal 1 (server)
        ```bash
        go run ./01-networking/06-max-size/server
        ```
    - Terminal 2 (client): the normal client still works
        ```bash
        go run ./01-networking/06-max-size/client
        ```
    - expect in Terminal 1: `sent 31 bytes: ...` as in step 6
    - Terminal 2 (client): the bad client, header `[255 255 255 255]` and no message
        ```bash
        go run ./01-networking/06-max-size/bad-client
        ```
    - expect in Terminal 2: `sent header [255 255 255 255] and no message`, then `server closed the connection: <nil>`; `<nil>` means a clean close
    - expect in Terminal 1: `announced 4294967295 bytes, limit is 1048576: closing connection`; the server keeps running for other clients
8. **Disconnect silent clients**: [07-timeouts](../01-networking/07-timeouts/)
    - Terminal 1 (server)
        ```bash
        go run ./01-networking/07-timeouts/server
        ```
    - Terminal 2 (client): connect and type nothing
        - <windows>
            ```powershell
            curl.exe telnet://127.0.0.1:9000
            ```
        - <macos, linux>
            ```bash
            nc 127.0.0.1 9000
            ```
    - expect in Terminal 1, about 10 s after `client connected from`: `connection ended: read tcp 127.0.0.1:9000->127.0.0.1:62873: i/o timeout`; Terminal 2 returns to its prompt
    - then the same command again, type `hello` and press Enter
    - expect in Terminal 1: `announced 1751477356 bytes, limit is 1048576: closing connection`: the server reads `hell` (`0x68 0x65 0x6c 0x6c`) as the length header
9. **Echo over UDP**: [08-udp](../01-networking/08-udp/)
    - UDP and TCP ports are separate: a TCP server on 9000 doesn't block a UDP one
    - first the client with no server running, Terminal 2 (client)
        ```bash
        go run ./01-networking/08-udp/client
        ```
    - expect in Terminal 2, about 1 s per line: `message 1 -> no answer: read udp ...: i/o timeout` up to `message 5`; no "connection refused", because nothing checked that a server is there
    - then with the server, Terminal 1 (server)
        ```bash
        go run ./01-networking/08-udp/server
        ```
    - Terminal 2 (client): the same client command
    - expect in Terminal 2: `message 1 -> "message 1"` up to `message 5`
    - expect in Terminal 1: five lines `127.0.0.1:... sent 9 bytes: "message 1"`
    - then the lossy server, Terminal 1 (server): Ctrl+C, then
        ```bash
        go run ./01-networking/08-udp/lossy-server
        ```
    - Terminal 2 (client): the same client command, 2 or 3 times; every run differs
    - expect in Terminal 1: `sent "message 4": DROPPED` for some messages, `echoed` for the rest
    - expect in Terminal 2: `no answer: ... i/o timeout` for each dropped message
10. **Chat between terminals**: [09-chat](../01-networking/09-chat/server/main.go)
    - Terminal 1 (server)
        ```bash
        go run ./01-networking/09-chat/server
        ```
    - expect in Terminal 1: `chat server listening on 127.0.0.1:9000`
    - Terminal 2 (client A) and Terminal 3 (client B): the same command in both; each stays connected
        - <windows>
            ```powershell
            curl.exe telnet://127.0.0.1:9000
            ```
        - <macos, linux>
            ```bash
            nc 127.0.0.1 9000
            ```
    - expect in Terminal 2: `127.0.0.1:... joined` when client B connects
    - Terminal 2 (client A): type `hi all`, Enter
    - expect in Terminal 3 and Terminal 1: `127.0.0.1:...: hi all`
    - Terminal 3 (client B): Ctrl+C
    - expect in Terminal 2: `127.0.0.1:... left`; Terminal 1 keeps running and serves the others

## How the server works

- as in [04-framing/server](../01-networking/04-framing/server/main.go)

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

- how the length header works, as in [05-length-prefix](../01-networking/05-length-prefix/)

    ```text
    [0 0 0 31] roses are red\nviolets are blue\n
     header     exactly 31 bytes of message
    ```

    1. client: `binary.BigEndian.PutUint32` writes the length into 4 bytes; the header is sent first, then the message
    2. server: `io.ReadFull(conn, header)` waits until exactly 4 bytes are there; a plain `conn.Read` may return fewer, because TCP can deliver them in pieces
    3. server: `binary.BigEndian.Uint32(header)` turns the 4 bytes back into the number
    4. server: a second `io.ReadFull` reads exactly that many bytes: the message
    - **big endian**: the most significant byte comes first, as numbers are written; many file formats use little endian; both sides only have to agree
    - why a fixed 4-byte header: the server has to know how much to read before it knows anything else; a header whose size varies would need its own end marker
    - `%q` shows bytes that aren't printable as `\x` plus their hexadecimal value: `\x1f` is 31

- why a maximum message size, as in [06-max-size](../01-networking/06-max-size/server/main.go)
    - a 4-byte header can announce up to 4,294,967,295 bytes (about 4 GB)
    - `make([]byte, length)` reserves that memory at once, before any of the message arrives
    - so the length is checked first: over `maxMessageSize` (1 MB) the server prints why and closes that one connection
    - closing is the only safe answer: without reading the message, the server no longer knows where the next header starts

        | | 05: trusts the header | 06: checks the header first |
        |---|---|---|
        | bad client sends `[255 255 255 255]` | tries to reserve 4 GB; if there isn't enough memory, Go stops the whole server (`fatal error: runtime: out of memory`), dropping every client | closes that one connection; other clients go on |
        | if the 4 GB was reserved | `io.ReadFull` waits forever for bytes that never come; the 4 GB stays taken | — |
        | cost | none | one `if`; messages over 1 MB are impossible |

    - 1 MB is far more than a command like `SET name kutay` (about 15 bytes) needs
    - a fixed limit, not "memory ÷ current clients": a limit that moves when clients join would reject a message that was fine a moment ago
    - total memory is bounded by `max message size × max clients`; a limit on clients comes later
    - `1024 * 1024` is written as a product to be readable as "1 MB"; Go computes a `const` while compiling, so it costs nothing when the server runs

- why a read deadline, as in [07-timeouts](../01-networking/07-timeouts/server/main.go)
    - without one, `io.ReadFull` waits forever for a client that sends nothing, or sends part of a message and stops; its connection and goroutine stay in use
    - `conn.SetReadDeadline(time.Now().Add(idleTimeout))`: a read still waiting at that moment returns the error `i/o timeout`, and the existing `if err != nil` closes the connection
    - a deadline is a point in time ("give up at 15:00:10"), not a duration

        | | set once, at connect | set again before every message |
        |---|---|---|
        | limits | the whole connection | the silence between messages |
        | good client, a message every 5 s, for a minute | cut off at 10 s | never cut off |
        | silent client | cut off at 10 s | cut off at 10 s |

    - it is set before the header and covers the message too, so a client that sends half a message and stops is cut off as well
    - 10 s is short for a test; real servers pick from how often their clients talk (often minutes), and long-lived clients send small "still here" messages (heartbeats, phase 5)

- how UDP differs from TCP, as in [08-udp](../01-networking/08-udp/)

    | | TCP | UDP |
    |---|---|---|
    | connection | handshake first, then a stream of bytes | none: each packet is sent to an address |
    | lost data | sent again automatically | gone |
    | order | as sent | can change |
    | message borders | none: framing needed | each packet is one message |
    | server code | `Accept`, one `conn` and goroutine per client | one socket, one loop: `ReadFrom` tells who sent it, `WriteTo` answers |
    | used for | web, databases, most protocols | DNS, video calls, games: a late answer is worse than a lost one |

    - no length header needed: the packet borders are the message borders
    - the size limit is the server's own buffer (2048 bytes here), not a number from the client; the UDP maximum is about 64 KB
    - the timeout moves to the client: the server holds nothing per client, but the client waits for an answer that may never come
    - on one machine packets are almost never lost: there is no network in between, so `lossy-server` drops about 30% on purpose
- why a lost answer is a problem
    - the client only sees "no answer"; it can't tell a lost request from a lost answer
    - sending again is safe for an echo, but not for `add 100 € to my account`: if only the answer was lost, the money is added twice
    - the fix: the client gives each request an ID and keeps it for every retry; the server remembers finished IDs and their answers, and repeats the answer instead of the work
    - a request that is safe to repeat is **idempotent**: "set balance to 100 €" is, "add 100 €" isn't (phase 2)

- why a mutex, as in [09-chat](../01-networking/09-chat/server/main.go)
    - the chat server keeps one list of connections, `clients`, used by every client's goroutine: join adds, leave deletes, broadcast reads
    - goroutines can run at the same moment on different CPU cores, so there is no "whichever comes first"; their steps interleave
    - a Go map changed and read at the same time can stop the whole program: `fatal error: concurrent map iteration and map write`
    - `mu.Lock()` waits until no other goroutine holds the lock, then takes it; `mu.Unlock()` gives it back
    - the mutex is declared once, at the top of the file next to `clients`: a lock declared inside `handle` would be a new one per goroutine and protect nothing
    - the lock is needed for reading too: reading is only safe when nobody changes the data at the same moment
    - when a mutex is needed

        | Data | Used by | Changed? | Mutex? |
        |---|---|---|---|
        | `clients` in 09-chat | every client's goroutine | yes: join, leave | yes |
        | `header`, `message` in 05-07 | only its own client's goroutine | yes | no |
        | `maxMessageSize`, `idleTimeout` | every goroutine | no: `const` | no |

    - cost: while one goroutine holds the lock, the others wait; `broadcast` writes to every client under the lock, so one very slow client slows everyone (backpressure, phase 7)
    - the alternative: one goroutine owns the list and the others send it messages through a **channel** (phase 2)

- why clients talk only to the server
    - each chat client has one connection, to the server, and knows no other client's address; the server relays every line
    - this shape is **client-server** (a hub); the other is **peer-to-peer**, where every member connects to every other

        | | Through a server (09-chat) | Peer-to-peer |
        |---|---|---|
        | connections for 4 / 100 clients | 4 / 100 | 6 / 4,950, one per pair |
        | who knows the addresses | only the server | everyone must know everyone |
        | order of messages | the server decides one order for all | each peer may see a different order |
        | the server breaks | nobody can chat | the others go on |
        | used by | chat apps, most web services | BitTorrent, some games, video calls |

    - the server is a **single point of failure**: the fix is several servers that talk to each other while clients talk to one of them (replication, phase 4; Raft, phase 6)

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
- an end marker fails when it can appear in the data; a length header works for any content
- a protocol change needs both sides at once: two correct programs on different protocols still produce garbage
- `return` in `main` ends the whole program; in a client's goroutine it ends only that client
- in Go, errors are ordinary return values: check `err != nil` after every network call
- connected doesn't mean served: the operating system completes the handshake before the program accepts the client
- a bug that needs two clients at the same time can't be seen with one
- `go run` compiles what is saved on disk, not what is open in the editor
- keep each step as its own runnable folder: the problem stays visible, not only remembered
- never trust a number from the network: check it before using it, since a bug or an attacker can send any value
- in Go, `:=` only works inside a function; at the top of a file use `const` (never changes) or `var`
- every wait on the network needs a limit: a server that waits forever can be filled by clients that do nothing
- a client on a different protocol also sends garbage numbers: plain text `hello` became a length of about 1.7 GB
- with UDP, "no server", "request lost" and "answer lost" look the same to the sender: silence until the deadline
- a retry can do the work twice: requests need IDs, or must be safe to repeat (idempotent)
- to test failures, cause them on purpose: a local network almost never loses anything
- a mutex is needed when several goroutines share data and at least one changes it; the number of clients doesn't decide it
- one lock for one piece of shared data, declared next to it; every goroutine must use the same lock

## Problems

- the server seems to hang after `listening on` → it waits in `Accept()` for a client → not an error; connect from another terminal
- client B gets no answer → the server handles one client at a time → start `handle` with `go`
- removing `go` seems to change nothing → only one client is connected → keep client A connected while testing client B
- `sent 10 bytes: "helloworld"` → two messages were sent with nothing between them → end each message with `\n` and read by line
- `wsarecv: An established connection was aborted` → the client ended before the server's echo reached it → harmless; only that client's goroutine ends
- a change has no effect → the file wasn't saved → save, then `go run` again
- `02-echo` stops when its client leaves → `return` in `main` ends the program → serve clients in `handle` goroutines, as in `03-many-clients`
- a command typed in a terminal does nothing → that terminal still runs `curl`, so the text went to the server → Ctrl+C until the `PS ...>` prompt is back
- the poem arrives as 2 messages → the newline end marker is inside the message → length header (`05-length-prefix`)
- `syntax error: non-declaration statement outside function body` → `x := ...` at the top of a file → use `const x = ...`
- no `i/o timeout` after 10 s → an older step's server was still running → stop it with Ctrl+C, start the `07-timeouts` server

## Open questions

- phase 1 is complete; next is phase 2: HTTP by hand over a raw TCP socket, then the first version of the key-value store

## Changes

- 2026-12-30 — step 09-chat added: shared client list, mutex, when a mutex is needed, client-server vs peer-to-peer; phase 1 complete

- 2026-12-30 — step 08-udp added: UDP echo, client deadline, lossy server, TCP vs UDP table, lost answers and idempotency

- 2026-12-29 — step 07-timeouts added: read deadline before every message, silent client and plain-text tests, once vs every message table

- 2026-12-29 — step 06-max-size added: length checked before `make`, bad client test, 05 vs 06 table; open question moved on to silent clients
- 2026-12-27 — step 05-length-prefix added: length header, protocol mismatch, why fixed size; open question on untrusted lengths
- 2026-12-27 — code split into one folder per step (01-accept-one to 04-framing); steps rewritten to run each stage; new section "The code"
- 2026-12-13 — framing added: one message per line, echo client, server reads lines instead of raw bytes
- 2026-12-13 — page created: path of a web request, ports, echo server, many clients
