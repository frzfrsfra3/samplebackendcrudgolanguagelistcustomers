package socket

import (
	"log"
	"net/http"

	socketio "github.com/googollee/go-socket.io"
)

var Server *socketio.Server

func Init() {
	Server = socketio.NewServer(nil)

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

func BroadcastStreamStatus(data interface{}) {
	if Server != nil {
		Server.BroadcastToNamespace("/", "stream.status.changed", data)
	}
}

func Handler() http.Handler {
	return Server
}