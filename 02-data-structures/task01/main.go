// ============================================================
// Задача: List - очередь задач на Redis  🟢 Junior
// ============================================================
//
// Redis List - это двусвязный список строк.
// Операции с обоих концов за O(1) - идеально для очередей.
//
// Команды:
//   LPUSH key value [value ...]  - добавить в начало (Left Push)
//   RPUSH key value [value ...]  - добавить в конец (Right Push)
//   RPOP  key                    - извлечь из конца (Right Pop)
//   LPOP  key                    - извлечь из начала
//   BRPOP key timeout            - блокирующий RPOP (ждёт появления элемента)
//   LLEN  key                    - длина списка
//   LRANGE key start stop        - диапазон элементов (0 -1 = весь список)
//
// Паттерн очереди (FIFO):
//   Producer: LPUSH queue "job"   ← добавляет слева
//   Consumer: RPOP queue          ← берёт справа
//   Порядок: первый добавленный - первый обработанный
//
// Реализуй:
//
//   Enqueue(ctx, client, queue, job string) error
//     - добавляет задачу в очередь (LPUSH)
//
//   Dequeue(ctx, client, queue string) (string, error)
//     - извлекает задачу из очереди (RPOP)
//     - если очередь пуста - возвращает "", redis.Nil
//
//   QueueLen(ctx, client, queue string) (int64, error)
//     - возвращает длину очереди (LLEN)
//
//   Peek(ctx, client, queue string) ([]string, error)
//     - возвращает все задачи БЕЗ удаления (LRANGE 0 -1)
//     - полезно для отладки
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

// TODO: реализуй Enqueue - LPUSH queue job
func Enqueue(ctx context.Context, client *redis.Client, queue, job string) error {
	// Подсказка: client.LPush(ctx, queue, job).Err()
	return nil
}

// TODO: реализуй Dequeue - RPOP queue
func Dequeue(ctx context.Context, client *redis.Client, queue string) (string, error) {
	// Подсказка: client.RPop(ctx, queue).Result()
	// Если очередь пуста, Redis вернёт nil → go-redis вернёт redis.Nil
	// Возвращай "", redis.Nil - это нормальная ситуация (очередь пуста), не ошибка
	_ = errors.Is // не удаляй этот импорт
	return "", nil
}

// TODO: реализуй QueueLen - LLEN queue
func QueueLen(ctx context.Context, client *redis.Client, queue string) (int64, error) {
	// Подсказка: client.LLen(ctx, queue).Result()
	return 0, nil
}

// TODO: реализуй Peek - LRANGE queue 0 -1
func Peek(ctx context.Context, client *redis.Client, queue string) ([]string, error) {
	// Подсказка: client.LRange(ctx, queue, 0, -1).Result()
	// LRANGE возвращает элементы от start до stop включительно
	// -1 означает последний элемент, -2 - предпоследний и т.д.
	return nil, nil
}

func newClient() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func main() {
	ctx := context.Background()
	client := newClient()
	defer client.Close()

	queue := "jobs:email"
	defer client.Del(ctx, queue)

	// Добавляем задачи
	jobs := []string{"send_welcome@alice.com", "send_promo@bob.com", "send_invoice@carol.com"}
	for _, job := range jobs {
		_ = Enqueue(ctx, client, queue, job)
	}

	// Смотрим что в очереди
	items, _ := Peek(ctx, client, queue)
	fmt.Printf("В очереди (%d): %v\n", len(items), items)

	// Обрабатываем по одной (FIFO)
	for {
		job, err := Dequeue(ctx, client, queue)
		if errors.Is(err, redis.Nil) {
			fmt.Println("Очередь пуста")
			break
		}
		fmt.Printf("Обрабатываю: %s (осталось %d)\n", job, func() int64 {
			n, _ := QueueLen(ctx, client, queue)
			return n
		}())
	}
}
