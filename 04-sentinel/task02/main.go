// ============================================================
// Задача: Sentinel - обработка failover и READONLY ошибки  🔴 Senior
// ============================================================
//
// Что происходит при failover:
//
//   1. Мастер падает
//   2. Sentinel'ы обнаруживают недоступность (после down-after-milliseconds)
//   3. Кворум голосует за начало failover
//   4. Выбранный Sentinel повышает реплику до мастера:
//      a) Реплика получает REPLICAOF NO ONE
//      b) Sentinel обновляет конфигурацию
//      c) Другие реплики перенастраиваются на новый мастер
//   5. go-redis получает уведомление и переподключается
//
// Проблема READONLY:
//   В момент (4a–4c) новый мастер может временно вернуть:
//   "READONLY You can't write against a read only slave"
//   Это гонка: slave стал мастером, но Redis ещё не «понял» что теперь пишет.
//
//   Решение: retry с backoff при READONLY ошибке.
//
// Реализуй:
//
//   func isReadOnlyError(err error) bool
//     - возвращает true если ошибка содержит "READONLY"
//     - используй strings.Contains(err.Error(), "READONLY")
//
//   func SetWithRetry(ctx, client, key, value string, ttl time.Duration, maxRetries int) error
//     - выполняет SET с retry при READONLY ошибке
//     - между попытками: time.Sleep(100ms * попытка)
//     - если исчерпали все попытки - возвращаем последнюю ошибку
//     - все остальные ошибки - сразу возвращаем без retry
//
//   func GetWithRetry(ctx, client, key string, maxRetries int) (string, error)
//     - аналогично для GET
//     - хотя GET на slave разрешён, во время failover может тоже упасть
//
//   func WatchMasterSwitch(ctx context.Context, sentinelAddr, masterName string, onSwitch func(newAddr string))
//     - подписывается на события Sentinel через SUBSCRIBE +switch-master
//     - при получении события вызывает onSwitch с адресом нового мастера
//     - полезно для логирования и метрик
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
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// TODO: реализуй isReadOnlyError
func isReadOnlyError(err error) bool {
	if err == nil {
		return false
	}
	// Подсказка: strings.Contains(err.Error(), "READONLY")
	_ = strings.Contains
	return false
}

// TODO: реализуй SetWithRetry - SET с retry при READONLY
func SetWithRetry(ctx context.Context, client *redis.Client, key, value string, ttl time.Duration, maxRetries int) error {
	// Алгоритм:
	// for attempt := 0; attempt < maxRetries; attempt++ {
	//     err := client.Set(ctx, key, value, ttl).Err()
	//     if err == nil { return nil }
	//     if !isReadOnlyError(err) { return err }  // другая ошибка - не ретраим
	//     time.Sleep(100ms * (attempt+1))           // exponential backoff (упрощённый)
	// }
	// return lastErr
	return nil
}

// TODO: реализуй GetWithRetry - GET с retry
func GetWithRetry(ctx context.Context, client *redis.Client, key string, maxRetries int) (string, error) {
	// Аналогично SetWithRetry
	return "", nil
}

// TODO: реализуй WatchMasterSwitch - мониторинг переключения мастера
func WatchMasterSwitch(ctx context.Context, sentinelAddr, masterName string, onSwitch func(newAddr string)) {
	// Sentinel публикует события в специальные каналы при failover
	// Канал: "+switch-master"
	// Формат сообщения: "masterName oldHost oldPort newHost newPort"
	//
	// Подсказка:
	//   sc := redis.NewSentinelClient(&redis.Options{Addr: sentinelAddr})
	//   pubsub := sc.Subscribe(ctx, "+switch-master")
	//   for msg := range pubsub.Channel() {
	//       parts := strings.Fields(msg.Payload)
	//       if len(parts) >= 5 && parts[0] == masterName {
	//           onSwitch(parts[3] + ":" + parts[4])
	//       }
	//   }
	_ = strings.Fields
}

func newSentinelClient() *redis.Client {
	return redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    "mymaster",
		SentinelAddrs: []string{"localhost:26379", "localhost:26380", "localhost:26381"},
	})
}

func main() {
	ctx := context.Background()
	client := newSentinelClient()
	defer client.Close()

	// Проверяем READONLY detection
	readonlyErr := fmt.Errorf("READONLY You can't write against a read only slave")
	fmt.Printf("isReadOnlyError(readonly): %v\n", isReadOnlyError(readonlyErr))   // true
	fmt.Printf("isReadOnlyError(nil):      %v\n", isReadOnlyError(nil))            // false
	fmt.Printf("isReadOnlyError(network):  %v\n", isReadOnlyError(fmt.Errorf("connection refused"))) // false

	// Запись с retry
	key := "sentinel:retry:test"
	defer client.Del(ctx, key)

	err := SetWithRetry(ctx, client, key, "hello", 30*time.Second, 3)
	if err != nil {
		fmt.Printf("SetWithRetry error: %v\n", err)
		return
	}

	val, err := GetWithRetry(ctx, client, key, 3)
	if err != nil {
		fmt.Printf("GetWithRetry error: %v\n", err)
		return
	}
	fmt.Printf("sentinel:retry:test = %q\n", val) // "hello"

	// Подписываемся на события переключения мастера
	watchCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	fmt.Println("\nОжидаем события переключения мастера (5 секунд)...")
	fmt.Println("Для теста можно остановить мастер: docker stop redis-master")

	go WatchMasterSwitch(watchCtx, "localhost:26379", "mymaster", func(newAddr string) {
		fmt.Printf("⚡ Failover! Новый мастер: %s\n", newAddr)
	})

	<-watchCtx.Done()
	fmt.Println("Мониторинг завершён")
}
