package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func testClient(t *testing.T) *redis.Client {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Redis недоступен (%s) - запусти: docker compose up -d redis-master", addr)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func TestPublishSubscribe(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	channel := "test:pubsub:basic"

	msgs, unsubscribe := Subscribe(ctx, client, channel)
	defer unsubscribe()

	// Ждём установки подписки
	time.Sleep(100 * time.Millisecond)

	want := "hello"
	if err := Publish(ctx, client, channel, want); err != nil {
		t.Fatalf("Publish: %v", err)
	}

	select {
	case got := <-msgs:
		if got != want {
			t.Errorf("получили %q, хотим %q", got, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("таймаут: сообщение не получено за 2 секунды")
	}
}

func TestMultipleMessages(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	channel := "test:pubsub:multi"

	msgs, unsubscribe := Subscribe(ctx, client, channel)
	defer unsubscribe()

	time.Sleep(100 * time.Millisecond)

	sent := []string{"msg1", "msg2", "msg3"}
	for _, m := range sent {
		Publish(ctx, client, channel, m)
	}

	received := make([]string, 0, len(sent))
	timeout := time.After(2 * time.Second)
	for len(received) < len(sent) {
		select {
		case msg := <-msgs:
			received = append(received, msg)
		case <-timeout:
			t.Fatalf("таймаут: получили %d из %d сообщений", len(received), len(sent))
		}
	}

	for i, want := range sent {
		if received[i] != want {
			t.Errorf("[%d]: got %q, want %q", i, received[i], want)
		}
	}
}

func TestNoMessagesWithoutSubscription(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Публикуем без подписчика - ошибки нет
	err := Publish(ctx, client, "test:pubsub:nosub", "event")
	if err != nil {
		t.Errorf("Publish без подписчика не должен возвращать ошибку: %v", err)
	}
}
