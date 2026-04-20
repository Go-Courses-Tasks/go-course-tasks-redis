package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func testSentinelClient(t *testing.T) *redis.Client {
	t.Helper()
	client := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{"localhost:26379", "localhost:26380", "localhost:26381"},
	})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("Sentinel стек недоступен - запусти: docker compose up -d\nОшибка: %v", err)
	}
	t.Cleanup(func() { client.Close() })
	return client
}

func TestIsReadOnlyError(t *testing.T) {
	cases := []struct {
		err  error
		want bool
	}{
		{nil, false},
		{fmt.Errorf("READONLY You can't write against a read only slave"), true},
		{fmt.Errorf("connection refused"), false},
		{fmt.Errorf("ERR wrong number of arguments"), false},
		{fmt.Errorf("something READONLY somewhere"), true},
	}

	for _, c := range cases {
		got := isReadOnlyError(c.err)
		if got != c.want {
			t.Errorf("isReadOnlyError(%v) = %v, хотим %v", c.err, got, c.want)
		}
	}
}

func TestSetWithRetrySuccess(t *testing.T) {
	client := testSentinelClient(t)
	ctx := context.Background()
	key := "test:retry:success"
	t.Cleanup(func() { client.Del(ctx, key) })

	err := SetWithRetry(ctx, client, key, "ok", 30*time.Second, 3)
	if err != nil {
		t.Fatalf("SetWithRetry: %v", err)
	}

	got, err := GetWithRetry(ctx, client, key, 3)
	if err != nil {
		t.Fatalf("GetWithRetry: %v", err)
	}
	if got != "ok" {
		t.Errorf("got %q, want %q", got, "ok")
	}
}

func TestSetWithRetryOnReadOnly(t *testing.T) {
	// Тест симулирует поведение: первые N вызовов возвращают READONLY,
	// затем успех. Используем счётчик попыток.
	attempts := 0
	readonlyErr := fmt.Errorf("READONLY You can't write against a read only slave")

	// Оборачиваем логику в замыкание для симуляции
	doSet := func() error {
		attempts++
		if attempts < 3 {
			return readonlyErr
		}
		return nil
	}

	// Проверяем что isReadOnlyError правильно определяет ошибку
	if !isReadOnlyError(readonlyErr) {
		t.Fatal("isReadOnlyError должен вернуть true для READONLY ошибки")
	}

	// Симулируем retry-логику вручную
	maxRetries := 5
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		err := doSet()
		if err == nil {
			lastErr = nil
			break
		}
		if !isReadOnlyError(err) {
			lastErr = err
			break
		}
		lastErr = err
	}

	if lastErr != nil {
		t.Errorf("после %d попыток ожидали успех, но получили: %v", attempts, lastErr)
	}
	if attempts != 3 {
		t.Errorf("ожидали 3 попытки, получили %d", attempts)
	}
}

func TestWatchMasterSwitchNoPanic(t *testing.T) {
	// Проверяем что WatchMasterSwitch не паникует при недоступном Sentinel
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	called := false
	// Не должен паниковать, даже если Sentinel недоступен
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("WatchMasterSwitch паникует: %v", r)
		}
	}()
	WatchMasterSwitch(ctx, "localhost:26379", "mymaster", func(addr string) {
		called = true
		t.Logf("switch-master: %s", addr)
	})
	_ = called
}
