package main

import (
	"context"
	"fmt"
	"log"
	"time"
)

func main() {
	// DSN можно переопределить переменной окружения DB_DSN.
	dsn := "postgres://postgres:secret@localhost:5432/todo?sslmode=disable"

	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	repo := NewRepo(db)
	ctx := context.Background()

	// 1. Базовая часть: INSERT и SELECT.
	ids := make([]int, 0, 3)
	for _, title := range []string{"купить хлеб", "почитать книгу", "сделать ДЗ"} {
		id, err := repo.CreateTask(ctx, title)
		if err != nil {
			log.Fatalf("CreateTask: %v", err)
		}
		ids = append(ids, id)
		fmt.Printf("создана задача %d: %q\n", id, title)
	}

	tasks, err := repo.ListTasks(ctx)
	if err != nil {
		log.Fatalf("ListTasks: %v", err)
	}
	fmt.Printf("\nвсе задачи (%d):\n", len(tasks))
	for _, t := range tasks {
		fmt.Printf("  [%d] %-20s done=%-5v %s\n", t.ID, t.Title, t.Done, t.CreatedAt.Format(time.RFC3339))
	}

	// 2. Проверочные задания.
	// 2.1 ListDone: отметим первую задачу выполненной и спросим только её.
	if _, err := db.ExecContext(ctx, `UPDATE tasks SET done = true WHERE id = $1;`, ids[0]); err != nil {
		log.Fatalf("UPDATE: %v", err)
	}
	done, err := repo.ListDone(ctx, true)
	if err != nil {
		log.Fatalf("ListDone: %v", err)
	}
	fmt.Printf("\nListDone(true) — выполненные (%d):\n", len(done))
	for _, t := range done {
		fmt.Printf("  [%d] %s\n", t.ID, t.Title)
	}

	// 2.2 FindByID.
	t, err := repo.FindByID(ctx, ids[1])
	if err != nil {
		log.Fatalf("FindByID: %v", err)
	}
	if t == nil {
		fmt.Printf("\nFindByID(%d): задача не найдена\n", ids[1])
	} else {
		fmt.Printf("\nFindByID(%d): %q (done=%v)\n", t.ID, t.Title, t.Done)
	}
	if t, _ := repo.FindByID(ctx, 9999); t == nil {
		fmt.Println("FindByID(9999): задача не найдена")
	}

	// 2.3 CreateMany: пакет из двух задач в одной транзакции.
	if err := repo.CreateMany(ctx, []string{"задача из транзакции 1", "задача из транзакции 2"}); err != nil {
		log.Fatalf("CreateMany: %v", err)
	}
	fmt.Println("\nCreateMany: пакет вставлен одной транзакцией")

	tasks, _ = repo.ListTasks(ctx)
	fmt.Printf("итого задач: %d\n", len(tasks))
}
