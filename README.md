# pz5-db — работа с PostgreSQL через database/sql + pgx

Практическое занятие №5 по дисциплине «Технологии создания программного обеспечения».

Тема: подключение к PostgreSQL из Go (драйвер pgx, пакет `database/sql`), параметризованные
запросы, сканирование результатов, настройки пула соединений.

## Структура проекта

```
pz5-db/
  main.go        — точка входа: DSN, демо всех операций
  db.go          — openDB(): sql.Open + настройки пула + PingContext
  repository.go  — Repo: CreateTask, ListTasks + проверочные ListDone, FindByID, CreateMany
  schema.sql     — таблица tasks (id SERIAL, title TEXT, done BOOLEAN, created_at TIMESTAMPTZ)
  go.mod
```

## Ход практики

1. Инициализировали модуль и поставили драйвер:

   ```
   mkdir pz5-db && cd pz5-db
   go mod init example.com/pz5-db
   go get github.com/jackc/pgx/v5
   ```

   Драйвер подключается пустым импортом `_ "github.com/jackc/pgx/v5/stdlib"` — он регистрирует
   себя в `database/sql` под именем `pgx`, дальше работаем только стандартным API.

2. Подняли PostgreSQL в Docker и создали БД с таблицей:

   ```
   docker run --name pz-postgres -e POSTGRES_PASSWORD=secret -p 5432:5432 -d postgres:16
   createdb -U postgres todo        # или CREATE DATABASE todo; в psql
   psql -U postgres -d todo -f schema.sql
   ```

3. Реализовали `openDB()` (db.go): открытие пула, настройки (см. ниже) и проверку связи
   `PingContext` с таймаутом 2 секунды.

4. Реализовали репозиторий (repository.go):
   - `CreateTask` — параметризованный `INSERT ... RETURNING id`;
   - `ListTasks` — `SELECT` со сканированием строк в срез `[]Task`;
   - проверочные: `ListDone(ctx, done)`, `FindByID(ctx, id)`, `CreateMany(ctx, titles)` в транзакции.

5. Запустили: `go run .` — результат:

   ```
   2026/12/12 16:32:18 Connected to PostgreSQL
   создана задача 1: "купить хлеб"
   создана задача 2: "почитать книгу"
   создана задача 3: "сделать ДЗ"

   все задачи (3):
     [1] купить хлеб          done=false 2026-12-12T16:32:18+03:00
     [2] почитать книгу       done=false 2026-12-12T16:32:18+03:00
     [3] сделать ДЗ           done=false 2026-12-12T16:32:18+03:00

   ListDone(true) — выполненные (1):
     [1] купить хлеб

   FindByID(2): "почитать книгу" (done=false)
   FindByID(9999): задача не найдена

   CreateMany: пакет вставлен одной транзакцией
   итого задач: 5
   ```

## Обоснование настроек пула соединений

- `SetMaxOpenConns(10)` — верхний предел одновременно открытых соединений. Учебное приложение
  однопотоковое, 10 запас с головой; главное — защита самой БД от исчерпания соединений,
  когда приложений/инстансов несколько.
- `SetMaxIdleConns(5)` — половина от максимума остаётся «прогретой»: повторные запросы не
  тратят ~миллисекунды на TCP+handshake PostgreSQL.
- `SetConnMaxLifetime(30m)` — соединение живёт не дольше получаса: за это время его не успевает
  прибить файрвол/балансировщик по idle-timeout, но и не копятся «протухшие» соединения,
  сломанные перезапуском БД.

## Проверочные задания

- **ListDone(ctx, done bool)** — `WHERE done = $1`: фильтр по булеву признаку.
- **FindByID(ctx, id int) (\*Task, error)** — `QueryRowContext` + `Scan`; отсутствие строки
  (`sql.ErrNoRows`) не ошибка — возвращаем `nil, nil` и обрабатываем на уровне вызова.
- **CreateMany(ctx, titles []string) error** — вся пачка вставок выполняется внутри
  `BeginTx ... Commit`, `defer tx.Rollback()` гарантирует откат: либо все строки, ни одной.

## Контрольные вопросы

1. **Зачем пустой импорт драйвера?** Пакет `stdlib` в `init()` регистрирует драйвер в
   `database/sql`, после чего весь код работает со стандартным интерфейсом — драйвер можно
   заменить (npgsql/pq) без переписывания бизнес-кода.
2. **Почему запросы параметризованные ($1)?** SQL-инъекции невозможно по построению + план
   запроса кешируется prepared-statement'ом.
3. **Что вернёт Scan, если строк нет?** `sql.ErrNoRows` — проверяется через `errors.Is`.
4. **Зачем PingContext?** `sql.Open` не устанавливает соединение, а лишь валидирует DSN;
   реальная проверка доступности сервера — Ping, обязательно с `context.WithTimeout`.

DSN по умолчанию: `postgres://postgres:secret@localhost:5432/todo?sslmode=disable`
(меняется в `main.go`).
