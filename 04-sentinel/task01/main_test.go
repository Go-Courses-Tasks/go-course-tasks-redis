package main

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

var sentinelAddrs = []string{"localhost:26379", "localhost:26380", "localhost:26381"}

func testSentinelClient(t *testing.T) *redis.Client {
	t.Helper()
	if os.Getenv("SENTINEL_ADDRS") != "" {
		// можно переопределить через env: SENTINEL_ADDRS="s1:26379,s2:26379"
	}
	client := NewSentinelClient("mymaster", sentinelAddrs)
	if client == nil {
		t.Skip("NewSentinelClient вернул nil - реализуй функцию")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Sentinel стек недоступен - запусти: docker compose up -d\nОшибка: %v", err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func TestNewSentinelClient(t *testing.T) {
	client := testSentinelClient(t)
	ctx := context.Background()

	if err := client.Ping(ctx).Err(); err != nil {
		t.Fatalf("Ping через Sentinel: %v", err)
	}
}

func TestSetGetViaSentinel(t *testing.T) {
	client := testSentinelClient(t)
	ctx := context.Background()
	key := "test:sentinel:setget"
	t.Cleanup(func() { client.Del(ctx, key) })

	if err := SetKey(ctx, client, key, "sentinel-value", 30*time.Second); err != nil {
		t.Fatalf("SetKey: %v", err)
	}

	got, err := GetKey(ctx, client, key)
	if err != nil {
		t.Fatalf("GetKey: %v", err)
	}
	if got != "sentinel-value" {
		t.Errorf("got %q, want %q", got, "sentinel-value")
	}
}

func TestGetMasterAddr(t *testing.T) {
	ctx := context.Background()

	addr, err := GetMasterAddr(ctx, sentinelAddrs[0], "mymaster")
	if err != nil {
		t.Skipf("Sentinel недоступен (%s): %v - запусти: docker compose up -d", sentinelAddrs[0], err)
	}

	if addr == "" {
		t.Error("GetMasterAddr вернул пустую строку")
	}
	t.Logf("Текущий мастер: %s", addr)
}

func TestSentinelTransparency(t *testing.T) {
	// Тест демонстрирует: клиент работает так же как с обычным Redis
	// Sentinel прозрачен для прикладного кода
	client := testSentinelClient(t)
	ctx := context.Background()

	keys := []string{"test:sentinel:a", "test:sentinel:b", "test:sentinel:c"}
	t.Cleanup(func() { client.Del(ctx, keys...) })

	for _, k := range keys {
		if err := SetKey(ctx, client, k, "v:"+k, 0); err != nil {
			t.Fatalf("SetKey(%s): %v", k, err)
		}
	}

	for _, k := range keys {
		got, err := GetKey(ctx, client, k)
		if err != nil {
			t.Fatalf("GetKey(%s): %v", k, err)
		}
		want := "v:" + k
		if got != want {
			t.Errorf("key %s: got %q, want %q", k, got, want)
		}
	}
}
