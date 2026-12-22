package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
)

const PORT = ":8000"

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	message, err := reader.ReadString('\n')

	if err != nil {
		log.Printf("Read error: %v", err)
		return
	}

	response := fmt.Sprintf("ACK: %s\n", message)

	_, err = conn.Write([]byte(response))

	if err != nil {
		log.Printf("Server write error: %v", err)
	}
}

func main() {
	listener, err := net.Listen("tcp", PORT)

	if err != nil {
		log.Fatal("Error listening ", err)
	}

	defer listener.Close()
	fmt.Println("Server running on port", PORT)

	conn, err := listener.Accept()

	if err != nil {
		log.Println("Error accepint conn:", err)
		return
	}

	handleConnection(conn)

}
