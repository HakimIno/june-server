package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// UserInfo represents a connected user
type UserInfo struct {
	UserID      string                 `json:"userId"`
	Preferences map[string]interface{} `json:"preferences"`
	SocketID    string                 `json:"socketId"`
	ConnectedAt time.Time              `json:"connectedAt"`
}

// Room represents a video chat room
type Room struct {
	User1     string    `json:"user1"`
	User2     string    `json:"user2"`
	CreatedAt time.Time `json:"createdAt"`
}

// SocketIOConnection represents a Socket.IO connection
type SocketIOConnection struct {
	ID       string
	Conn     *websocket.Conn
	UserInfo *UserInfo
}

// Server represents the signaling server
type Server struct {
	activeUsers  map[string]*UserInfo
	waitingUsers map[string]bool
	activeRooms  map[string]*Room
	connections  map[string]*SocketIOConnection
	upgrader     websocket.Upgrader
	mu           sync.RWMutex
}

// NewServer creates a new signaling server
func NewServer() *Server {
	return &Server{
		activeUsers:  make(map[string]*UserInfo),
		waitingUsers: make(map[string]bool),
		activeRooms:  make(map[string]*Room),
		connections:  make(map[string]*SocketIOConnection),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for development
			},
		},
	}
}

// handleSocketIO handles Socket.IO connections
func (s *Server) handleSocketIO(c *gin.Context) {
	conn, err := s.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	socketID := uuid.New().String()
	log.Printf("✅ User connected: %s", socketID)

	// Send Socket.IO connection confirmation
	s.sendSocketIOMessage(conn, "connect", map[string]interface{}{
		"sid": socketID,
	})

	// Handle messages
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Printf("❌ User disconnected: %s", socketID)
			s.handleDisconnect(socketID)
			break
		}

		// Parse Socket.IO message
		var msg map[string]interface{}
		if err := json.Unmarshal(message, &msg); err != nil {
			// Try to parse as raw message
			if len(message) > 0 {
				// Handle raw message format
				s.handleRawMessage(socketID, conn, message)
			}
			continue
		}

		s.handleSocketIOMessage(socketID, conn, msg)
	}
}

// handleRawMessage handles raw WebSocket messages
func (s *Server) handleRawMessage(socketID string, conn *websocket.Conn, message []byte) {
	// Try to parse as JSON
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("Failed to parse message: %v", err)
		return
	}

	s.handleSocketIOMessage(socketID, conn, msg)
}

// handleSocketIOMessage processes Socket.IO messages
func (s *Server) handleSocketIOMessage(socketID string, conn *websocket.Conn, msg map[string]interface{}) {
	// Try to get event type from different possible fields
	eventType, ok := msg["type"].(string)
	if !ok {
		// Try to get event from different fields
		if event, ok := msg["event"].(string); ok {
			eventType = event
		} else if event, ok := msg["name"].(string); ok {
			eventType = event
		}
	}

	if eventType == "" {
		log.Printf("No event type found in message: %v", msg)
		return
	}

	log.Printf("📨 Processing message type: %s from %s", eventType, socketID)

	switch eventType {
	case "register-user":
		s.handleRegisterUser(socketID, conn, msg)
	case "find-match":
		s.handleFindMatch(socketID, conn, msg)
	case "signaling-message":
		s.handleSignalingMessage(socketID, conn, msg)
	case "leave-room":
		s.handleLeaveRoom(socketID, conn, msg)
	case "get-stats":
		s.handleGetStats(socketID, conn)
	case "offer":
		s.handleOffer(socketID, conn, msg)
	case "answer":
		s.handleAnswer(socketID, conn, msg)
	case "ice-candidate":
		s.handleIceCandidate(socketID, conn, msg)
	default:
		log.Printf("⚠️ Unknown event type: %s", eventType)
	}
}

