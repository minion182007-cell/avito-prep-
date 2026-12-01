package main

import (
	"bufio"
	"log"
	"net"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	scan := bufio.NewScanner(conn)
	for scan.Scan() {
		log.Println(scan.Text())
		if _, err := conn.Write([]byte(scan.Text() + "\n")); err != nil {
			log.Printf("write connection: %v", err)
			return
		}
	}
	if err := scan.Err(); err != nil {
		log.Printf("read connection: %v", err)
	}
}
func main() {
	srv, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatalf("create server %v", err)
	}
	defer srv.Close()

	for {
		conn, err := srv.Accept()
		if err != nil {
			log.Printf("accept connection: %v", err)
			continue
		}
		go handleConnection(conn)

	}
}
