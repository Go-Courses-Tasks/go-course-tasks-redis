package main

import (
	"context"
	"os"
	"testing"

	"github.com/redis/go-redis/v9"
)

func testClient(t *testing.T) *redis.Client {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Redis недоступен (%s) - запусти: docker compose up -d redis-master", addr)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func testKey(t *testing.T, client *redis.Client, key string) string {
	t.Helper()
	t.Cleanup(func() { client.Del(context.Background(), key) })
	return key
}

func TestIncrement(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := testKey(t, client, "test:counter:incr")

	n1, err := Increment(ctx, client, key)
	if err != nil {
		t.Fatalf("Increment: %v", err)
	}
	if n1 != 1 {
		t.Errorf("первый Increment = %d, хотим 1", n1)
	}

	n2, _ := Increment(ctx, client, key)
	if n2 != 2 {
		t.Errorf("второй Increment = %d, хотим 2", n2)
	}
}

func TestIncrementBy(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := testKey(t, client, "test:counter:incrby")

	n, err := IncrementBy(ctx, client, key, 5)
	if err != nil {
		t.Fatalf("IncrementBy: %v", err)
	}
	if n != 5 {
		t.Errorf("IncrementBy(5) = %d, хотим 5", n)
	}

	n, _ = IncrementBy(ctx, client, key, 10)
	if n != 15 {
		t.Errorf("IncrementBy(10) = %d, хотим 15", n)
	}
}

func TestDecrement(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := testKey(t, client, "test:counter:decr")

	IncrementBy(ctx, client, key, 3)
	n, err := Decrement(ctx, client, key)
	if err != nil {
		t.Fatalf("Decrement: %v", err)
	}
	if n != 2 {
		t.Errorf("Decrement после 3 = %d, хотим 2", n)
	}
}

func TestGetCounterMissing(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	n, err := GetCounter(ctx, client, "test:counter:missing:xyz")
	if err != nil {
		t.Fatalf("GetCounter для несуществующего ключа: %v (должен возвращать 0, nil)", err)
	}
	if n != 0 {
		t.Errorf("GetCounter для несуществующего ключа = %d, хотим 0", n)
	}
}

func TestResetCounter(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := testKey(t, client, "test:counter:reset")

	IncrementBy(ctx, client, key, 100)
	if err := ResetCounter(ctx, client, key); err != nil {
		t.Fatalf("ResetCounter: %v", err)
	}

	n, _ := GetCounter(ctx, client, key)
	if n != 0 {
		t.Errorf("после ResetCounter = %d, хотим 0", n)
	}
}

func TestAtomicConcurrent(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := testKey(t, client, "test:counter:concurrent")

	const goroutines = 100
	done := make(chan struct{}, goroutines)

	for range goroutines {
		go func() {
			defer func() { done <- struct{}{} }()
			Increment(ctx, client, key)
		}()
	}
	for range goroutines {
		<-done
	}

	n, _ := GetCounter(ctx, client, key)
	if n != goroutines {
		t.Errorf("после %d параллельных Increment = %d, хотим %d", goroutines, n, goroutines)
	}
}
