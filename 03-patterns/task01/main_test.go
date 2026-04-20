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

func makeDB() (map[string]*User, func(id string) (*User, error), *int) {
	db := map[string]*User{
		"1": {ID: "1", Name: "Alice", Email: "alice@example.com"},
	}
	calls := 0
	fn := func(id string) (*User, error) {
		calls++
		if u, ok := db[id]; ok {
			return u, nil
		}
		return nil, fmt.Errorf("not found: %s", id)
	}
	return db, fn, &calls
}

func TestCacheMissAndHit(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	t.Cleanup(func() { client.Del(ctx, "user:1") })

	_, dbFn, calls := makeDB()
	repo := NewUserRepo(client, dbFn)

	// Первый запрос - промах
	u, err := repo.GetUser(ctx, "1")
	if err != nil {
		t.Fatalf("GetUser (промах): %v", err)
	}
	if u.Name != "Alice" {
		t.Errorf("Name: got %q, want Alice", u.Name)
	}
	if *calls != 1 {
		t.Errorf("после промаха: обращений к БД = %d, хотим 1", *calls)
	}

	// Второй запрос - попадание, БД не вызывается
	u, err = repo.GetUser(ctx, "1")
	if err != nil {
		t.Fatalf("GetUser (попадание): %v", err)
	}
	if u.Name != "Alice" {
		t.Errorf("Name после hit: got %q, want Alice", u.Name)
	}
	if *calls != 1 {
		t.Errorf("после попадания: обращений к БД = %d, хотим 1 (кеш не используется?)", *calls)
	}
}

func TestInvalidation(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	t.Cleanup(func() { client.Del(ctx, "user:1") })

	_, dbFn, calls := makeDB()
	repo := NewUserRepo(client, dbFn)

	repo.GetUser(ctx, "1") // промах → в кеш
	repo.GetUser(ctx, "1") // попадание, calls=1

	repo.InvalidateUser(ctx, "1")

	repo.GetUser(ctx, "1") // должен снова идти в БД
	if *calls != 2 {
		t.Errorf("после InvalidateUser: обращений к БД = %d, хотим 2", *calls)
	}
}

func TestUserNotFound(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	_, dbFn, _ := makeDB()
	repo := NewUserRepo(client, dbFn)

	_, err := repo.GetUser(ctx, "999")
	if err == nil {
		t.Error("GetUser для несуществующего пользователя должен вернуть ошибку")
	}
}
