// ============================================================
// Задача: Атомарный счётчик - INCR / INCRBY / DECR / GETSET  🟢 Junior
// ============================================================
//
// Представь: 1000 горутин одновременно увеличивают счётчик просмотров.
// Если делать GET → +1 → SET в несколько шагов, возникает гонка:
//
//   горутина A читает 5
//   горутина B читает 5
//   горутина A пишет 6
//   горутина B пишет 6  ← потеряли одно приращение!
//
// INCR - это одна атомарная операция на стороне Redis (однопоточный).
// Никакой гонки нет по определению.
//
// Команды:
//   INCR key            - атомарно +1, возвращает новое значение
//   INCRBY key delta    - атомарно +delta
//   DECR key            - атомарно -1
//   DECRBY key delta    - атомарно -delta
//   GET key             - просто прочитать текущее значение
//   DEL key             - сбросить счётчик
//
// Реализуй:
//
//   Increment(ctx, client, key string) (int64, error)
//     - INCR: увеличивает на 1, возвращает новое значение
//
//   IncrementBy(ctx, client, key string, delta int64) (int64, error)
//     - INCRBY: увеличивает на delta
//
//   Decrement(ctx, client, key string) (int64, error)
//     - DECR: уменьшает на 1
//
//   GetCounter(ctx, client, key string) (int64, error)
//     - GET с конвертацией в int64
//     - если ключ не существует - возвращай 0, nil (не redis.Nil!)
//
//   ResetCounter(ctx, client, key string) error
//     - DEL: обнуляет счётчик
//
// Запуск Redis:
//   docker compose up -d redis-master
//
// Запуск тестов:
//   go mod tidy && go test -v ./...

package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// TODO: реализуй Increment - INCR key
func Increment(ctx context.Context, client *redis.Client, key string) (int64, error) {
	// Подсказка: client.Incr(ctx, key).Result()
	return 0, nil
}

// TODO: реализуй IncrementBy - INCRBY key delta
func IncrementBy(ctx context.Context, client *redis.Client, key string, delta int64) (int64, error) {
	// Подсказка: client.IncrBy(ctx, key, delta).Result()
	return 0, nil
}

// TODO: реализуй Decrement - DECR key
func Decrement(ctx context.Context, client *redis.Client, key string) (int64, error) {
	// Подсказка: client.Decr(ctx, key).Result()
	return 0, nil
}

// TODO: реализуй GetCounter - GET key с конвертацией в int64
func GetCounter(ctx context.Context, client *redis.Client, key string) (int64, error) {
	// Подсказка: client.Get(ctx, key).Int64()
	// Важно: если ключа нет (redis.Nil), возвращай 0, nil
	// Используй errors.Is(err, redis.Nil) для проверки
	_ = errors.Is // не удаляй этот импорт
	return 0, nil
}

// TODO: реализуй ResetCounter - DEL key
func ResetCounter(ctx context.Context, client *redis.Client, key string) error {
	// Подсказка: client.Del(ctx, key).Err()
	return nil
}

func newClient() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func main() {
	ctx := context.Background()
	client := newClient()
	defer client.Close()

	key := "page:home:views"
	defer client.Del(ctx, key)

	// Симулируем несколько просмотров
	for range 5 {
		n, _ := Increment(ctx, client, key)
		fmt.Printf("просмотр #%d\n", n)
	}
	// 1, 2, 3, 4, 5

	// Добавляем сразу 10 (например, пакетный импорт)
	n, _ := IncrementBy(ctx, client, key, 10)
	fmt.Printf("после IncrementBy(10): %d\n", n) // 15

	// Текущее значение
	v, _ := GetCounter(ctx, client, key)
	fmt.Printf("GetCounter: %d\n", v) // 15

	// Уменьшаем (например, отменили просмотр)
	n, _ = Decrement(ctx, client, key)
	fmt.Printf("после Decrement: %d\n", n) // 14

	// Сброс
	_ = ResetCounter(ctx, client, key)
	v, _ = GetCounter(ctx, client, key)
	fmt.Printf("после ResetCounter: %d\n", v) // 0
}
