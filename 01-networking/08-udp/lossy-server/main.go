package main

import (
	"fmt"
	"math/rand"
	"net"
)

// lossy-server is the UDP echo server from server/, but it drops some packets on
// purpose, like a bad network would. On one machine real UDP packets are almost
// never lost, so this is how loss can be seen and tested.

// dropRate is the share of packets thrown away: 0.3 means about 3 in 10.
const dropRate = 0.3

func main() {
	conn, err := net.ListenPacket("udp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("cannot listen:", err)
		return
	}
	defer conn.Close()

	fmt.Println("listening on", conn.LocalAddr(), "(udp, dropping", dropRate*100, "% of packets)")

	buffer := make([]byte, 2048)
	for {
		n, addr, err := conn.ReadFrom(buffer)
		if err != nil {
			fmt.Println("read error:", err)
			continue
		}

		// rand.Float64() returns a random number between 0 and 1.
		// Below 0.3 happens in about 30% of cases: then the packet is "lost".
		if rand.Float64() < dropRate {
			fmt.Printf("%v sent %q: DROPPED\n", addr, buffer[:n])
			// continue skips the rest of the loop: no answer is sent.
			continue
		}

		fmt.Printf("%v sent %q: echoed\n", addr, buffer[:n])
		conn.WriteTo(buffer[:n], addr)
	}
}
