package main

import (
	"log"
	"net/http"

	"project/internal/handlers"
	"project/internal/repository"
)

func main() {
	// Открываем базу данных (файл expenses.db) и выполняем новые миграции из папки migrations.
	db, err := repository.OpenDB("expenses.db", "migrations")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewExpenseRepository(db)
	users := repository.NewUserRepository(db)
	h := handlers.NewExpenseHandler(repo)
	auth := handlers.NewAuthHandler(users)
	stats := handlers.NewStatsHandler(repo)

	mux := http.NewServeMux()

	// Раздача статических файлов (CSS) из папки web/static.
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// Главная страница перенаправляет на список.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	// Открытые страницы: регистрация, вход, выход.
	mux.HandleFunc("GET /register", auth.ShowRegister)
	mux.HandleFunc("POST /register", auth.Register)
	mux.HandleFunc("GET /login", auth.ShowLogin)
	mux.HandleFunc("POST /login", auth.Login)
	mux.HandleFunc("POST /logout", auth.Logout)

	// Страницы трат закрыты: каждый обработчик обёрнут в auth.RequireAuth.
	mux.HandleFunc("GET /expenses", auth.RequireAuth(h.ShowList))
	mux.HandleFunc("GET /expenses/add", auth.RequireAuth(h.ShowForm))
	mux.HandleFunc("POST /expenses/add", auth.RequireAuth(h.AddExpense))
	mux.HandleFunc("GET /expenses/{id}/edit", auth.RequireAuth(h.ShowEditForm))
	mux.HandleFunc("POST /expenses/{id}/edit", auth.RequireAuth(h.UpdateExpense))
	mux.HandleFunc("POST /expenses/{id}/delete", auth.RequireAuth(h.DeleteExpense))

	// Статистика: страница и JSON-эндпоинты для графиков (тоже только для вошедших).
	mux.HandleFunc("GET /stats", auth.RequireAuth(stats.ShowPage))
	mux.HandleFunc("GET /api/stats/by-category", auth.RequireAuth(stats.ByCategory))
	mux.HandleFunc("GET /api/stats/by-month", auth.RequireAuth(stats.ByMonth))

	log.Println("Сервер запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
