package main

import (
	"fmt"
	"net"
)

func main() {
	PORT := "8080"
	listener, err := net.Listen("tcp", ":"+PORT)

	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}

	defer listener.Close()
	fmt.Printf("Server is listening on port %s - http://localhost:%s\n", PORT, PORT)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting the connection: ", err)
		}

		fmt.Printf("Accepted connection from %s\n", conn.RemoteAddr())

		handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	buffer := make([]byte, 2048)
	length, err := conn.Read(buffer)

	if err != nil {
		fmt.Println("Error saving connection stream to buffer: ", err)
	}

	fmt.Printf("Received: %s", string(buffer[:length]))

	_, err = conn.Write([]byte("Hello world!"))

	if err != nil {
		fmt.Println("Error writing to output connection buffer: ", err)
	}
}
