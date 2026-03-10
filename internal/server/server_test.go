package server

import (
	"bytes"
	"net"
	"testing"
	"time"
)

// MockConn implements a mock net.Conn for testing
/*type MockConn struct {
	ReadBuffer  *bytes.Buffer
	WriteBuffer *bytes.Buffer
}

func (m *MockConn) Read(b []byte) (n int, err error) {
	return m.ReadBuffer.Read(b)
}

func (m *MockConn) Write(b []byte) (n int, err error) {
	return m.WriteBuffer.Write(b)
}

func (m *MockConn) Close() error {
	return nil
}

func (m *MockConn) LocalAddr() net.Addr {
	return &net.TCPAddr{}
}

func (m *MockConn) RemoteAddr() net.Addr {
	return &net.TCPAddr{}
}

func (m *MockConn) SetDeadline(t time.Time) error {
	return nil
}

func (m *MockConn) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *MockConn) SetWriteDeadline(t time.Time) error {
	return nil
}
*/

func TestServer_HandleConnection(t *testing.T) {
	tests := []struct {
		name           string
		server         *Server
		setupMock      func() net.Conn
		expectClosed   bool
		expectMessage  string
	}{
		{
			name: "Reject connection when max clients reached",
			server: &Server{
				Clients:    make(map[string]*Client),
				MaxClients: 1,
			},
			setupMock: func() net.Conn {
				// Fill the server with one client
				mockConn := &MockConn{
					ReadBuffer:  bytes.NewBuffer([]byte("testuser\n")),
					WriteBuffer: &bytes.Buffer{},
				}
				return mockConn
			},
			expectClosed:  true,
			expectMessage: "Max number of connections(1) reached\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Add a client to reach max capacity
			if tt.name == "Reject connection when max clients reached" {
				existingClient := &Client{
					name: "existing",
					conn: &MockConn{WriteBuffer: &bytes.Buffer{}},
				}
				tt.server.Clients["existing"] = existingClient
			}

			conn := tt.setupMock()
			mockConn := conn.(*MockConn)

			tt.server.HandleConnection(conn)

			// Check if connection was closed (in this mock, we just check if write buffer contains the rejection message)
			if tt.expectClosed {
				if mockConn.WriteBuffer.String() != tt.expectMessage {
					t.Errorf("Expected rejection message %q, got %q", tt.expectMessage, mockConn.WriteBuffer.String())
				}
			}
		})
	}
}
/*


	*/

// func TestServer_GetValidUserName(t *testing.T) {
// 	tests := []struct {
// 		name          string
// 		server        *Server
// 		input         string
// 		expectedName  string
// 		expectError   bool
// 	}{
// 		{
// 			name: "Valid username",
// 			server: &Server{
// 				Clients: make(map[string]*Client),
// 			},
// 			input:        "john\n",
// 			expectedName: "john",
// 			expectError:  false,
// 		},
// 		{
// 			name: "Empty username should keep prompting (simulated with valid input after)",
// 			server: &Server{
// 				Clients: make(map[string]*Client),
// 			},
// 			input:        "\njohn\n",
// 			expectedName: "john",
// 			expectError:  false,
// 		},
// 		{
// 			name: "Duplicate username should reprompt",
// 			server: &Server{
// 				Clients: map[string]*Client{
// 					"john": {},
// 				},
// 			},
// 			input:        "john\njane\n",
// 			expectedName: "jane",
// 			expectError:  false,
// 		},
// 	}

// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			mockConn := &MockConn{
// 				ReadBuffer:  bytes.NewBuffer([]byte(tt.input)),
// 				WriteBuffer: &bytes.Buffer{},
// 			}

// 			name := tt.server.GetValidUserName(mockConn)

// 			if name != tt.expectedName {
// 				t.Errorf("Expected name %q, got %q", tt.expectedName, name)
// 			}
// 		})
// 	}
// }

func TestServer_SendMsgHistoryToNewConn(t *testing.T) {
	server := &Server{
		Messages: []Message{
			{
				Timestamp: time.Now(),
				Username:  "user1",
				Content:   "Hello",
			},
			{
				Timestamp: time.Now(),
				Username:  "user2",
				Content:   "Hi there",
			},
		},
	}

	mockConn := &MockConn{
		ReadBuffer:  &bytes.Buffer{},
		WriteBuffer: &bytes.Buffer{},
	}

	server.SendMsgHistoryToNewConn(mockConn)

	// Check if messages were written to the connection
	if mockConn.WriteBuffer.Len() == 0 {
		t.Error("Message history was not sent to new connection")
	}
}

func TestServer_ConcurrentAccess(t *testing.T) {
	server := &Server{
		Clients: make(map[string]*Client),
	}

	// Test concurrent client additions
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			client := &Client{
				name: string(rune('A' + id)),
				conn: &MockConn{WriteBuffer: &bytes.Buffer{}},
			}
			server.AddClient(client)
			done <- true
		}(i)
	}

	// Wait for all goroutines to finish
	for i := 0; i < 10; i++ {
		<-done
	}

	server.Mu.Lock()
	if len(server.Clients) != 10 {
		t.Errorf("Expected 10 clients after concurrent additions, got %d", len(server.Clients))
	}
	server.Mu.Unlock()
}