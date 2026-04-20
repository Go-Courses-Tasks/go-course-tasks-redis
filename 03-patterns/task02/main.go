// ============================================================
// Задача: Rate Limiter - ограничитель запросов  🟡 Middle
// ============================================================
//
// Задача: не давать одному пользователю делать больше N запросов в окно времени.
// Например: не более 100 запросов в минуту с одного IP.
//
// Алгоритм «фиксированное окно» (Fixed Window Counter):
//
//   1. Ключ: ratelimit:{key}:{window_start}  (например, ratelimit:ip:1000)
//      window_start = текущее время / размер окна
//   2. INCR ключа → получаем текущее число запросов в этом окне
//   3. Если счётчик == 1 (первый запрос в окне) → EXPIRE key window
//   4. Если счётчик <= limit → разрешаем (true)
//   5. Если счётчик > limit  → запрещаем (false)
//
// Пример: лимит 3 запроса в 10 секунд
//   00:00 - запрос 1 → INCR → 1 → разрешить
//   00:02 - запрос 2 → INCR → 2 → разрешить
//   00:05 - запрос 3 → INCR → 3 → разрешить
//   00:07 - запрос 4 → INCR → 4 → ОТКАЗАТЬ
//   00:10 - новое окно → INCR → 1 → разрешить
//
// Недостаток: граничный эффект - в момент смены окна можно сделать 2*limit
// запросов. Решается скользящим окном (Sliding Window), но оно сложнее.
//
// Реализуй:
//
//   type RateLimiter struct { ... }
//
//   func NewRateLimiter(client *redis.Client, limit int, window time.Duration) *RateLimiter
//
//   func (rl *RateLimiter) IsAllowed(ctx context.Context, key string) (bool, error)
//     - возвращает true если запрос разрешён
//     - атомарно увеличивает счётчик и проверяет лимит
//
// Запуск Redis:
//   docker compose up -d redis-master
//
// Запуск тестов:
//   go mod tidy && go test -v ./...

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	client *redis.Client
	limit  int
	window time.Duration
}

func NewRateLimiter(client *redis.Client, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		client: client,
		limit:  limit,
		window: window,
	}
}

// TODO: реализуй IsAllowed - Fixed Window Counter
func (rl *RateLimiter) IsAllowed(ctx context.Context, key string) (bool, error) {
	// Шаг 1: вычисли ключ окна
	// Подсказка: windowKey := fmt.Sprintf("ratelimit:%s:%d", key, time.Now().UnixNano()/int64(rl.window))

	// Шаг 2: INCR windowKey → получи текущий счётчик
	// Подсказка: n, err := rl.client.Incr(ctx, windowKey).Result()

	// Шаг 3: если n == 1 (первый запрос в окне) - установи EXPIRE
	// Подсказка: rl.client.Expire(ctx, windowKey, rl.window)

	// Шаг 4: сравни n с rl.limit
	// n <= rl.limit → true (разрешить)
	// n >  rl.limit → false (отказать)

	return false, nil
}

func newClient() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func main() {
	ctx := context.Background()
	client := newClient()
	defer client.Close()

	// Лимит: 3 запроса в 10 секунд
	rl := NewRateLimiter(client, 3, 10*time.Second)
	ip := "192.168.1.1"

	for i := 1; i <= 5; i++ {
		allowed, err := rl.IsAllowed(ctx, ip)
		if err != nil {
			fmt.Printf("Запрос %d: ошибка %v\n", i, err)
			continue
		}
		status := "✓ разрешён"
		if !allowed {
			status = "✗ отказан"
		}
		fmt.Printf("Запрос %d: %s\n", i, status)
	}
	// Ожидаемый вывод:
	// Запрос 1: ✓ разрешён
	// Запрос 2: ✓ разрешён
	// Запрос 3: ✓ разрешён
	// Запрос 4: ✗ отказан
	// Запрос 5: ✗ отказан
}
