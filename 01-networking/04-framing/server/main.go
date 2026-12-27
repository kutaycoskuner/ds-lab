package main

import (
	"bufio"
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

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Printf("%v sent: %q\n", client, line)
		fmt.Fprintln(conn, line)
	}
	fmt.Println(client, "connection ended")
}
