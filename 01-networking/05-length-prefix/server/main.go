package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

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
