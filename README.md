# June TV Signaling Server (Go)

A high-performance WebRTC signaling server written in Go, designed to replace the Node.js version for better resource efficiency.

## 🚀 Features

- **WebRTC Signaling**: Handles WebRTC connection establishment
- **User Matching**: Automatic user pairing for video chats
- **Room Management**: Efficient room creation and cleanup
- **WebSocket Support**: Real-time communication
- **Health Monitoring**: Built-in health checks and status endpoints
- **Graceful Shutdown**: Proper cleanup on server termination

## 📋 Requirements

- Go 1.21 or higher
- Make (optional, for using Makefile commands)

## 🛠️ Installation

1. **Navigate to the project directory:**
   ```bash
   cd june-app/signaling-server-go
   ```

2. **Install dependencies:**
   ```bash
   make deps
   # or manually:
   go mod tidy
   go mod download
   ```

## 🏃‍♂️ Running the Server

### Quick Start
```bash
make run
```

### Development Mode (with hot reload)
```bash
make dev
```

### Manual Commands
```bash
# Build only
make build

# Run directly
go run main.go

# Build and run
go build -o june-signaling-server main.go
./june-signaling-server
```

## 🌐 API Endpoints

- **WebSocket**: `ws://localhost:3001/ws`
- **Health Check**: `http://localhost:3001/health`
- **Server Status**: `http://localhost:3001/status`

## 📡 WebSocket Events

### Client to Server
- `register-user`: Register a new user
- `find-match`: Start searching for a match
- `signaling-message`: WebRTC signaling data
- `leave-room`: Leave current room
- `get-stats`: Request server statistics

### Server to Client
- `registration-success`: User registration confirmed
- `search-started`: Match search initiated
- `match-found`: Match found, room created
- `no-match`: No match found after timeout
- `room-error`: Error occurred
- `server-stats`: Server statistics response

## ⚙️ Configuration

The server runs on port 3001 by default. You can change this by setting the `PORT` environment variable:

```bash
export PORT=8080
make run
```

## 🔧 Development

### Project Structure
```
signaling-server-go/
├── main.go          # Main server implementation
├── go.mod           # Go module dependencies
├── Makefile         # Build and run commands
└── README.md        # This file
```

### Adding New Features
1. Add new event handlers in `handleMessage()`
2. Implement the handler function
3. Update the WebSocket event documentation above

### Testing
```bash
make test
```

## 📊 Performance Benefits

Compared to the Node.js version:
- **Lower Memory Usage**: Go's efficient memory management
- **Better CPU Utilization**: Compiled language performance
- **Faster Startup**: No JavaScript engine initialization
- **Smaller Binary**: Single executable file
- **Better Concurrency**: Goroutines for handling multiple connections

## 🚨 Troubleshooting

### Common Issues

1. **Port already in use:**
   ```bash
   # Check what's using the port
   lsof -i :3001
   
   # Kill the process or change port
   export PORT=3002
   make run
   ```

2. **Dependencies not found:**
   ```bash
   make deps
   ```

3. **Build errors:**
   ```bash
   make clean
   make deps
   make build
   ```

### Logs
The server provides detailed logging with emojis for easy identification:
- ✅ Success messages
- ❌ Error messages
- ⚠️ Warning messages
- 📝 Information messages
- 🎉 Match creation
- 🚪 Room operations

## 🔄 Migration from Node.js

To switch from the Node.js version:

1. **Stop the Node.js server**
2. **Update your client code to use the new WebSocket endpoint:**
   ```typescript
   // Old: ws://localhost:3001
   // New: ws://localhost:3001/ws
   ```

3. **Start the Go server:**
   ```bash
   make run
   ```

## 📈 Monitoring

Check server status:
```bash
curl http://localhost:3001/status
```

Health check:
```bash
curl http://localhost:3001/health
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## 📄 License

This project is part of the June TV application suite.
# june-server
