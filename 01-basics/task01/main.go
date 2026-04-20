// ============================================================
// Задача: Базовые команды Redis - SET / GET / DEL / TTL  🟢 Junior
// ============================================================
//
// Redis - это in-memory хранилище типа ключ-значение.
// Данные живут в RAM → операции занимают ~0.1–1 мс.
// За это Redis используют как кеш, сессионное хранилище и очереди.
//
// Базовые команды:
//   SET key value [EX секунды]  - сохранить значение (необязательно с TTL)
//   GET key                     - получить значение (nil если ключа нет)
//   DEL key [key ...]           - удалить один или несколько ключей
//   TTL key                     - сколько секунд осталось до удаления:
//                                   > 0  - ключ есть, протухнет через N сек
//                                   -1   - ключ есть, но TTL не установлен
//                                   -2   - ключ не существует
//
// Реализуй четыре функции:
//
//   SetKey(ctx, client, key, value string, ttl time.Duration) error
//     - сохраняет значение; если ttl == 0, ключ живёт вечно
//
//   GetKey(ctx, client, key string) (string, error)
//     - читает значение; если ключ не найден - возвращает redis.Nil
//
//   DeleteKey(ctx, client, key string) error
//     - удаляет ключ (если его нет - ошибки нет)
//
//   GetTTL(ctx, client, key string) (time.Duration, error)
//     - возвращает оставшееся время жизни ключа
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
	"time"

	"github.com/redis/go-redis/v9"
)

// TODO: реализуй SetKey - сохраняет значение с опциональным TTL
func SetKey(ctx context.Context, client *redis.Client, key, value string, ttl time.Duration) error {
	// Подсказка: client.Set(ctx, key, value, ttl).Err()
	// ttl=0 означает "без срока жизни" (go-redis передаёт 0 в Redis)
	return nil
}

// TODO: реализуй GetKey - читает значение по ключу
func GetKey(ctx context.Context, client *redis.Client, key string) (string, error) {
	// Подсказка: client.Get(ctx, key).Result()
	// Если ключ не найден, Redis вернёт nil, а go-redis вернёт ошибку redis.Nil
	// Отличай redis.Nil (ключ не найден) от реальных ошибок сети/сервера
	return "", nil
}

// TODO: реализуй DeleteKey - удаляет ключ
func DeleteKey(ctx context.Context, client *redis.Client, key string) error {
	// Подсказка: client.Del(ctx, key).Err()
	// DEL возвращает количество удалённых ключей, но нам важна только ошибка
	return nil
}

// TODO: реализуй GetTTL - возвращает оставшееся время жизни ключа
func GetTTL(ctx context.Context, client *redis.Client, key string) (time.Duration, error) {
	// Подсказка: client.TTL(ctx, key).Result()
	// go-redis возвращает:
	//   > 0             - ключ живёт ещё N времени
	//   -1 * time.Second - ключ без TTL (вечный)
	//   -2 * time.Second - ключ не существует
	return 0, nil
}

func newClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
}

func main() {
	ctx := context.Background()
	client := newClient()
	defer client.Close()

	// Сохраняем имя пользователя на 5 секунд
	if err := SetKey(ctx, client, "user:1:name", "Alice", 5*time.Second); err != nil {
		fmt.Printf("SetKey error: %v\n", err)
		return
	}

	// Читаем значение
	name, err := GetKey(ctx, client, "user:1:name")
	if err != nil && !errors.Is(err, redis.Nil) {
		fmt.Printf("GetKey error: %v\n", err)
		return
	}
	fmt.Printf("user:1:name = %q\n", name) // "Alice"

	// Проверяем TTL
	ttl, _ := GetTTL(ctx, client, "user:1:name")
	fmt.Printf("TTL = %v\n", ttl) // ~5s

	// Удаляем ключ
	_ = DeleteKey(ctx, client, "user:1:name")

	// Убеждаемся что ключа нет
	_, err = GetKey(ctx, client, "user:1:name")
	fmt.Printf("после удаления: err=%v\n", err) // redis.Nil
}
