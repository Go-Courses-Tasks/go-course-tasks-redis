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

func testBoard(t *testing.T, client *redis.Client) string {
	t.Helper()
	key := "test:board:" + t.Name()
	t.Cleanup(func() { client.Del(context.Background(), key) })
	return key
}

func TestAddScoreAndTopN(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	board := testBoard(t, client)

	AddScore(ctx, client, board, "Alice", 100)
	AddScore(ctx, client, board, "Bob", 200)
	AddScore(ctx, client, board, "Carol", 150)

	top, err := TopN(ctx, client, board, 3)
	if err != nil {
		t.Fatalf("TopN: %v", err)
	}
	if len(top) != 3 {
		t.Fatalf("TopN вернул %d, хотим 3", len(top))
	}
	// Порядок: Bob(200), Carol(150), Alice(100)
	if top[0].Player != "Bob" || top[0].Score != 200 {
		t.Errorf("1й: got {%s %.0f}, want {Bob 200}", top[0].Player, top[0].Score)
	}
	if top[1].Player != "Carol" {
		t.Errorf("2й: got %s, want Carol", top[1].Player)
	}
	if top[2].Player != "Alice" {
		t.Errorf("3й: got %s, want Alice", top[2].Player)
	}
}

func TestGetRank(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	board := testBoard(t, client)

	AddScore(ctx, client, board, "Alice", 100)
	AddScore(ctx, client, board, "Bob", 200)
	AddScore(ctx, client, board, "Carol", 150)

	rank, err := GetRank(ctx, client, board, "Bob")
	if err != nil {
		t.Fatalf("GetRank: %v", err)
	}
	if rank != 1 {
		t.Errorf("Bob должен быть на 1 месте, got %d", rank)
	}

	rank, _ = GetRank(ctx, client, board, "Alice")
	if rank != 3 {
		t.Errorf("Alice должна быть на 3 месте, got %d", rank)
	}
}

func TestGetRankMissing(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	board := testBoard(t, client)

	rank, err := GetRank(ctx, client, board, "nobody")
	if err != nil {
		t.Fatalf("GetRank для несуществующего игрока: %v", err)
	}
	if rank != -1 {
		t.Errorf("ранг несуществующего игрока = %d, хотим -1", rank)
	}
}

func TestIncrScore(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	board := testBoard(t, client)

	AddScore(ctx, client, board, "Dave", 500)

	newScore, err := IncrScore(ctx, client, board, "Dave", 250)
	if err != nil {
		t.Fatalf("IncrScore: %v", err)
	}
	if newScore != 750 {
		t.Errorf("после IncrScore(250): got %.0f, want 750", newScore)
	}
}

func TestTopNLimit(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	board := testBoard(t, client)

	for i := 0; i < 10; i++ {
		AddScore(ctx, client, board, fmt.Sprintf("player%d", i), float64(i*100))
	}

	top, _ := TopN(ctx, client, board, 3)
	if len(top) != 3 {
		t.Errorf("TopN(3) вернул %d элементов, хотим 3", len(top))
	}
}
