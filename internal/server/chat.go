package server

// TODO:
// Add client to server:
// - Lock mutex
// - Add client to clients map
// - Unlock mutex

func (s *Server) AddClient(c *Client) {
}

// TODO:
// Remove client from server:
// - Lock mutex
// - Delete from clients map
// - Unlock mutex

func (s *Server) RemoveClient(name string) {
}

// TODO:
// Broadcast message to all connected clients:
// - Lock mutex (if iterating clients map)
// - Send formatted message to each client connection
// - Do NOT send empty messages
// - Handle write errors (optional: remove broken clients)

func (s *Server) Broadcast(msg Message) {
}

// Broadcast message to all connected clients except the specified one
func (s *Server) BroadcastExcept(msg Message, excluded string) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	if len(msg.Content) == 0 { // Don't broadcast empty messages
		return
	}

	for _, c := range s.Clients {
		if c.name == excluded {
			continue
		}

		c.conn.Write([]byte(msg.FormatMessage()))
	}

	// Add new message to server
	s.Messages = append(s.Messages, msg)
}