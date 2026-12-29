package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

// maxMessageSize is the biggest message the server accepts, in bytes.
// A header is 4 bytes, so a client can announce up to 4,294,967,295 bytes (about 4 GB).
// Without this limit, `make` below would try to reserve that much memory
// before a single byte of the message arrived.
// 1024 * 1024 = 1,048,576 bytes = 1 MB, far more than a command like "SET name kutay" needs.
//
// `const` declares a value that never changes. Outside a function, Go needs
// `const` or `var`; the short form `:=` only works inside functions.
const maxMessageSize = 1024 * 1024

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("cannot listen:", err)
		return
	}

	fmt.Println("listening on", listener.Addr())

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("cannot accept:", err)
			return
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	client := conn.RemoteAddr()
	fmt.Println("client connected from", client)

	header := make([]byte, 4)
	for {
		_, err := io.ReadFull(conn, header)
		if err != nil {
			fmt.Println(client, "connection ended:", err)
			return
		}
		length := binary.BigEndian.Uint32(header)

		// Check the length BEFORE `make`: once `make` runs, the memory is already taken.
		// The number came from the network, so it can be anything (a bug or an attacker).
		if length > maxMessageSize {
			fmt.Printf("%v announced %d bytes, limit is %d: closing connection\n", client, length, maxMessageSize)
			// We refuse to read the message, so we no longer know where the next
			// header starts in the stream. The only safe move is to stop.
			// `return` leaves handle, and `defer conn.Close()` above closes the connection.
			return
		}

		message := make([]byte, length)
		_, err = io.ReadFull(conn, message)
		if err != nil {
			fmt.Println(client, "message cut off:", err)
			return
		}
		fmt.Printf("%v sent %d bytes: %q\n", client, length, message)

		conn.Write(header)
		conn.Write(message)
	}
}
