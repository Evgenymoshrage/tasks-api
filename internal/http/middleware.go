package httpmiddleware

import (
	"log"
	"net/http"
)

func Logging(next http.Handler) http.Handler { // Для логирования всех запросов
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path) // выводим метод и URL
		next.ServeHTTP(w, r)                      // передаём управление следующему обработчику
	})
}
