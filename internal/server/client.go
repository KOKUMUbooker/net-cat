package server

import (
	// "bufio"
	"net"
)

type Client struct {
	name string
	conn net.Conn
}

// TODO:
// Continuously read messages from client connection:
// - Use bufio.NewScanner(conn)
// - Ignore empty messages
// - Create Message struct
// - Append to server history (protected by mutex)
// - Broadcast message to all clients
// - If connection error:
//     - Remove client from server
//     - Broadcast leave message
//     - Close connection
//     - Exit loop

func (c *Client) ReadLoop(s *Server) {
}