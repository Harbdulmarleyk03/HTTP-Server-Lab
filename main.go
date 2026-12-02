package main 

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"time"
)

const addr = ":8000"

func main() {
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
	
	// Enable TCP keep-alive probes.
	// The operating system periodically checks whether the remote
	// TCP peer is still reachable.
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		tcpConn.SetKeepAlive(true)
		
		// Set the interval between TCP keep-alive probes to 30 seconds.
		tcpConn.SetKeepAlivePeriod(30 * time.Second)
	}

	buf := make([]byte, 1024)

	// Keep reading from the same TCP connection until an error occurs
	// or the client closes the connection.
	for {

	// Set a 60-second read deadline.
    // Refresh it on every iteration so each new read gets its own timeout.
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		n, err := conn.Read(buf)
		if err != nil {
    		if err == io.EOF {
        		// Client closed the connection cleanly
        		return
    		}
			if errors.Is(err, net.ErrClosed) {
	        log.Println("Connection closed")
    	    return
    		}
    		log.Printf("Error reading from client: %v", err)
    		return
		}
		// Always slice to the exact number of bytes read
		data := buf[:n]
		response := fmt.Sprintf("Message received: %s\n", data)
		if _, err := conn.Write([]byte(response)); err != nil {
			log.Printf("Error writing to client: %v", err)
			return
		}
	}
}
	