// handleRegisterUser handles user registration
func (s *Server) handleRegisterUser(socketID string, conn *websocket.Conn, msg map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("🔍 Processing register-user message: %v", msg)

	// Try to get user data from different possible locations
	var userData map[string]interface{}

	// Check if data is directly in the message
	if data, ok := msg["data"].(map[string]interface{}); ok {
		if userSession, ok := data["userSession"].(map[string]interface{}); ok {
			userData = userSession
		} else {
			userData = data
		}
	} else if userSession, ok := msg["userSession"].(map[string]interface{}); ok {
		userData = userSession
	}

	if userData == nil {
		log.Printf("❌ No user data found in register-user message: %v", msg)
		s.sendSocketIOMessage(conn, "room-error", map[string]interface{}{
			"message": "Invalid user data format",
		})
		return
	}

	userID, _ := userData["userId"].(string)
	if userID == "" {
		userID = socketID // Fallback to socket ID if no user ID provided
	}

	preferences, _ := userData["preferences"].(map[string]interface{})

	user := &UserInfo{
		UserID:      userID,
		Preferences: preferences,
		SocketID:    socketID,
		ConnectedAt: time.Now(),
	}

	s.activeUsers[socketID] = user

	// Store connection
	s.connections[socketID] = &SocketIOConnection{
		ID:       socketID,
		Conn:     conn,
		UserInfo: user,
	}

	response := map[string]interface{}{
		"socketId": socketID,
		"message":  "User registered successfully",
		"userId":   userID,
	}

	s.sendSocketIOMessage(conn, "registration-success", response)
	log.Printf("✅ User registered successfully: %s (ID: %s)", socketID, userID)
}

// handleFindMatch handles match finding logic
func (s *Server) handleFindMatch(socketID string, conn *websocket.Conn, msg map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("🔍 Processing find-match message from: %s", socketID)

	_, exists := s.activeUsers[socketID]
	if !exists {
		log.Printf("❌ User %s not registered, cannot find match", socketID)
		s.sendSocketIOMessage(conn, "room-error", map[string]interface{}{
			"message": "User not registered",
		})
		return
	}

	// Check if user is already in a room
	for roomID, room := range s.activeRooms {
		if room.User1 == socketID || room.User2 == socketID {
			log.Printf("⚠️ User %s already in room %s, ignoring find-match", socketID, roomID)
			return
		}
	}

	// Check if user is already waiting
	if s.waitingUsers[socketID] {
		log.Printf("⚠️ User %s already waiting, ignoring find-match", socketID)
		return
	}

	// Get preferences from message (for future use)
	_ = func() map[string]interface{} {
		if data, ok := msg["data"].(map[string]interface{}); ok {
			if prefs, ok := data["preferences"].(map[string]interface{}); ok {
				return prefs
			}
		}
		return nil
	}()

	// Find waiting user
	var waitingUser string
	for id := range s.waitingUsers {
		if id != socketID {
			waitingUser = id
			break
		}
	}

	if waitingUser != "" {
		// Match found! Create room
		roomID := uuid.New().String()
		user1 := s.activeUsers[waitingUser]
		user2 := s.activeUsers[socketID]

		// Remove from waiting list
		delete(s.waitingUsers, waitingUser)

		// Create room
		s.activeRooms[roomID] = &Room{
			User1:     user1.SocketID,
			User2:     user2.SocketID,
			CreatedAt: time.Now(),
		}

		// Notify both users
		matchData := map[string]interface{}{
			"roomId": roomID,
			"peerId": waitingUser,
			"partner": map[string]interface{}{
				"userId":      user1.UserID,
				"preferences": user1.Preferences,
			},
		}

		s.sendSocketIOMessage(conn, "match-found", matchData)

		// Send to waiting user
		if waitingConn, exists := s.connections[waitingUser]; exists {
			waitingMatchData := map[string]interface{}{
				"roomId": roomID,
				"peerId": socketID,
				"partner": map[string]interface{}{
					"userId":      user2.UserID,
					"preferences": user2.Preferences,
				},
			}
			s.sendSocketIOMessage(waitingConn.Conn, "match-found", waitingMatchData)
		}

		log.Printf("🎉 Match created! Room: %s, Users: %s <-> %s", roomID, waitingUser, socketID)
	} else {
		// Add to waiting list
		s.waitingUsers[socketID] = true
		log.Printf("⏳ User %s added to waiting list. Total waiting: %d", socketID, len(s.waitingUsers))

		s.sendSocketIOMessage(conn, "search-started", map[string]interface{}{
			"message":     "Searching for match...",
			"isSearching": true,
		})

		// Simulate timeout after 30 seconds
		go func() {
			time.Sleep(30 * time.Second)
			s.mu.Lock()
			defer s.mu.Unlock()
			if s.waitingUsers[socketID] {
				s.sendSocketIOMessage(conn, "no-match", map[string]interface{}{
					"message": "No match found, continuing search...",
				})
			}
		}()
	}
}

