package main

import (
	"fmt"
	"net"
	"time"
)

// A UDP client: sends 5 numbered messages and waits up to 1 second for each echo.
// A message without an answer is reported as lost; nothing sends it again.
func main() {
	// Dial with "udp" opens no connection and sends nothing: no handshake.
	// It only remembers the server's address, so Write and Read need none.
	conn, err := net.Dial("udp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("cannot dial:", err)
		return
	}
	defer conn.Close()

	buffer := make([]byte, 2048)
	for i := 1; i <= 5; i++ {
		// Sprintf builds a string, like Printf, but returns it instead of printing it.
		message := fmt.Sprintf("message %d", i)
		conn.Write([]byte(message))

		// The timeout is on the client side: the packet or its answer may be lost,
		// and without a deadline Read would wait forever.
		conn.SetReadDeadline(time.Now().Add(1 * time.Second))
		n, err := conn.Read(buffer)
		if err != nil {
			fmt.Printf("%s -> no answer: %v\n", message, err)
			continue
		}
		fmt.Printf("%s -> %q\n", message, buffer[:n])
	}
}
