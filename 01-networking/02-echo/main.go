package main

import (
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("cannot listen:", err)
		return
	}
	fmt.Println("listening on", listener.Addr())

	conn, err := listener.Accept()
	if err != nil {
		fmt.Println("cannot accept:", err)
		return
	}
	fmt.Println("client connected from", conn.RemoteAddr())
	defer conn.Close()

	buffer := make([]byte, 1024)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("connection ended:", err)
			return
		}
		fmt.Printf("received %d bytes: %q\n", n, buffer[:n])
		conn.Write(buffer[:n])
	}
}