// handleOffer handles WebRTC offer
func (s *Server) handleOffer(socketID string, conn *websocket.Conn, msg map[string]interface{}) {
	log.Printf("📤 Processing offer from: %s", socketID)

	// Extract offer data from the new message format
	var offerData map[string]interface{}
	if data, ok := msg["data"].(map[string]interface{}); ok {
		offerData = data
	} else {
		offerData = msg
	}

	log.Printf("📤 Offer data: %v", offerData)
	s.forwardSignalingMessage(socketID, "offer", offerData)
}

// handleAnswer handles WebRTC answer
func (s *Server) handleAnswer(socketID string, conn *websocket.Conn, msg map[string]interface{}) {
	log.Printf("📤 Processing answer from: %s", socketID)

	// Extract answer data from the new message format
	var answerData map[string]interface{}
	if data, ok := msg["data"].(map[string]interface{}); ok {
		answerData = data
	} else {
		answerData = msg
	}

	log.Printf("📤 Answer data: %v", answerData)
	s.forwardSignalingMessage(socketID, "answer", answerData)
}

// handleIceCandidate handles WebRTC ICE candidate
func (s *Server) handleIceCandidate(socketID string, conn *websocket.Conn, msg map[string]interface{}) {
	log.Printf("📤 Processing ICE candidate from: %s", socketID)

	// Extract ICE candidate data from the new message format
	var candidateData map[string]interface{}
	if data, ok := msg["data"].(map[string]interface{}); ok {
		candidateData = data
	} else {
		candidateData = msg
	}

	log.Printf("📤 ICE candidate data: %v", candidateData)
	s.forwardSignalingMessage(socketID, "ice-candidate", candidateData)
}

// forwardSignalingMessage forwards WebRTC signaling messages
func (s *Server) forwardSignalingMessage(socketID string, eventType string, msg map[string]interface{}) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Find the room this user is in
	var targetUser string
	var roomID string
	for rid, room := range s.activeRooms {
		if room.User1 == socketID {
			targetUser = room.User2
			roomID = rid
			break
		} else if room.User2 == socketID {
			targetUser = room.User1
			roomID = rid
			break
		}
	}

	if targetUser != "" {
		// Forward message to the other user
		if targetConn, exists := s.connections[targetUser]; exists {
			forwardedMessage := map[string]interface{}{
				"from":   socketID,
				"roomId": roomID,
			}

			// Merge the original data
			for k, v := range msg {
				if k != "from" && k != "roomId" {
					forwardedMessage[k] = v
				}
			}

			log.Printf("📤 Forwarding %s from %s to %s in room %s", eventType, socketID, targetUser, roomID)
			s.sendSocketIOMessage(targetConn.Conn, eventType, forwardedMessage)
		} else {
			log.Printf("❌ Target user %s not found for %s", targetUser, eventType)
		}
	} else {
		log.Printf("⚠️ User %s not in any room, cannot forward %s", socketID, eventType)
	}
}

// handleSignalingMessage handles WebRTC signaling
func (s *Server) handleSignalingMessage(socketID string, conn *websocket.Conn, msg map[string]interface{}) {
	s.forwardSignalingMessage(socketID, "signaling-message", msg)
}

