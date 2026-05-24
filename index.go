package main

import (
	"io"
	"log"
	"net"
)

const (
    CONN_HOST = "localhost"
    CONN_PORT = "7"
    CONN_TYPE = "tcp"
)

func main() {
    // Listen for incoming connections.
    listener, err := net.Listen(CONN_TYPE, CONN_HOST+":"+CONN_PORT)
    if err != nil {
        log.Fatal("Error listening:", err.Error())
    }

    // Close the listener when the application closes.
    defer listener.Close()

    log.Println("Listening on " + CONN_HOST + ":" + CONN_PORT)

    // Listen for an incoming connection.
    for {
        conn, err := listener.Accept()
        if err != nil {
            log.Println("Error accepting: ", err.Error())
            continue
        }
        // Handle connections
        go handleConnection(conn)
    }
}

// Handles incoming connections.
func handleConnection(conn net.Conn) {
    defer conn.Close()
    log.Println("Client connected:", conn.RemoteAddr().String())
    buf := make([]byte, 1024)

    // Read the incoming connection into the buffer.
    for {
        len, err := conn.Read(buf)
        if(len > 0) {
            log.Println("Received message:", string(buf[:len]))
            _, err = conn.Write(buf[:len])
            if err != nil {
                log.Println("Error writing:", err.Error())
                return
            }
        }
        if err != nil {
            if err != io.EOF {
                log.Println("Error Reading:", err.Error())
            }
            return
        }
    }   
}