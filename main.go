package main 

import (
	"fmt"
	"io"
	"log"
	"net"
)

func TCPServer() {
	fmt.Println("Basic TCP Server")
	// Listen on TCP port 8000
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	// Close closes the listener.
	// Any blocked Accept operations will be unblocked and return errors.
	defer listener.Close() 

	for {
		// Wait for a connection.
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}
		// Handle connection in a new goroutine.
		// The loop then returns to accepting, so that 
		// multiple connections may be served concurrently.
		go handleConnection(conn)
	}
}	

func handleConnection (conn net.Conn) {
	// Shut down the connection.
	defer conn.Close()
	
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
    if err == io.EOF {
        // Client closed the connection cleanly
        return
    }
    log.Printf("Error reading from client: %v", err)
    return
	}
	// Always slice to the exact number of bytes read
	data := buf[:n]

	if _, err := conn.Write([]byte("Message received\n")); err != nil {
		log.Printf("Error writing to client: %v", err)
	}
}