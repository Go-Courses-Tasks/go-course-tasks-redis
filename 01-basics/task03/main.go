// ============================================================
// Задача: Распределённая блокировка - SET NX PX + UUID  🟡 Middle
// ============================================================
//
// Проблема: два сервиса хотят одновременно обработать одну задачу.
// Нужно гарантировать, что только один из них получит "право" работать.
//
// Решение - распределённый мьютекс на Redis:
//
//   TryLock(key, token, ttl):
//     SET key token NX PX ttl
//     NX  - установить только если ключа нет (Not eXists)
//     PX  - TTL в миллисекундах (автоудаление если сервис упал)
//     Возвращает true если блокировка получена, false если уже занята
//
//   Unlock(key, token):
//     Проверить что значение ключа == нашему token
//     Только потом удалить
//     ВАЖНО: использовать Lua-скрипт для атомарности (проверка+удаление)
//
// Зачем token (UUID)?
//   Без проверки токена: сервис A заблокировал, упал и через TTL блокировка
//   исчезла сама. Сервис B заблокировал. Сервис A воскрес и сделал DEL -
//   он удалил ЧУЖУЮ блокировку! UUID защищает от этого: мы удаляем
//   только свою блокировку.
//
// Реализуй:
//
//   type Lock struct { ... }
//
//   func NewLock(client *redis.Client, key string, ttl time.Duration) *Lock
//
//   func (l *Lock) TryLock(ctx context.Context) (bool, error)
//     - пытается захватить блокировку
//     - если уже занята - возвращает false, nil (не ошибку!)
//
//   func (l *Lock) Unlock(ctx context.Context) error
//     - освобождает блокировку ТОЛЬКО если владелец - мы
//     - использует Lua-скрипт для атомарности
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

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// unlockScript атомарно проверяет владельца и удаляет ключ.
// Lua-скрипт выполняется атомарно - никакой гонки между проверкой и удалением.
var unlockScript = redis.NewScript(`
if redis.call("GET", KEYS[1]) == ARGV[1] then
    return redis.call("DEL", KEYS[1])
else
    return 0
end
`)

type Lock struct {
	client *redis.Client
	key    string
	token  string
	ttl    time.Duration
}

// TODO: реализуй NewLock
func NewLock(client *redis.Client, key string, ttl time.Duration) *Lock {
	return &Lock{
		client: client,
		key:    key,
		token:  uuid.New().String(), // уникальный токен для этого экземпляра блокировки
		ttl:    ttl,
	}
}

// TODO: реализуй TryLock - SET key token NX PX ttl
func (l *Lock) TryLock(ctx context.Context) (bool, error) {
	// Подсказка: client.SetNX(ctx, key, token, ttl).Result()
	// SetNX возвращает true если ключ был установлен (блокировка получена)
	// false если ключ уже существовал (блокировка занята)
	return false, nil
}

// TODO: реализуй Unlock - атомарная проверка + удаление через Lua
func (l *Lock) Unlock(ctx context.Context) error {
	// Подсказка: unlockScript.Run(ctx, l.client, []string{l.key}, l.token).Err()
	// Lua-скрипт: если GET key == token → DEL key, иначе возвращает 0
	return nil
}

func newClient() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func main() {
	ctx := context.Background()
	client := newClient()
	defer client.Close()

	lock1 := NewLock(client, "resource:order:42", 5*time.Second)
	lock2 := NewLock(client, "resource:order:42", 5*time.Second)

	// Первый захватывает блокировку
	ok, err := lock1.TryLock(ctx)
	fmt.Printf("lock1.TryLock: ok=%v, err=%v\n", ok, err) // true, nil

	// Второй пытается - должен получить false
	ok, err = lock2.TryLock(ctx)
	fmt.Printf("lock2.TryLock: ok=%v, err=%v\n", ok, err) // false, nil

	// Первый освобождает
	err = lock1.Unlock(ctx)
	fmt.Printf("lock1.Unlock: err=%v\n", err) // nil

	// Теперь второй может захватить
	ok, err = lock2.TryLock(ctx)
	fmt.Printf("lock2.TryLock снова: ok=%v, err=%v\n", ok, err) // true, nil

	_ = lock2.Unlock(ctx)
}
