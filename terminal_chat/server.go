package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
)

const ADDRESS = ":8000"

var clients = make(map[net.Conn]bool)
var mutex sync.Mutex

func broadcastMessage(sender net.Conn, msg string) {
	mutex.Lock()
	defer mutex.Unlock()
	for client := range clients {
		if client == sender {
			continue
		}
		_, err := fmt.Fprintf(client, "%s: %s\n", sender.RemoteAddr().String(), msg)

		if err != nil {
			log.Println("Broadcast Error:", err)
			client.Close()
		}
	}

}

func handleConnection(conn net.Conn) {
	defer func() {
		mutex.Lock()
		delete(clients, conn)
		conn.Close()
		mutex.Unlock()
	}()

	mutex.Lock()
	clients[conn] = true
	mutex.Unlock()

	clientConnMsg := fmt.Sprintf("New client added %s", conn.RemoteAddr().String())
	broadcastMessage(conn, clientConnMsg)

	for {
		reader := bufio.NewReader(conn)
		msg, err := reader.ReadString('\n')

		if err != nil {
			log.Println("Read Error:", err)
			return
		}

		clean_msg := strings.TrimSpace(msg)

		if clean_msg == "/quit" {
			broadcastMessage(conn, "A client is disconnected")
			return
		}

		if clean_msg == "" {
			continue
		}

		broadcastMessage(conn, clean_msg)

	}

}

func main() {
	// i. create socket
	// ii. bind address to this socket
	// iii. listen to request
	listener, err := net.Listen("tcp", ADDRESS)

	if err != nil {
		log.Println("Listen Error:", err)
		return
	}

	fmt.Println("Server running on", ADDRESS)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Accept Error:", err)
			return
		}
		go handleConnection(conn)
	}
}
