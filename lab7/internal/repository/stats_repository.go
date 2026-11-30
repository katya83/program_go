package repository

import (
	"strconv"
	"strings"

	"project/internal/models"
)

// StatsByCategory возвращает сумму трат пользователя по каждой категории за период.
// Пустые from и to означают "без ограничения".
func (r *ExpenseRepository) StatsByCategory(userID int, from, to string) ([]models.CategoryStat, error) {
	query := `SELECT c.name, SUM(e.amount)
              FROM expenses e
              JOIN categories c ON c.id = e.category_id`

	// Условия WHERE собираем так же, как в GetAll: значения только через знаки ?.
	conditions := []string{"e.user_id = ?"}
	args := []any{userID}
	if from != "" {
		conditions = append(conditions, "e.date >= ?")
		args = append(args, from)
	}
	if to != "" {
		conditions = append(conditions, "e.date <= ?")
		args = append(args, to)
	}

	query += " WHERE " + strings.Join(conditions, " AND ")
	query += " GROUP BY c.id, c.name ORDER BY SUM(e.amount) DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := []models.CategoryStat{} // пустой срез (не nil): в JSON будет [], а не null
	for rows.Next() {
		var s models.CategoryStat
		if err := rows.Scan(&s.Category, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

// StatsByMonth возвращает сумму трат пользователя по каждому из 12 месяцев выбранного года.
// Месяцы без трат тоже попадают в результат с суммой 0.
func (r *ExpenseRepository) StatsByMonth(userID, year int) ([]models.MonthStat, error) {
	rows, err := r.db.Query(
		`SELECT CAST(strftime('%m', date) AS INTEGER), SUM(amount)
         FROM expenses
         WHERE user_id = ? AND strftime('%Y', date) = ?
         GROUP BY strftime('%m', date)`,
		userID, strconv.Itoa(year),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Заготовка на 12 месяцев с нулевыми суммами.
	stats := make([]models.MonthStat, 12)
	for i := range stats {
		stats[i].Month = i + 1
	}

	// Подставляем суммы из базы в нужные месяцы.
	for rows.Next() {
		var month int
		var total float64
		if err := rows.Scan(&month, &total); err != nil {
			return nil, err
		}
		if month >= 1 && month <= 12 {
			stats[month-1].Total = total
		}
	}
	return stats, rows.Err()
}
