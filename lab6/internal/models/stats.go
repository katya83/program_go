package models

// CategoryStat - сумма трат по одной категории.
// Теги json:"..." задают имена полей в JSON-ответе.
type CategoryStat struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

// MonthStat - сумма трат за один месяц (Month: 1-12).
type MonthStat struct {
	Month int     `json:"month"`
	Total float64 `json:"total"`
}
