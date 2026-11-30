package handlers

import (
	"log"
	"net/http"
)

// NotFound показывает страницу 404. Подходит и как обработчик маршрута, и как вызов из кода.
func NotFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	tmpl.ExecuteTemplate(w, "404.html", nil)
}

func serverError(w http.ResponseWriter, err error) {
	log.Println("ОШИБКА:", err)
	w.WriteHeader(http.StatusInternalServerError)
	tmpl.ExecuteTemplate(w, "500.html", nil)
}
