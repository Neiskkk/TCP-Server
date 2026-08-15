package main

import (
	"fmt"
	"net"
)

func main() {
	connect, err := net.Dial("tcp", "localhost:8080")

	if err != nil {
		fmt.Println(err)
		return
	}
	defer connect.Close()

	fmt.Println("Connected to server!")

	buffer := make([]byte, 128)
	n, err := connect.Read(buffer)
	if err != nil {
		fmt.Println(err)
		return
	}

	message := string(buffer[:n])
	if message != "OK\n" {
		fmt.Println("Unexpected message:", message)
		return
	}

	fmt.Println("message is correct")
}
