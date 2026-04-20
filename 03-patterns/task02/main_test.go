package main

import (
	"context"
	"fmt"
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

func TestAllowedUnderLimit(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	rl := NewRateLimiter(client, 5, 60*time.Second)
	key := fmt.Sprintf("test:rl:%d", time.Now().UnixNano())

	for i := 1; i <= 5; i++ {
		allowed, err := rl.IsAllowed(ctx, key)
		if err != nil {
			t.Fatalf("IsAllowed запрос %d: %v", i, err)
		}
		if !allowed {
			t.Errorf("запрос %d должен быть разрешён (лимит 5)", i)
		}
	}
}

func TestBlockedOverLimit(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	rl := NewRateLimiter(client, 3, 60*time.Second)
	key := fmt.Sprintf("test:rl:block:%d", time.Now().UnixNano())

	// Первые 3 - разрешены
	for i := 1; i <= 3; i++ {
		allowed, _ := rl.IsAllowed(ctx, key)
		if !allowed {
			t.Errorf("запрос %d должен быть разрешён", i)
		}
	}

	// 4-й и 5-й - отказаны
	for i := 4; i <= 5; i++ {
		allowed, err := rl.IsAllowed(ctx, key)
		if err != nil {
			t.Fatalf("IsAllowed запрос %d: %v", i, err)
		}
		if allowed {
			t.Errorf("запрос %d должен быть ОТКАЗАН (превышен лимит 3)", i)
		}
	}
}

func TestWindowExpiry(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	// Маленькое окно для теста
	rl := NewRateLimiter(client, 2, 500*time.Millisecond)
	key := fmt.Sprintf("test:rl:expire:%d", time.Now().UnixNano())

	rl.IsAllowed(ctx, key)
	rl.IsAllowed(ctx, key)

	// 3-й запрос отказан
	allowed, _ := rl.IsAllowed(ctx, key)
	if allowed {
		t.Error("3-й запрос должен быть отказан")
	}

	// Ждём смены окна
	time.Sleep(600 * time.Millisecond)

	// Теперь снова разрешён
	allowed, err := rl.IsAllowed(ctx, key)
	if err != nil {
		t.Fatalf("IsAllowed после сброса: %v", err)
	}
	if !allowed {
		t.Error("после сброса окна запрос должен быть разрешён")
	}
}
