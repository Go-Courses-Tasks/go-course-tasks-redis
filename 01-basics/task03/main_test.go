package main

import (
	"context"
	"os"
	"sync"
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

func TestTryLockAcquire(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:lock:acquire"
	t.Cleanup(func() { client.Del(ctx, key) })

	lock := NewLock(client, key, 5*time.Second)
	ok, err := lock.TryLock(ctx)
	if err != nil {
		t.Fatalf("TryLock: %v", err)
	}
	if !ok {
		t.Error("TryLock должен вернуть true при первом захвате")
	}
	_ = lock.Unlock(ctx)
}

func TestTryLockContention(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:lock:contention"
	t.Cleanup(func() { client.Del(ctx, key) })

	lock1 := NewLock(client, key, 5*time.Second)
	lock2 := NewLock(client, key, 5*time.Second)

	ok1, _ := lock1.TryLock(ctx)
	if !ok1 {
		t.Fatal("lock1 не смог захватить блокировку")
	}

	ok2, err := lock2.TryLock(ctx)
	if err != nil {
		t.Fatalf("lock2.TryLock: %v", err)
	}
	if ok2 {
		t.Error("lock2.TryLock должен вернуть false когда блокировка занята")
	}

	_ = lock1.Unlock(ctx)
}

func TestUnlockReleasesLock(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:lock:release"
	t.Cleanup(func() { client.Del(ctx, key) })

	lock1 := NewLock(client, key, 5*time.Second)
	lock2 := NewLock(client, key, 5*time.Second)

	lock1.TryLock(ctx)
	lock1.Unlock(ctx)

	ok, err := lock2.TryLock(ctx)
	if err != nil {
		t.Fatalf("lock2.TryLock после release: %v", err)
	}
	if !ok {
		t.Error("после Unlock должна быть возможность захватить блокировку снова")
	}
	lock2.Unlock(ctx)
}

func TestUnlockDoesNotReleaseOthersLock(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:lock:foreign"
	t.Cleanup(func() { client.Del(ctx, key) })

	lock1 := NewLock(client, key, 5*time.Second)
	lock2 := NewLock(client, key, 5*time.Second)

	lock1.TryLock(ctx)

	// lock2 пытается снять чужую блокировку - не должно получиться
	lock2.Unlock(ctx)

	// lock1 всё ещё должен владеть ключом
	ok, _ := lock2.TryLock(ctx)
	if ok {
		t.Error("lock2 не должен был снять блокировку lock1")
	}

	lock1.Unlock(ctx)
}

func TestConcurrentLock(t *testing.T) {
	client := testClient(t)
	ctx := context.Background()
	key := "test:lock:concurrent"
	t.Cleanup(func() { client.Del(ctx, key) })

	const goroutines = 20
	acquired := make([]int, 0, goroutines)
	var mu sync.Mutex

	var wg sync.WaitGroup
	for i := range goroutines {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			lock := NewLock(client, key, 500*time.Millisecond)
			ok, _ := lock.TryLock(ctx)
			if ok {
				mu.Lock()
				acquired = append(acquired, id)
				mu.Unlock()
				time.Sleep(10 * time.Millisecond)
				lock.Unlock(ctx)
			}
		}(i)
	}
	wg.Wait()

	// Хотя бы один должен был захватить
	if len(acquired) == 0 {
		t.Error("никто не захватил блокировку")
	}
	t.Logf("из %d горутин блокировку захватили: %v", goroutines, acquired)
}
