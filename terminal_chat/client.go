package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

const ADDRESS = ":8000"

func main() {

	conn, err := net.Dial("tcp", ADDRESS)

	if err != nil {
		log.Println("Client connection error:", err)
	}

	defer conn.Close()

	fmt.Println("Connected to the server")
	fmt.Println("Type /quit to quit the connection")

	go func() {
		for {
			reader := bufio.NewReader(conn)

			msg, err := reader.ReadString('\n')

			if err != nil {
				log.Println("Client message read error:", err)
				return
			}

			fmt.Print(msg)
		}

	}()

	for {
		scanner := bufio.NewScanner(os.Stdin)

		if scanner.Scan() {
			msg := scanner.Text()

			clean_msg := strings.TrimSpace(msg)

			if clean_msg == "/quit" {
				fmt.Fprintf(conn, "%s\n", clean_msg)
				os.Exit(0)
			}

			_, err := fmt.Fprintf(conn, "%s\n", clean_msg)

			if err != nil {
				log.Println("Client message writer error:", err)
				return
			}
		}
	}
}
