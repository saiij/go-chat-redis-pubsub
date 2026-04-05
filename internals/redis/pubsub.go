package redis

import (
	"context"
	"log"

	"github.com/redis/go-redis/v9"
	"saijj.redispubsubchat/internals/ws"
)

type RedisPubSub struct {
	client *redis.Client
	hub    *ws.Hub
}

var channel string = "chat"

func NewRedisPubSub(addr string, hub *ws.Hub) *RedisPubSub {
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &RedisPubSub{
		client: client,
		hub:    hub,
	}
}

func (r *RedisPubSub) Publish(msg []byte) error {
	return r.client.Publish(context.Background(), channel, msg).Err()
}

func (r *RedisPubSub) Subscribe(ctx context.Context) {
	sub := r.client.Subscribe(ctx, channel)
	defer sub.Close()

	ch := sub.Channel()
	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return
			}
			r.hub.Broadcast([]byte(msg.Payload))
		case <-ctx.Done():
			log.Println("redis subscriber: context cancelled")
			return
		}
	}
}
