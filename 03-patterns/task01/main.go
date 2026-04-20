// ============================================================
// Задача: Cache-aside - паттерн «кеш сбоку»  🟡 Middle
// ============================================================
//
// Cache-aside (или Lazy Loading) - самый распространённый паттерн кеширования.
//
// Алгоритм:
//   1. Запрос данных → сначала идём в Redis
//   2. ПОПАДАНИЕ (cache hit)  → возвращаем данные из кеша
//   3. ПРОМАХ (cache miss)    → идём в БД, сохраняем в Redis, возвращаем данные
//
// Схема:
//   Клиент → Redis (hit?) → да → вернуть
//                        → нет → БД → сохранить в Redis → вернуть
//
// Преимущества:
//   + Только нужные данные попадают в кеш
//   + Если Redis упал, система работает (медленнее, через БД)
//
// Проблемы:
//   - Cache stampede: 1000 запросов одновременно промахиваются и все идут в БД
//     Решение: distributed lock или probabilistic early expiration
//   - Stale data: данные в кеше устарели
//     Решение: явная инвалидация при изменении
//
// Реализуй:
//
//   type UserRepo struct {
//     cache  *redis.Client
//     dbFunc func(id string) (*User, error)  // имитирует БД
//   }
//
//   func (r *UserRepo) GetUser(ctx context.Context, id string) (*User, error)
//     Алгоритм cache-aside:
//     1. GET user:{id} из Redis
//     2. Если есть - десериализовать JSON и вернуть
//     3. Если нет (redis.Nil) - вызвать r.dbFunc(id)
//     4. Сериализовать в JSON и сохранить в Redis с TTL 60s
//     5. Вернуть пользователя
//
//   func (r *UserRepo) InvalidateUser(ctx context.Context, id string) error
//     - удаляет пользователя из кеша (DEL)
//     - вызывать после обновления в БД
//
// Запуск Redis:
//   docker compose up -d redis-master
//
// Запуск тестов:
//   go mod tidy && go test -v ./...

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserRepo struct {
	cache  *redis.Client
	dbFunc func(id string) (*User, error)
	ttl    time.Duration
}

func NewUserRepo(cache *redis.Client, dbFunc func(id string) (*User, error)) *UserRepo {
	return &UserRepo{
		cache:  cache,
		dbFunc: dbFunc,
		ttl:    60 * time.Second,
	}
}

// TODO: реализуй GetUser - cache-aside
func (r *UserRepo) GetUser(ctx context.Context, id string) (*User, error) {
	key := "user:" + id

	// Шаг 1: пробуем кеш
	// Подсказка: r.cache.Get(ctx, key).Result()

	// Шаг 2: если попали (нет ошибки) - десериализуем
	// Подсказка: json.Unmarshal([]byte(val), &user)

	// Шаг 3: если промах (errors.Is(err, redis.Nil)) - идём в БД
	// Подсказка: r.dbFunc(id)

	// Шаг 4: сохраняем в кеш с TTL
	// Подсказка: json.Marshal(user) → r.cache.Set(ctx, key, data, r.ttl)

	_ = errors.Is
	_ = key
	return nil, nil
}

// TODO: реализуй InvalidateUser - DEL user:{id}
func (r *UserRepo) InvalidateUser(ctx context.Context, id string) error {
	key := "user:" + id
	// Вызывать после обновления данных в "БД"
	_ = key
	return nil
}

func newClient() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func main() {
	ctx := context.Background()
	client := newClient()
	defer client.Close()

	// Имитация "базы данных"
	dbCalls := 0
	db := map[string]*User{
		"1": {ID: "1", Name: "Alice", Email: "alice@example.com"},
		"2": {ID: "2", Name: "Bob", Email: "bob@example.com"},
	}
	dbFunc := func(id string) (*User, error) {
		dbCalls++
		fmt.Printf("  → запрос к БД #%d для user:%s\n", dbCalls, id)
		if u, ok := db[id]; ok {
			return u, nil
		}
		return nil, fmt.Errorf("user %s not found", id)
	}

	repo := NewUserRepo(client, dbFunc)

	// Первый запрос - промах, идём в БД
	fmt.Println("Запрос 1 (ожидаем промах кеша):")
	u, _ := repo.GetUser(ctx, "1")
	fmt.Printf("  Получили: %+v\n", u)

	// Второй запрос - попадание, БД не вызывается
	fmt.Println("\nЗапрос 2 (ожидаем попадание кеша):")
	u, _ = repo.GetUser(ctx, "1")
	fmt.Printf("  Получили: %+v\n", u)

	fmt.Printf("\nВсего обращений к БД: %d (должно быть 1)\n", dbCalls)

	// Инвалидация (например, после обновления данных)
	_ = repo.InvalidateUser(ctx, "1")
	fmt.Println("\nПосле InvalidateUser:")
	_, _ = repo.GetUser(ctx, "1")
	fmt.Printf("Всего обращений к БД: %d (должно быть 2)\n", dbCalls)

	// Очистка
	client.Del(ctx, "user:1", "user:2")

	_ = json.Marshal
}
