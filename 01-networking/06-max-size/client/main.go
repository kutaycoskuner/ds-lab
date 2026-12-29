package main

import (
	"encoding/binary"
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("cannot connect:", err)
		return
	}
	defer conn.Close()

	message := "roses are red\nviolets are blue\n"

	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(message)))

	conn.Write(header)
	conn.Write([]byte(message))
	fmt.Printf("sent header %v and %d bytes of message\n", header, len(message))
}
