package main

import (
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

	fmt.Fprint(conn, "hello\n")
	fmt.Fprint(conn, "world\n")
}
