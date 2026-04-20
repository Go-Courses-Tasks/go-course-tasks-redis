// ============================================================
// Задача: Redis Sentinel - подключение и базовые операции  🔴 Senior
// ============================================================
//
// Зачем нужен Sentinel?
//
// Одиночный Redis - single point of failure: упал сервер → сервис упал.
// Redis Sentinel решает это через автоматический failover:
//
//   ┌─────────────┐     ┌─────────────┐     ┌─────────────┐
//   │  Sentinel 1 │     │  Sentinel 2 │     │  Sentinel 3 │
//   └──────┬──────┘     └──────┬──────┘     └──────┬──────┘
//          │                   │                   │
//          └───────────────────┼───────────────────┘
//                              │  мониторинг
//          ┌───────────────────┼───────────────────┐
//          ▼                   ▼                   ▼
//   ┌─────────────┐     ┌─────────────┐
//   │   Master    │────▶│   Replica   │
//   └─────────────┘     └─────────────┘
//
// Sentinel делает три вещи:
//   1. Monitoring  - постоянно проверяет, живы ли мастер и реплики
//   2. Notification - уведомляет об инцидентах
//   3. Failover     - если мастер упал:
//                     a) голосование между Sentinel'ами (кворум = 2/3)
//                     b) выбор реплики как нового мастера
//                     c) обновление конфигурации
//
// Клиент НИКОГДА не подключается напрямую к мастеру.
// Он спрашивает у Sentinel: «кто сейчас мастер?» - и идёт к нему.
// При failover go-redis автоматически переподключается к новому мастеру.
//
// Реализуй:
//
//   func NewSentinelClient(masterName string, sentinelAddrs []string) *redis.Client
//     - создаёт клиент через Sentinel (redis.NewFailoverClient)
//     - masterName = "mymaster" (имя из sentinel.conf)
//     - sentinelAddrs = адреса Sentinel'ов (не мастера!)
//
//   func SetKey(ctx, client, key, value string, ttl time.Duration) error
//   func GetKey(ctx, client, key string) (string, error)
//     - те же базовые операции, но через Sentinel-клиент
//
//   func GetMasterAddr(ctx context.Context, sentinelAddr, masterName string) (string, error)
//     - напрямую спрашивает у Sentinel: кто сейчас мастер?
//     - использует redis.NewSentinelClient (не обычный client!)
//     - команда: SENTINEL get-master-addr-by-name masterName
//
// Запуск всего стека:
//   docker compose up -d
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

// TODO: реализуй NewSentinelClient - подключение через Sentinel
func NewSentinelClient(masterName string, sentinelAddrs []string) *redis.Client {
	// Подсказка: redis.NewFailoverClient(&redis.FailoverOptions{
	//     MasterName:    masterName,
	//     SentinelAddrs: sentinelAddrs,
	// })
	//
	// Отличие от redis.NewClient:
	//   redis.NewClient - прямое подключение к конкретному адресу
	//   redis.NewFailoverClient - спрашивает у Sentinel кто мастер, подключается к нему
	//                             при failover автоматически переподключится к новому мастеру
	return nil
}

// TODO: реализуй SetKey - SET через Sentinel-клиент
func SetKey(ctx context.Context, client *redis.Client, key, value string, ttl time.Duration) error {
	// Такой же код как в базовых задачах - Sentinel прозрачен для клиента
	return nil
}

// TODO: реализуй GetKey - GET через Sentinel-клиент
func GetKey(ctx context.Context, client *redis.Client, key string) (string, error) {
	return "", nil
}

// TODO: реализуй GetMasterAddr - узнать у Sentinel кто сейчас мастер
func GetMasterAddr(ctx context.Context, sentinelAddr, masterName string) (string, error) {
	// Sentinel сам является Redis-сервером, но только с sentinel-командами
	// Подсказка:
	//   sc := redis.NewSentinelClient(&redis.Options{Addr: sentinelAddr})
	//   defer sc.Close()
	//   addrs, err := sc.GetMasterAddrByName(ctx, masterName).Result()
	//   Возвращает []string{host, port}
	//   Собери в строку: addrs[0] + ":" + addrs[1]
	return "", nil
}

func main() {
	ctx := context.Background()

	sentinels := []string{
		"localhost:26379",
		"localhost:26380",
		"localhost:26381",
	}

	// Узнаём кто сейчас мастер
	masterAddr, err := GetMasterAddr(ctx, sentinels[0], "mymaster")
	if err != nil {
		fmt.Printf("GetMasterAddr error: %v\n", err)
	} else {
		fmt.Printf("Текущий мастер: %s\n", masterAddr)
	}

	// Создаём клиент через Sentinel
	client := NewSentinelClient("mymaster", sentinels)
	if client == nil {
		fmt.Println("TODO: реализуй NewSentinelClient")
		return
	}
	defer client.Close()

	// Обычная работа с Redis - прозрачно через Sentinel
	key := "sentinel:test"
	defer client.Del(ctx, key)

	if err := SetKey(ctx, client, key, "работает!", 30*time.Second); err != nil {
		fmt.Printf("SetKey error: %v\n", err)
		return
	}

	val, err := GetKey(ctx, client, key)
	if err != nil {
		fmt.Printf("GetKey error: %v\n", err)
		return
	}
	fmt.Printf("sentinel:test = %q\n", val) // "работает!"
}
