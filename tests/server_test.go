package main

import (
	"testing"
	"net"
)

func TestServerStart(t *testing.T) {
    // Test if server starts on default port
    port := "8989"
    go main() // Run server in background
    
    // Try to connect to server
    conn, err := net.Dial("tcp", "localhost:"+port)
    if err != nil {
        t.Errorf("Server not listening on port %s: %v", port, err)
    }
    conn.Close()
}