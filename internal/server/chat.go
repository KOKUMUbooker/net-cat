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