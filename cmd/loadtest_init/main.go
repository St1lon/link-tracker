package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	defaultDSN   = "postgres://linktracker:linktracker@127.0.0.1:5432/linktracker?sslmode=disable"
	numChats     = 1000
	linksPerChat = 100
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = defaultDSN
	}

	var err error
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("ошибка подключения к БД: %w", err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	fmt.Println("Генерация тестовых данных: 1000 пользователей и 100000 ссылок...")

	err = insertChats(ctx, db)
	if err != nil {
		return fmt.Errorf("insertChats: %w", err)
	}
	fmt.Println("Чаты добавлены.")

	err = insertLinks(ctx, db)
	if err != nil {
		return fmt.Errorf("insertLinks: %w", err)
	}
	fmt.Println("Успешно создано 100 000 ссылок и привязано к чатам!")
	return nil
}

func insertChats(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx, "INSERT INTO chats (chat_id) VALUES ($1) ON CONFLICT (chat_id) DO NOTHING")
	if err != nil {
		return fmt.Errorf("prepare stmt: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for i := int64(1); i <= numChats; i++ {
		if _, execErr := stmt.ExecContext(ctx, i); execErr != nil {
			return fmt.Errorf("insert chat %d: %w", i, execErr)
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func insertLinks(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	linkStmt, err := tx.PrepareContext(ctx, `
		INSERT INTO links (url)
		VALUES ($1)
		ON CONFLICT (url) DO UPDATE SET url=EXCLUDED.url
		RETURNING id
	`)
	if err != nil {
		return fmt.Errorf("prepare link stmt: %w", err)
	}
	defer func() { _ = linkStmt.Close() }()

	subStmt, err := tx.PrepareContext(ctx, "INSERT INTO subscriptions (chat_id, link_id) VALUES ($1, $2) ON CONFLICT DO NOTHING")
	if err != nil {
		return fmt.Errorf("prepare sub stmt: %w", err)
	}
	defer func() { _ = subStmt.Close() }()

	for chatID := int64(1); chatID <= numChats; chatID++ {
		for l := 1; l <= linksPerChat; l++ {
			url := fmt.Sprintf("https://github.com/user%d/repo%d", chatID, l)
			var id int64
			if scanErr := linkStmt.QueryRowContext(ctx, url).Scan(&id); scanErr != nil {
				return fmt.Errorf("insert link %s: %w", url, scanErr)
			}
			if _, execErr := subStmt.ExecContext(ctx, chatID, id); execErr != nil {
				return fmt.Errorf("insert subscription chat_id %d link_id %d: %w", chatID, id, execErr)
			}
		}
		if chatID%100 == 0 {
			fmt.Printf("Обработано %d пользователей из 1000...\n", chatID)
		}
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
