# Go Redis Tasks

Задачи по работе с Redis - от базовых операций до продвинутых паттернов и Redis Sentinel.  
Каждая задача - отдельный Go-модуль с подробным описанием и TODO-стабами.

Уровни сложности: 🟢 Junior · 🟡 Middle · 🔴 Senior

---

## Структура

| # | Раздел | Тема | Задач |
|---|--------|------|-------|
| 01 | [basics](./01-basics/) | SET / GET / DEL / TTL · Атомарный счётчик · Distributed Lock | 3 |
| 02 | [data-structures](./02-data-structures/) | Списки · Хеши · Сортированные множества | 3 |
| 03 | [patterns](./03-patterns/) | Cache-aside · Rate Limiter · Pub/Sub | 3 |
| 04 | [sentinel](./04-sentinel/) | Redis Sentinel · Failover · Retry | 2 |

**Итого: 11 задач**

---

## 01 · Basics

| Задача | Описание | Уровень |
|--------|----------|---------|
| [task01 - SET / GET / TTL](./01-basics/task01/) | Базовые операции: сохранить, прочитать, удалить, проверить TTL | 🟢 |
| [task02 - Atomic Counter](./01-basics/task02/) | Счётчик просмотров: INCR / INCRBY / DECR - почему атомарность важна | 🟢 |
| [task03 - Distributed Lock](./01-basics/task03/) | Распределённая блокировка: SET NX PX + UUID для безопасного Unlock | 🟡 |

## 02 · Data Structures

| Задача | Описание | Уровень |
|--------|----------|---------|
| [task01 - List Queue](./02-data-structures/task01/) | Очередь задач: LPUSH / RPOP / LLEN - Redis как простой брокер | 🟢 |
| [task02 - Hash Profile](./02-data-structures/task02/) | Профиль пользователя: HSET / HGET / HMGET / HGETALL | 🟢 |
| [task03 - Sorted Set Leaderboard](./02-data-structures/task03/) | Таблица лидеров: ZADD / ZRANGE / ZRANK / ZINCRBY | 🟡 |

## 03 · Patterns

| Задача | Описание | Уровень |
|--------|----------|---------|
| [task01 - Cache-aside](./03-patterns/task01/) | Паттерн «кеш сбоку»: промах → БД → кеш с TTL | 🟡 |
| [task02 - Rate Limiter](./03-patterns/task02/) | Ограничитель запросов: фиксированное окно на INCR + EXPIRE | 🟡 |
| [task03 - Pub/Sub](./03-patterns/task03/) | Публикация и подписка: PUBLISH / SUBSCRIBE / UNSUBSCRIBE | 🟡 |

## 04 · Sentinel

| Задача | Описание | Уровень |
|--------|----------|---------|
| [task01 - Connect via Sentinel](./04-sentinel/task01/) | Подключение через Sentinel: что это и зачем - GET/SET через failover-клиент | 🔴 |
| [task02 - Failover Handling](./04-sentinel/task02/) | Обработка переключения мастера: READONLY-ошибка, retry-логика | 🔴 |

---

## Быстрый старт

```bash
# 1. Поднять Redis + Sentinel
docker compose up -d

# 2. Перейти в задачу и установить зависимости
cd 01-basics/task01
go mod tidy

# 3. Запустить тесты
go test -v ./...

# 4. Или запустить пример
go run main.go
```

> Тесты автоматически пропускаются (`t.Skip`) если Redis недоступен.  
> Для раздела `04-sentinel` нужен полный стек (`docker compose up -d`).

---

## Советы

- Каждый `main.go` содержит `// TODO:` - что нужно реализовать
- Читай комментарии: там объясняется зачем это нужно, не только как
- Запускай `go test -v -run TestName ./...` чтобы гонять один тест
- `redis-cli monitor` - смотри реальные команды в реальном времени
