package main

import (
	"log"
	"net"
)

func main() {
	lst, err := net.Listen("tcp", ":6379")
	if err != nil {
		log.Fatalf("Failed to listen on :6379: %v", err)
	}

	defer lst.Close()

	log.Println("Listening on port :6379")

	for {
		conn, err := lst.Accept()
		if err != nil {
			log.Println("accept error:", err)
			continue
		}
		go handleConn(conn)
	}

}

func handleConn(conn net.Conn) {
	defer conn.Close()
	log.Println("new connection from", conn.RemoteAddr())
}
