package server


func (s *Server) AddClient(c *Client) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.Clients[c.name] = c
}

func (s *Server) RemoveClient(name string) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	delete(s.Clients, name)
}

func (s *Server) BroadcastExcept(msg Message, excluded string) {
	if len(msg.Content) == 0 {
		return
	}

	s.Mu.Lock()
	clients := make([]*Client, 0, len(s.Clients))
	for _, c := range s.Clients {
		if c.name != excluded {
			clients = append(clients, c)
		}
	}
	s.Messages = append(s.Messages, msg)
	s.Mu.Unlock()

	for _, c := range clients {
		c.conn.Write([]byte(msg.FormatMessage()))
	}
}