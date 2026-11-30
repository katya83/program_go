package handlers

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"project/internal/models"
)

func validateForm(f formPage) (models.Expense, []string) {
	var errs []string

	amountText := strings.Replace(strings.TrimSpace(f.Amount), ",", ".", 1)
	amount, err := strconv.ParseFloat(amountText, 64)
	if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
		errs = append(errs, "Сумма должна быть числом")
	} else if amount <= 0 {
		errs = append(errs, "Сумма должна быть больше нуля")
	} else if amount > 1000000000 {
		errs = append(errs, "Сумма слишком большая (максимум 1 000 000 000)")
	}

	// Описание: не пустое и не длиннее 100 символов.
	description := strings.TrimSpace(f.Description)
	if description == "" {
		errs = append(errs, "Введите описание траты")
	} else if utf8.RuneCountInString(description) > 100 {
		errs = append(errs, "Описание не должно быть длиннее 100 символов")
	}

	if _, err := time.Parse("2006-01-02", f.Date); err != nil {
		errs = append(errs, "Укажите корректную дату")
	}

	found := false
	for _, c := range f.Categories {
		if c.ID == f.CategoryID {
			found = true
			break
		}
	}
	if !found {
		errs = append(errs, "Выберите категорию из списка")
	}

	return models.Expense{
		Amount:      amount,
		Description: description,
		Date:        f.Date,
		CategoryID:  f.CategoryID,
	}, errs
}
