package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type CreateTodoRequest struct {
	Text string `json:"text"`
}

type ImageItem struct {
	ID  int    `json:"id"`
	URL string `json:"url"`
}

var (
	mu     sync.Mutex
	nextID = 3
	todos  = []todo{
		{ID: 1, Text: "Learning Go", Done: true},
		{ID: 2, Text: "Learning React", Done: false},
		{ID: 3, Text: "Deploying Application", Done: false},
	}

	images = []ImageItem{
		{ID: 1, URL: "https://picsum.photos/seed/todo-1/900/520"},
		{ID: 2, URL: "https://picsum.photos/seed/todo-2/900/520"},
		{ID: 3, URL: "https://picsum.photos/seed/todo-3/900/520"},
		{ID: 4, URL: "https://picsum.photos/seed/todo-4/900/520"},
	}
)

func main() {
	rand.Seed(time.Now().UnixNano())

	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/api/todos", todosHandler)
	mux.HandleFunc("/api/todos/", todoItemHandler)
	mux.HandleFunc("/api/images", imagesHandler)
	mux.HandleFunc("/api/random-image", randomImageHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	handler := withCORS(mux)

	log.Println("server listening on port " + port)
	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal(err)
	}

}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"message": "Go backend is running",
	})
}

func todosHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		mu.Lock()
		defer mu.Unlock()
		writeJSON(w, http.StatusOK, todos)

	case http.MethodPost:
		var req CreateTodoRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}

		text := strings.TrimSpace(req.Text)
		if text == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "text is required"})
			return
		}

		mu.Lock()
		todo := todo{ID: nextID, Text: text, Done: false}
		nextID++
		todos = append(todos, todo)
		mu.Unlock()

		writeJSON(w, http.StatusCreated, todo)

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func todoItemHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/api/todos/")
	parts := strings.Split(strings.Trim(path, "/"), "/")

	if len(parts) == 0 || parts[0] == "" {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid todo id"})
		return
	}

	switch {
	case r.Method == http.MethodPatch && len(parts) == 2 && parts[1] == "toggle":
		toggleTodo(w, id)

	case r.Method == http.MethodDelete && len(parts) == 1:
		deleteTodo(w, id)

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func toggleTodo(w http.ResponseWriter, id int) {
	mu.Lock()
	defer mu.Unlock()

	for i := range todos {
		if todos[i].ID == id {
			todos[i].Done = !todos[i].Done
			writeJSON(w, http.StatusOK, todos[i])
			return
		}
	}

	writeJSON(w, http.StatusNotFound, map[string]string{"error": "todo not found"})
}

func deleteTodo(w http.ResponseWriter, id int) {
	mu.Lock()
	defer mu.Unlock()

	for i := range todos {
		if todos[i].ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			writeJSON(w, http.StatusOK, map[string]string{"message": "deleted"})
			return
		}
	}

	writeJSON(w, http.StatusNotFound, map[string]string{"error": "todo not found"})
}

func imagesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	writeJSON(w, http.StatusOK, images)
}

func randomImageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	img := images[rand.Intn(len(images))]
	writeJSON(w, http.StatusOK, img)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func withCORS(next http.Handler) http.Handler {
	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if allowedOrigins == "*" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		} else if origin != "" && isAllowedOrigin(origin, allowedOrigins) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		} else if origin == "" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func isAllowedOrigin(origin string, allowedOrigins string) bool {
	if allowedOrigins == "" {
		return origin == "http://localhost:5173"
	}

	for _, item := range strings.Split(allowedOrigins, ",") {
		if strings.TrimSpace(item) == origin {
			return true
		}
	}

	return false
}
