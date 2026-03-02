package server

import (
	"fmt"
	"net"
	"sync"
)

type Server struct {
	Clients    map[string]*Client
	Messages   []Message
	Mu         sync.Mutex
	MaxClients int
}

func (s *Server) Start(port string) error {
	listener, err:= net.Listen("tcp", ":"+port)

	if err != nil {
		return err
	}

	fmt.Println("Listening on the port :",port)
	for {
		conn, _ := listener.Accept()
		go s.HandleConnection(conn)
	}
}

// TODO:
// Handle new incoming connection:
// - If maxClients reached → reject connection.
// - Send welcome message + ASCII logo.
// - Prompt for name.
// - Read name from connection.
// - Validate non-empty & unique name.
// - Create Client instance.
// - Add client to server (via AddClient).
// - Send previous message history to new client.
// - Broadcast join message to other clients.
// - Start client's ReadLoop in goroutine.
// - Handle client disconnection properly.

func (s *Server) HandleConnection(conn net.Conn) {
}