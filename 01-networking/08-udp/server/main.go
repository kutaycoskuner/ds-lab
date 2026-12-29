package main

import (
	"fmt"
	"net"
)

// A UDP echo server: every packet that arrives is sent back to its sender.
// Compared with the TCP servers before it: no Accept, no connection per client,
// no goroutine per client, no framing. One socket, one loop.
func main() {
	// ListenPacket opens a UDP socket. "udp" instead of "tcp"; the same port number
	// can be used by TCP and UDP at the same time, they are separate.
	conn, err := net.ListenPacket("udp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("cannot listen:", err)
		return
	}
	defer conn.Close()

	fmt.Println("listening on", conn.LocalAddr(), "(udp)")

	// One buffer for every packet. Its size is the limit: a packet can't make the
	// server reserve more, because the server never asks the client how big it is.
	// 2048 bytes is plenty for our test messages; the UDP maximum is about 64 KB.
	buffer := make([]byte, 2048)
	for {
		// ReadFrom waits for one packet and returns three things:
		// n: how many bytes it had, addr: who sent it, err: a problem, if any.
		// A packet always arrives whole, as one message: no framing needed.
		n, addr, err := conn.ReadFrom(buffer)
		if err != nil {
			// There is no connection to end: print the problem and wait for the next packet.
			fmt.Println("read error:", err)
			continue
		}

		// buffer[:n] is the part of the buffer this packet filled.
		fmt.Printf("%v sent %d bytes: %q\n", addr, n, buffer[:n])

		// WriteTo needs the address: the socket isn't tied to one client.
		conn.WriteTo(buffer[:n], addr)
	}
}
