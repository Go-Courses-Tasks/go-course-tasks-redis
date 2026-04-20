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

func testUser(t *testing.T, client *redis.Client, id string) string {
	t.Helper()
	t.Cleanup(func() { client.Del(context.Background(), "user:"+id) })
	return id
}

func TestSaveAndGetProfile(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	id := testUser(t, client, "test-save")

	p := UserProfile{Name: "Alice", Email: "alice@example.com", Age: 30}
	if err := SaveProfile(ctx, client, id, p); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}

	got, err := GetProfile(ctx, client, id)
	if err != nil {
		t.Fatalf("GetProfile: %v", err)
	}
	if got.Name != p.Name {
		t.Errorf("Name: got %q, want %q", got.Name, p.Name)
	}
	if got.Email != p.Email {
		t.Errorf("Email: got %q, want %q", got.Email, p.Email)
	}
	if got.Age != p.Age {
		t.Errorf("Age: got %d, want %d", got.Age, p.Age)
	}
}

func TestGetProfileMissing(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()

	got, err := GetProfile(ctx, client, "user-that-does-not-exist")
	if err != nil {
		t.Fatalf("GetProfile для несуществующего пользователя: %v", err)
	}
	if got.Name != "" || got.Email != "" || got.Age != 0 {
		t.Errorf("пустой профиль должен быть нулевым, got %+v", got)
	}
}

func TestUpdateField(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	id := testUser(t, client, "test-update")

	SaveProfile(ctx, client, id, UserProfile{Name: "Bob", Email: "bob@old.com", Age: 25})

	if err := UpdateField(ctx, client, id, "email", "bob@new.com"); err != nil {
		t.Fatalf("UpdateField: %v", err)
	}

	got, _ := GetProfile(ctx, client, id)
	if got.Email != "bob@new.com" {
		t.Errorf("Email после обновления: got %q, want %q", got.Email, "bob@new.com")
	}
	// Остальные поля не должны измениться
	if got.Name != "Bob" {
		t.Errorf("Name изменился: got %q, хотим %q", got.Name, "Bob")
	}
}

func TestDeleteProfile(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	id := testUser(t, client, "test-delete")

	SaveProfile(ctx, client, id, UserProfile{Name: "Carol", Email: "c@c.com", Age: 20})
	if err := DeleteProfile(ctx, client, id); err != nil {
		t.Fatalf("DeleteProfile: %v", err)
	}

	got, _ := GetProfile(ctx, client, id)
	if got.Name != "" {
		t.Errorf("после удаления профиль должен быть пустым, got %+v", got)
	}
}
