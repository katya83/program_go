package handlers

import (
	"log"
	"net/http"
	"runtime/debug"
)

func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// defer выполнится в конце функции, в том числе если случилась паника.
		defer func() {
			if p := recover(); p != nil { // recover() возвращает значение паники (или nil, если паники не было)
				log.Printf("ПАНИКА: %v\n%s", p, debug.Stack())
				w.WriteHeader(http.StatusInternalServerError)
				tmpl.ExecuteTemplate(w, "500.html", nil)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
