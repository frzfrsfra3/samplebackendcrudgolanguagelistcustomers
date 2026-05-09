package socket

import (
	"log"
	"net/http"

	socketio "github.com/googollee/go-socket.io"
)

var Server *socketio.Server

func Init() {
	var err error
	Server, err = socketio.NewServer(nil)
	if err != nil {
		log.Fatal("Socket.IO init failed:", err)
	}
	Server.OnConnect("/", func(s socketio.Conn) error {
		log.Println("Socket.IO client connected:", s.ID())
		return nil
	})
	Server.OnError("/", func(s socketio.Conn, e error) {
		log.Println("Socket.IO error:", e)
	})
	Server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		log.Println("Socket.IO client disconnected:", s.ID())
	})
}

// BroadcastStreamStatus sends a 'stream.status.changed' event to all connected clients.
func BroadcastStreamStatus(data interface{}) {
	if Server != nil {
		Server.BroadcastToNamespace("/", "stream.status.changed", data)
	}
}

// Handler returns an HTTP handler for the Socket.IO server.
func Handler() http.Handler {
	return Server
}