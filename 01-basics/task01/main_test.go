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

func TestSetGet(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:task01:setget"
	t.Cleanup(func() { client.Del(ctx, key) })

	if err := SetKey(ctx, client, key, "hello", 0); err != nil {
		t.Fatalf("SetKey: %v", err)
	}
	got, err := GetKey(ctx, client, key)
	if err != nil {
		t.Fatalf("GetKey: %v", err)
	}
	if got != "hello" {
		t.Errorf("got %q, want %q", got, "hello")
	}
}

func TestGetMissingKey(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, err := GetKey(ctx, client, "test:task01:definitely:missing")
	if !errors.Is(err, redis.Nil) {
		t.Errorf("ожидали redis.Nil для несуществующего ключа, получили %v", err)
	}
}

func TestDeleteKey(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:task01:delete"

	_ = SetKey(ctx, client, key, "value", 0)
	if err := DeleteKey(ctx, client, key); err != nil {
		t.Fatalf("DeleteKey: %v", err)
	}

	_, err := GetKey(ctx, client, key)
	if !errors.Is(err, redis.Nil) {
		t.Errorf("ключ должен быть удалён, err=%v", err)
	}
}

func TestSetWithTTL(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:task01:ttl"
	t.Cleanup(func() { client.Del(ctx, key) })

	_ = SetKey(ctx, client, key, "expiring", 10*time.Second)
	ttl, err := GetTTL(ctx, client, key)
	if err != nil {
		t.Fatalf("GetTTL: %v", err)
	}
	if ttl <= 0 || ttl > 10*time.Second {
		t.Errorf("TTL должен быть в (0, 10s], получили %v", ttl)
	}
}

func TestTTLMissingKey(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	ttl, err := GetTTL(ctx, client, "test:task01:nokey:xyz")
	if err != nil {
		t.Fatalf("GetTTL: %v", err)
	}
	// Redis возвращает -2 для несуществующего ключа
	// go-redis преобразует в -2 * time.Second
	if ttl != -2*time.Second {
		t.Errorf("TTL несуществующего ключа = %v, хотим -2s", ttl)
	}
}

func TestTTLKeyWithoutExpiry(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:task01:noexpiry"
	t.Cleanup(func() { client.Del(ctx, key) })

	_ = SetKey(ctx, client, key, "forever", 0)
	ttl, err := GetTTL(ctx, client, key)
	if err != nil {
		t.Fatalf("GetTTL: %v", err)
	}
	// Redis возвращает -1 для ключей без TTL → go-redis: -1 * time.Second
	if ttl != -1*time.Second {
		t.Errorf("TTL ключа без expiry = %v, хотим -1s", ttl)
	}
}
