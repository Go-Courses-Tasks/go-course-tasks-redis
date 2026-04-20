// ============================================================
// Задача: Sorted Set - таблица лидеров игры  🟡 Middle
// ============================================================
//
// Redis Sorted Set (ZSet) - это множество уникальных элементов,
// каждый из которых имеет числовой score (очки).
// Элементы автоматически сортируются по score.
//
// Почему это круто для лидербордов:
//   - Добавление/обновление за O(log N)
//   - Ранг любого игрока за O(log N)
//   - Топ-N игроков за O(log N + N)
//   - Всё это встроено в Redis, без JOIN и сортировок в коде
//
// Команды:
//   ZADD key score member          - добавить/обновить score участника
//   ZINCRBY key delta member       - увеличить score атомарно
//   ZSCORE key member              - получить score участника
//   ZRANK key member               - место с конца (0 = наименьший score)
//   ZREVRANK key member            - место с начала (0 = наибольший score)
//   ZRANGE key start stop [REV] [WITHSCORES]  - диапазон по рангу
//   ZREVRANGE key start stop [WITHSCORES]     - в порядке убывания
//
// Реализуй:
//
//   AddScore(ctx, client, board, player string, score float64) error
//     - добавляет/обновляет очки игрока (ZADD)
//
//   IncrScore(ctx, client, board, player string, delta float64) (float64, error)
//     - атомарно прибавляет delta к счёту (ZINCRBY)
//
//   GetRank(ctx, client, board, player string) (int64, error)
//     - возвращает место игрока (1 = лучший), -1 если игрока нет
//
//   TopN(ctx, client, board string, n int) ([]PlayerScore, error)
//     - возвращает топ-N игроков с их очками, отсортированных по убыванию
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

	"github.com/redis/go-redis/v9"
)

type PlayerScore struct {
	Player string
	Score  float64
}

// TODO: реализуй AddScore - ZADD board score player
func AddScore(ctx context.Context, client *redis.Client, board, player string, score float64) error {
	// Подсказка: client.ZAdd(ctx, board, redis.Z{Score: score, Member: player}).Err()
	return nil
}

// TODO: реализуй IncrScore - ZINCRBY board delta player
func IncrScore(ctx context.Context, client *redis.Client, board, player string, delta float64) (float64, error) {
	// Подсказка: client.ZIncrBy(ctx, board, delta, player).Result()
	return 0, nil
}

// TODO: реализуй GetRank - ZREVRANK board player (0 = первое место)
func GetRank(ctx context.Context, client *redis.Client, board, player string) (int64, error) {
	// Подсказка: client.ZRevRank(ctx, board, player).Result()
	// ZREVRANK возвращает 0 для первого места, 1 для второго и т.д.
	// Конвертируй в 1-индексированный ранг: rank + 1
	// Если игрока нет - redis.Nil, возвращай -1, nil
	return 0, nil
}

// TODO: реализуй TopN - ZREVRANGE board 0 n-1 WITHSCORES
func TopN(ctx context.Context, client *redis.Client, board string, n int) ([]PlayerScore, error) {
	// Подсказка: client.ZRevRangeWithScores(ctx, board, 0, int64(n-1)).Result()
	// Возвращает []redis.Z, где Z.Member и Z.Score
	return nil, nil
}

func newClient() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "localhost:6379"})
}

func main() {
	ctx := context.Background()
	client := newClient()
	defer client.Close()

	board := "game:leaderboard"
	defer client.Del(ctx, board)

	// Добавляем игроков
	players := map[string]float64{
		"Alice": 1500,
		"Bob":   2300,
		"Carol": 1800,
		"Dave":  900,
		"Eve":   2300, // равный счёт с Bob
	}
	for player, score := range players {
		_ = AddScore(ctx, client, board, player, score)
	}

	// Топ-3
	top, _ := TopN(ctx, client, board, 3)
	fmt.Println("Топ-3:")
	for i, ps := range top {
		fmt.Printf("  %d. %s - %.0f очков\n", i+1, ps.Player, ps.Score)
	}

	// Место Alice
	rank, _ := GetRank(ctx, client, board, "Alice")
	fmt.Printf("\nМесто Alice: %d\n", rank) // 4 или 5

	// Alice заработала ещё 1000 очков
	newScore, _ := IncrScore(ctx, client, board, "Alice", 1000)
	fmt.Printf("Alice после +1000: %.0f очков\n", newScore) // 2500

	rank, _ = GetRank(ctx, client, board, "Alice")
	fmt.Printf("Новое место Alice: %d\n", rank) // 1
}
