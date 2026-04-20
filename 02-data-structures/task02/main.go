// ============================================================
// Задача: Hash - профиль пользователя  🟢 Junior
// ============================================================
//
// Redis Hash - это словарь внутри ключа: поле → значение.
// Идеально для хранения объектов с несколькими атрибутами.
//
// Сравнение с альтернативой:
//   JSON в строке: SET user:1 '{"name":"Alice","age":"30"}'
//     Минус: чтобы обновить возраст - читаем всё, парсим, меняем, записываем
//
//   Hash: HSET user:1 name Alice age 30
//     Плюс: HSET user:1 age 31  - обновляем ТОЛЬКО одно поле
//     Плюс: HGET user:1 name   - читаем ТОЛЬКО нужное поле
//
// Команды:
//   HSET   key field value [field value ...]  - установить поля
//   HGET   key field                          - получить одно поле
//   HMGET  key field [field ...]              - получить несколько полей
//   HGETALL key                               - получить все поля и значения
//   HDEL   key field [field ...]              - удалить поля
//   HEXISTS key field                         - проверить существование поля
//   HINCRBY key field increment               - атомарно увеличить числовое поле
//
// Реализуй:
//
//   type UserProfile struct {
//     Name  string
//     Email string
//     Age   int
//   }
//
//   SaveProfile(ctx, client, userID string, profile UserProfile) error
//     - сохраняет профиль (HSET)
//
//   GetProfile(ctx, client, userID string) (UserProfile, error)
//     - читает профиль (HGETALL)
//     - если пользователя нет - возвращает пустой профиль и nil
//
//   UpdateField(ctx, client, userID, field, value string) error
//     - обновляет одно поле (HSET)
//
//   DeleteProfile(ctx, client, userID string) error
//     - удаляет весь профиль (DEL)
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
	"strconv"

	"github.com/redis/go-redis/v9"
)

type UserProfile struct {
	Name  string
	Email string
	Age   int
}

// TODO: реализуй SaveProfile - HSET user:ID name ... email ... age ...
func SaveProfile(ctx context.Context, client *redis.Client, userID string, p UserProfile) error {
	key := "user:" + userID
	// Подсказка: client.HSet(ctx, key, "name", p.Name, "email", p.Email, "age", p.Age).Err()
	// HSet принимает чередующиеся пары field, value
	_ = key
	return nil
}

// TODO: реализуй GetProfile - HGETALL user:ID
func GetProfile(ctx context.Context, client *redis.Client, userID string) (UserProfile, error) {
	key := "user:" + userID
	// Подсказка: client.HGetAll(ctx, key).Result()
	// Возвращает map[string]string
	// Если ключа нет - возвращает пустую map (не ошибку!)
	_ = strconv.Atoi // для конвертации age
	_ = key
	return UserProfile{}, nil
}

// TODO: реализуй UpdateField - HSET user:ID field value
func UpdateField(ctx context.Context, client *redis.Client, userID, field, value string) error {
	key := "user:" + userID
	// Подсказка: client.HSet(ctx, key, field, value).Err()
	_ = key
	return nil
}

// TODO: реализуй DeleteProfile - DEL user:ID
func DeleteProfile(ctx context.Context, client *redis.Client, userID string) error {
	key := "user:" + userID
	// Подсказка: client.Del(ctx, key).Err()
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

	// Создаём профиль
	profile := UserProfile{Name: "Alice", Email: "alice@example.com", Age: 30}
	_ = SaveProfile(ctx, client, "1", profile)

	// Читаем обратно
	got, _ := GetProfile(ctx, client, "1")
	fmt.Printf("Профиль: %+v\n", got)
	// {Name:Alice Email:alice@example.com Age:30}

	// Обновляем только email
	_ = UpdateField(ctx, client, "1", "email", "alice@newdomain.com")
	got, _ = GetProfile(ctx, client, "1")
	fmt.Printf("После обновления email: %s\n", got.Email)
	// alice@newdomain.com

	// Удаляем
	_ = DeleteProfile(ctx, client, "1")
	got, _ = GetProfile(ctx, client, "1")
	fmt.Printf("После удаления: %+v\n", got)
	// {Name: Email: Age:0}
}
