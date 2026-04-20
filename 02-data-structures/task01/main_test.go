package main

import (
	"context"
	"errors"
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

func testQueue(t *testing.T, client *redis.Client) string {
	t.Helper()
	key := "test:queue:" + t.Name()
	t.Cleanup(func() { client.Del(context.Background(), key) })
	return key
}

func TestEnqueueDequeue(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	q := testQueue(t, client)

	jobs := []string{"job1", "job2", "job3"}
	for _, j := range jobs {
		if err := Enqueue(ctx, client, q, j); err != nil {
			t.Fatalf("Enqueue(%q): %v", j, err)
		}
	}

	// FIFO: первый добавленный - первый обработанный
	for _, want := range jobs {
		got, err := Dequeue(ctx, client, q)
		if err != nil {
			t.Fatalf("Dequeue: %v", err)
		}
		if got != want {
			t.Errorf("Dequeue = %q, хотим %q", got, want)
		}
	}
}

func TestDequeueEmpty(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	q := testQueue(t, client)

	_, err := Dequeue(ctx, client, q)
	if !errors.Is(err, redis.Nil) {
		t.Errorf("Dequeue из пустой очереди: хотим redis.Nil, получили %v", err)
	}
}

func TestQueueLen(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	q := testQueue(t, client)

	n, _ := QueueLen(ctx, client, q)
	if n != 0 {
		t.Errorf("пустая очередь: len=%d, хотим 0", n)
	}

	Enqueue(ctx, client, q, "a")
	Enqueue(ctx, client, q, "b")

	n, _ = QueueLen(ctx, client, q)
	if n != 2 {
		t.Errorf("после 2 Enqueue: len=%d, хотим 2", n)
	}
}

func TestPeek(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	q := testQueue(t, client)

	Enqueue(ctx, client, q, "x")
	Enqueue(ctx, client, q, "y")

	items, err := Peek(ctx, client, q)
	if err != nil {
		t.Fatalf("Peek: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("Peek вернул %d элементов, хотим 2", len(items))
	}

	// После Peek очередь не должна измениться
	n, _ := QueueLen(ctx, client, q)
	if n != 2 {
		t.Errorf("после Peek длина = %d, хотим 2 (Peek не должен удалять)", n)
	}
}