// handleLeaveRoom handles room leaving
func (s *Server) handleLeaveRoom(socketID string, conn *websocket.Conn, msg map[string]interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	roomID, _ := msg["roomId"].(string)
	log.Printf("🚪 User %s leaving room: %s", socketID, roomID)

	_, exists := s.activeRooms[roomID]
	if exists {
		// Remove room
		delete(s.activeRooms, roomID)
		log.Printf("🗑️ Room %s destroyed", roomID)
	}
}

// handleDisconnect handles user disconnection
func (s *Server) handleDisconnect(socketID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("❌ User disconnected: %s", socketID)

	// Remove from waiting list
	delete(s.waitingUsers, socketID)

	// Find and clean up any active rooms
	for roomID, room := range s.activeRooms {
		if room.User1 == socketID || room.User2 == socketID {
			// Clean up room
			delete(s.activeRooms, roomID)
			log.Printf("🧹 Cleaned up room %s due to user disconnect", roomID)
			break
		}
	}

	// Remove user from active users and connections
	delete(s.activeUsers, socketID)
	delete(s.connections, socketID)

	log.Printf("📊 Stats - Active users: %d, Waiting: %d, Rooms: %d",
		len(s.activeUsers), len(s.waitingUsers), len(s.activeRooms))
}

// handleGetStats sends server statistics
func (s *Server) handleGetStats(socketID string, conn *websocket.Conn) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	stats := map[string]interface{}{
		"activeUsers":  len(s.activeUsers),
		"waitingUsers": len(s.waitingUsers),
		"activeRooms":  len(s.activeRooms),
		"timestamp":    time.Now().Format(time.RFC3339),
	}

	s.sendSocketIOMessage(conn, "server-stats", stats)
}

// sendSocketIOMessage sends a Socket.IO formatted message
func (s *Server) sendSocketIOMessage(conn *websocket.Conn, eventType string, data interface{}) {
	message := map[string]interface{}{
		"type": eventType,
		"data": data,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal message: %v", err)
		return
	}

	if err := conn.WriteMessage(websocket.TextMessage, jsonData); err != nil {
		log.Printf("Failed to send message: %v", err)
	}
}

// healthCheck handles health check endpoint
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// statusEndpoint handles server status endpoint
func (s *Server) statusEndpoint(c *gin.Context) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"activeUsers":  len(s.activeUsers),
		"waitingUsers": len(s.waitingUsers),
		"activeRooms":  len(s.activeRooms),
		"uptime":       time.Since(time.Now()).String(),
		"timestamp":    time.Now().Format(time.RFC3339),
	})
}

func main() {
	log.Println("🚀 OmeTV Signaling Server Starting...")

	server := NewServer()

	// Set Gin to release mode for production
	gin.SetMode(gin.ReleaseMode)

	router := gin.Default()

	// Configure CORS
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization"}
	router.Use(cors.New(config))

	// Health check endpoint
	router.GET("/health", server.healthCheck)

	// Status endpoint
	router.GET("/status", server.statusEndpoint)

	// Socket.IO endpoint (compatible with client)
	router.GET("/socket.io/", server.handleSocketIO)
	router.GET("/socket.io", server.handleSocketIO)

	// Legacy WebSocket endpoint
	router.GET("/ws", server.handleSocketIO)

	port := "3001"
	if envPort := getEnv("PORT", ""); envPort != "" {
		port = envPort
	}

	log.Printf("🎯 Signaling server running on port %s", port)
	log.Printf("📊 Status endpoint: http://localhost:%s/status", port)
	log.Printf("💓 Health check: http://localhost:%s/health", port)
	log.Printf("🔌 Socket.IO endpoint: ws://localhost:%s/socket.io/", port)
	log.Printf("🔌 WebSocket endpoint: ws://localhost:%s/ws", port)
	log.Println("🎮 Ready for WebRTC connections!")

	// Create HTTP server
	httpServer := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Graceful shutdown
	go func() {
		<-context.Background().Done()
		log.Println("🛑 Shutting down gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(ctx); err != nil {
			log.Printf("Server shutdown error: %v", err)
		}
	}()

	// Start server
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed to start: %v", err)
	}
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
