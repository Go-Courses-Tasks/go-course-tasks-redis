// ============================================================
// Задача: Pub/Sub - публикация и подписка на сообщения  🟡 Middle
// ============================================================
//
// Redis Pub/Sub - простой брокер сообщений.
// Publisher отправляет сообщения в канал, все Subscriber'ы получают копию.
//
// Как это работает:
//   SUBSCRIBE events        ← подписаться на канал "events"
//   PUBLISH events "hello"  ← отправить сообщение в канал
//   Все подписчики сразу получат "hello"
//
// ВАЖНО - чем Pub/Sub отличается от List-очереди:
//   List-очередь:
//     + Сообщения хранятся - новый консьюмер получит старые сообщения
//     + Один консьюмер забирает сообщение (конкуренция)
//     - Нужно явно обрабатывать
//
//   Pub/Sub:
//     + Все подписчики получают одно сообщение (fan-out)
//     - Сообщения НЕ хранятся - если подписчика нет, сообщение теряется
//     - Нет персистентности (Redis Streams решает это)
//
// Когда использовать Pub/Sub:
//   - Уведомления в реальном времени (чат, live-обновления)
//   - Инвалидация кеша на нескольких серверах
//   - Broadcast событий (не требующих гарантии доставки)
//
// Реализуй:
//
//   func Subscribe(ctx context.Context, client *redis.Client, channel string) (<-chan string, func())
//     - подписывается на канал Redis
//     - возвращает канал для чтения сообщений и функцию отписки
//
//   func Publish(ctx context.Context, client *redis.Client, channel, message string) error
//     - публикует сообщение в канал
//     - возвращает ошибку если Redis недоступен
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

// TODO: реализуй Subscribe - подписка на канал Redis
func Subscribe(ctx context.Context, client *redis.Client, channel string) (<-chan string, func()) {
	// Шаг 1: создай подписку
	// Подсказка: pubsub := client.Subscribe(ctx, channel)

	// Шаг 2: запусти горутину, которая читает из pubsub.Channel()
	// и отправляет msg.Payload в выходной канал

	// Шаг 3: функция отписки - закрывает подписку и выходной канал
	// Подсказка: pubsub.Close()

	// pubsub.Channel() возвращает <-chan *redis.Message
	// Каждое сообщение имеет поле .Payload (строка)

	out := make(chan string, 10)
	return out, func() { close(out) }
}

// TODO: реализуй Publish - публикация сообщения
func Publish(ctx context.Context, client *redis.Client, channel, message string) error {
	// Подсказка: client.Publish(ctx, channel, message).Err()
	return nil
}

func newClient() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func main() {
	ctx := context.Background()
	client := newClient()
	defer client.Close()

	channel := "notifications"

	// Подписчик
	msgs, unsubscribe := Subscribe(ctx, client, channel)
	defer unsubscribe()

	// Даём подписке время установиться
	time.Sleep(100 * time.Millisecond)

	// Публикуем сообщения
	messages := []string{"user_registered", "order_placed", "payment_done"}
	for _, msg := range messages {
		if err := Publish(ctx, client, channel, msg); err != nil {
			fmt.Printf("Publish error: %v\n", err)
		}
	}

	// Читаем полученные сообщения (с таймаутом)
	received := 0
	timeout := time.After(2 * time.Second)
	for {
		select {
		case msg, ok := <-msgs:
			if !ok {
				return
			}
			fmt.Printf("Получено: %s\n", msg)
			received++
			if received == len(messages) {
				fmt.Printf("Всего получено: %d/%d\n", received, len(messages))
				return
			}
		case <-timeout:
			fmt.Printf("Таймаут. Получено: %d/%d\n", received, len(messages))
			return
		}
	}
}
