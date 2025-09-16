package chat

import (
	"context"
	"log"

	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/db"
)

func SubscribeRedis(hub *Hub) {
	subscriber := db.RDB.Subscribe(context.Background(), "chat_channel")
	ch := subscriber.Channel()

	go func() {
		for msg := range ch {
			hub.Broadcast <- []byte(msg.Payload)
		}
	}()
	log.Println("✅ Subscribed to Redis chat_channel")
}
