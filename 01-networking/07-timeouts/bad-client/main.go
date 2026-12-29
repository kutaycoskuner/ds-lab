package main

import (
	"fmt"
	"io"
	"net"
)

// bad-client lies about the message size: its header announces about 4 GB,
// but it never sends a message. It tests that the server checks the length
// before reserving memory for it.
func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("cannot connect:", err)
		return
	}
	defer conn.Close()

	// The biggest number 4 bytes can hold: 255 255 255 255 = 4,294,967,295.
	// `[]byte{...}` writes the bytes by hand instead of using binary.BigEndian.
	header := []byte{255, 255, 255, 255}
	conn.Write(header)
	fmt.Println("sent header", header, "and no message")

	// Wait for the server's reaction. A protected server closes the connection,
	// so Read returns an error at once. io.ReadAll reads until the connection ends.
	_, err = io.ReadAll(conn)
	fmt.Println("server closed the connection:", err)
}
