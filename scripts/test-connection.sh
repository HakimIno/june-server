แ#!/bin/bash

echo "🧪 Testing Socket.IO connection to Go signaling server..."

# Check if server is running
if ! curl -s http://localhost:3001/health > /dev/null; then
    echo "❌ Server is not running. Please start it first:"
    echo "   make run"
    exit 1
fi

echo "✅ Server is running"

# Test health endpoint
echo "🔍 Testing health endpoint..."
HEALTH_RESPONSE=$(curl -s http://localhost:3001/health)
echo "Health response: $HEALTH_RESPONSE"

# Test status endpoint
echo "🔍 Testing status endpoint..."
STATUS_RESPONSE=$(curl -s http://localhost:3001/status)
echo "Status response: $STATUS_RESPONSE"

# Test WebSocket connection (basic)
echo "🔌 Testing WebSocket connection..."
if command -v websocat > /dev/null; then
    echo "Using websocat to test WebSocket..."
    echo '{"type":"ping","data":"test"}' | websocat ws://localhost:3001/ws &
    WEBSOCAT_PID=$!
    sleep 2
    kill $WEBSOCAT_PID 2>/dev/null
    echo "✅ WebSocket test completed"
else
    echo "⚠️  websocat not found. Install it to test WebSocket connections:"
    echo "   # macOS: brew install websocat"
    echo "   # Ubuntu: sudo apt install websocat"
fi

echo ""
echo "🎯 Server endpoints:"
echo "   • Health: http://localhost:3001/health"
echo "   • Status: http://localhost:3001/status"
echo "   • Socket.IO: ws://localhost:3001/socket.io/"
echo "   • WebSocket: ws://localhost:3001/ws"
echo ""
echo "📱 To test with your app, make sure it connects to:"
echo "   ws://localhost:3001/socket.io/"
echo ""
echo "🔍 Check server logs for connection attempts:"
echo "   tail -f /tmp/signaling-server.log"
