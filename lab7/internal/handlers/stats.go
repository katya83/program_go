package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"project/internal/repository"
)

// Шаблон страницы статистики (layout.html нужен для шапки и подвала).
var statsTmpl = template.Must(template.ParseFiles(
	"web/templates/layout.html",
	"web/templates/stats.html",
))

// statsPage - данные для страницы статистики.
type statsPage struct {
	Year int // год, который показывается по умолчанию
}

// StatsHandler - страница статистики и JSON-эндпоинты для графиков.
type StatsHandler struct {
	repo *repository.ExpenseRepository
}

func NewStatsHandler(repo *repository.ExpenseRepository) *StatsHandler {
	return &StatsHandler{repo: repo}
}

// writeJSON отправляет данные в формате JSON.
func writeJSON(w http.ResponseWriter, data any) {
	// Заголовок нужно поставить ДО записи тела ответа.
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(data)
}

// ShowPage показывает HTML-страницу с графиками (сами данные подгружаются через fetch).
func (h *StatsHandler) ShowPage(w http.ResponseWriter, r *http.Request) {
	statsTmpl.ExecuteTemplate(w, "stats.html", statsPage{Year: time.Now().Year()})
}

// ByCategory - JSON: суммы трат по категориям за период (?from=...&to=...).
func (h *StatsHandler) ByCategory(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r) // только траты вошедшего пользователя
	q := r.URL.Query()

	stats, err := h.repo.StatsByCategory(userID, q.Get("from"), q.Get("to"))
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}
	writeJSON(w, stats)
}

// ByMonth - JSON: суммы трат по месяцам за год (?year=2026).
func (h *StatsHandler) ByMonth(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromContext(r)

	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil {
		year = time.Now().Year() // год не указан или указан неверно - берём текущий
	}

	stats, err := h.repo.StatsByMonth(userID, year)
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}
	writeJSON(w, stats)
}
