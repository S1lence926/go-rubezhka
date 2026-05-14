package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	dsn := "host=localhost user=postgres password=1234 dbname=rubezh port=5432 sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("БД недоступна: %v", err)
	}

	fmt.Println("✅ Подключение к PostgreSQL успешно")
}

func CreateTables() {
	query := `
    CREATE TABLE IF NOT EXISTS users (
        id    SERIAL PRIMARY KEY,
        name  VARCHAR(100) NOT NULL,
        email VARCHAR(150) NOT NULL UNIQUE
    );`

	if _, err := DB.Exec(query); err != nil {
		log.Fatalf("Ошибка создания таблицы: %v", err)
	}
	fmt.Println("✅ Таблица users готова")
}

func SeedUsers() {
	var count int
	DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		return
	}

	users := []struct{ name, email string }{
		{"Ayan", "ayan@mail.com"},
		{"Madiyar", "madiyar@mail.com"},
		{"Dana", "dana@mail.com"},
	}

	for _, u := range users {
		DB.Exec("INSERT INTO users (name, email) VALUES ($1, $2)", u.name, u.email)
	}
	fmt.Println("✅ Тестовые пользователи добавлены")
}
