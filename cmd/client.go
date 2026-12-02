package main

import (
	"bufio"
	"fmt"
	"net"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8000")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)

	messages := []string{
		"Hello",
		"How are you?",
		"Testing persistent connections",
	}

	for _, message := range messages {
		fmt.Fprintln(conn, message)

		response, err := reader.ReadString('\n')
		if err != nil {
			panic(err)
		}

		fmt.Print(response)
	}
}