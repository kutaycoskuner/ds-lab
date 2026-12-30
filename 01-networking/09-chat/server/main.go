package main

import (
	"bufio"
	"fmt"
	"net"
	"sync"
)

// A TCP chat server: every line a client types is sent to all other clients.
// One message per line (newline framing, as in 04-framing), so `curl.exe telnet://`
// works as a chat client.
//
// New compared with the echo servers: the goroutines share data, the list of
// connected clients, so every use of that list is guarded by a lock (a mutex).

// clients is the shared list: one entry per connected client.
// A map works like a lookup table: map[key]value. The key is the connection;
// the value (bool) isn't used, only the keys matter: "is this client in the list".
var clients = make(map[net.Conn]bool)

// mu guards clients. Every goroutine takes the lock before it reads or changes
// clients, and gives it back afterwards. While one holds it, the others wait.
// Without it, two goroutines could change and read the map at the same moment,
// and Go stops the whole program with "fatal error: concurrent map ...".
var mu sync.Mutex

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("cannot listen:", err)
		return
	}

	fmt.Println("chat server listening on", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("cannot accept:", err)
			return
		}
		go handle(conn)
	}
}

// handle runs once per client, in its own goroutine.
func handle(conn net.Conn) {
	defer conn.Close()
	// The client's address, such as 127.0.0.1:50001, serves as its name.
	name := conn.RemoteAddr().String()

	// Join: add this client to the shared list, under the lock.
	mu.Lock()
	clients[conn] = true
	mu.Unlock()
	broadcast(conn, name+" joined")

	// Read lines until the client leaves. The scanner limits a line to 64 KB
	// by default, so a client can't make it read forever (compare 06-max-size).
	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		broadcast(conn, name+": "+scanner.Text())
	}

	// Leave: the loop ends when the client closes its terminal or the connection breaks.
	// Remove it from the list first, so nobody writes to a closed connection.
	mu.Lock()
	// delete removes a key from a map.
	delete(clients, conn)
	mu.Unlock()
	broadcast(conn, name+" left")
}

// broadcast sends message to every client except from, the one who sent it
// (that client already sees its own typing in its terminal).
func broadcast(from net.Conn, message string) {
	fmt.Println(message)

	// Hold the lock for the whole loop: nobody may join or leave while we go through the list.
	// defer gives the lock back when broadcast returns, also if something goes wrong.
	mu.Lock()
	defer mu.Unlock()

	// range goes through every key of the map; c is one connection at a time.
	for c := range clients {
		if c == from {
			continue
		}
		fmt.Fprintln(c, message)
	}
}
