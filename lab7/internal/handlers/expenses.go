package handlers

import (
	"database/sql"
	"errors"
	"html/template"
	"net/http"
	"strconv"

	"project/internal/models"
	"project/internal/repository"
)

var tmpl = template.Must(template.ParseFiles(
	"web/templates/layout.html",
	"web/templates/list.html",
	"web/templates/add.html",
	"web/templates/edit.html",
	"web/templates/login.html",
	"web/templates/register.html",
	"web/templates/404.html",
	"web/templates/500.html",
))

// listPage - данные для страницы списка.
type listPage struct {
	Expenses   []models.Expense
	Categories []models.Category
	Filter     models.ExpenseFilter
}

type formPage struct {
	ID          int // номер траты (0 при добавлении)
	Amount      string
	Description string
	Date        string
	CategoryID  int
	Categories  []models.Category
	Errors      []string // сообщения об ошибках валидации
}

// ExpenseHandler хранит репозиторий, через который обработчики работают с базой.
type ExpenseHandler struct {
	repo *repository.ExpenseRepository
}

func NewExpenseHandler(repo *repository.ExpenseRepository) *ExpenseHandler {
	return &ExpenseHandler{repo: repo}
}

func readFormPage(r *http.Request) formPage {
	r.ParseForm()
	categoryID, _ := strconv.Atoi(r.FormValue("category_id")) // не число -> 0 (категория не выбрана)
	return formPage{
		Amount:      r.FormValue("amount"),
		Description: r.FormValue("description"),
		Date:        r.FormValue("date"),
		CategoryID:  categoryID,
	}
}

// readFilter читает параметры фильтра из адреса: /expenses?category=2&from=2026-10-01&to=2026-10-31
func readFilter(r *http.Request) models.ExpenseFilter {
	q := r.URL.Query()
	categoryID, _ := strconv.Atoi(q.Get("category")) // нет параметра или не число -> 0 (фильтр не задан)
	return models.ExpenseFilter{
		CategoryID: categoryID,
		DateFrom:   q.Get("from"), // нет параметра -> "" (фильтр не задан)
		DateTo:     q.Get("to"),
	}
}

// ShowList показывает список трат вошедшего пользователя с учётом фильтров.
func (h *ExpenseHandler) ShowList(w http.ResponseWriter, r *http.Request) {
	filter := readFilter(r)
	userID := userIDFromContext(r) // номер вошедшего пользователя (положил middleware)

	expenses, err := h.repo.GetAll(userID, filter)
	if err != nil {
		serverError(w, err)
		return
	}
	categories, err := h.repo.GetCategories()
	if err != nil {
		serverError(w, err)
		return
	}

	tmpl.ExecuteTemplate(w, "list.html", listPage{
		Expenses:   expenses,
		Categories: categories,
		Filter:     filter,
	})
}

func (h *ExpenseHandler) ShowForm(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.GetCategories()
	if err != nil {
		serverError(w, err)
		return
	}
	tmpl.ExecuteTemplate(w, "add.html", formPage{Categories: categories})
}

func (h *ExpenseHandler) AddExpense(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.GetCategories()
	if err != nil {
		serverError(w, err)
		return
	}

	page := readFormPage(r)
	page.Categories = categories

	e, errs := validateForm(page)
	if len(errs) > 0 {
		page.Errors = errs
		w.WriteHeader(http.StatusBadRequest)
		tmpl.ExecuteTemplate(w, "add.html", page)
		return
	}

	e.UserID = userIDFromContext(r) // трата принадлежит вошедшему пользователю
	if err := h.repo.Create(e); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

func (h *ExpenseHandler) ShowEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id")) // берём {id} из адреса
	if err != nil {
		NotFound(w, r)
		return
	}
	e, err := h.repo.GetByID(id, userIDFromContext(r))
	if errors.Is(err, sql.ErrNoRows) {
		NotFound(w, r) // такой траты нет или она чужая
		return
	}
	if err != nil {
		serverError(w, err) // настоящая ошибка базы
		return
	}
	categories, err := h.repo.GetCategories()
	if err != nil {
		serverError(w, err)
		return
	}

	tmpl.ExecuteTemplate(w, "edit.html", formPage{
		ID:          e.ID,
		Amount:      strconv.FormatFloat(e.Amount, 'f', -1, 64), // 12.5 -> "12.5"
		Description: e.Description,
		Date:        e.Date,
		CategoryID:  e.CategoryID,
		Categories:  categories,
	})
}

func (h *ExpenseHandler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		NotFound(w, r)
		return
	}
	categories, err := h.repo.GetCategories()
	if err != nil {
		serverError(w, err)
		return
	}

	page := readFormPage(r)
	page.ID = id
	page.Categories = categories

	e, errs := validateForm(page)
	if len(errs) > 0 {
		page.Errors = errs
		w.WriteHeader(http.StatusBadRequest)
		tmpl.ExecuteTemplate(w, "edit.html", page)
		return
	}

	e.ID = id
	e.UserID = userIDFromContext(r)
	if err := h.repo.Update(e); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// DeleteExpense удаляет трату.
func (h *ExpenseHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		NotFound(w, r)
		return
	}
	if err := h.repo.Delete(id, userIDFromContext(r)); err != nil {
		serverError(w, err)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}
