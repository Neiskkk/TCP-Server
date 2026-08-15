package main

import (
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println("Server is listening on localhost:8080")
	defer listener.Close()
	for {
		connect, err := listener.Accept()
		if err != nil {
			fmt.Println(err)
			continue
		}

		_, err = connect.Write([]byte("OK\n"))

		if err != nil {
			fmt.Println(err)
		}

		connect.Close()
	}
}
