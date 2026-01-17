package main

import (
	"log"
	"net/http"

	"example.com/tasks-api/internal/handlers"
	httpmiddleware "example.com/tasks-api/internal/http"
	"example.com/tasks-api/internal/storage/memory"
)

func main() {
	// 1. Создаём потокобезопасное in-memory хранилище
	//    Все операции с задачами (создание, получение, обновление, удаление)
	//    будут синхронизированы через mutex, чтобы безопасно работать при параллельных запросах
	store := memory.New()

	// 2. Создаём обработчики и передаём им доступ к хранилищу
	h := handlers.New(store)

	// 3. Создаём HTTP роутер
	mux := http.NewServeMux()

	// Эндпоинт коллекции /tasks
	mux.HandleFunc("/tasks", h.TasksCollection) // поддерживает GET и POST

	// Эндпоинт конкретного элемента /tasks/{id}
	mux.HandleFunc("/tasks/", h.TaskItem) // поддерживает GET, PUT, DELETE

	// Эндпоинт проверки состояния сервера /health
	mux.HandleFunc("/health", handlers.Health) // GET

	// 4. Оборачиваем роутер middleware для логирования
	//    Каждый запрос будет выводиться в консоль с методом и URL
	loggedMux := httpmiddleware.Logging(mux)

	// 5. Запуск HTTP сервера на порту 8080
	log.Println("server listening on :8080")
	if err := http.ListenAndServe(":8080", loggedMux); err != nil {
		log.Fatal(err)
	}
}
