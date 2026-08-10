package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}

var users = map[uuid.UUID]User{}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/users", createUser)
	mux.HandleFunc("GET /api/users", listUsers)
	mux.HandleFunc("GET /api/users/{id}", getUser)
	mux.HandleFunc("PUT /api/users/{id}", updateUser)
	mux.HandleFunc("DELETE /api/users/{id}", deleteUser)

	log.Println("rodando em http://localhost:8080")
	http.ListenAndServe(":8080", mux)
}

func FindAll() []User {
	list := []User{}
	for _, u := range users {
		list = append(list, u)
	}
	return list
}

func FindById(id uuid.UUID) (User, bool) {
	u, ok := users[id]
	return u, ok
}

func Insert(u User) User {
	u.ID = uuid.New()
	users[u.ID] = u
	return u
}

func Update(id uuid.UUID, u User) (User, bool) {
	_, ok := users[id]
	if !ok {
		return User{}, false
	}
	u.ID = id
	users[id] = u
	return u, true
}

func Delete(id uuid.UUID) (User, bool) {
	u, ok := users[id]
	if !ok {
		return User{}, false
	}
	delete(users, id)
	return u, true
}

func validate(u User) string {
	if len(u.FirstName) < 2 || len(u.FirstName) > 20 {
		return "first_name deve ter entre 2 e 20 caracteres"
	}
	if len(u.LastName) < 2 || len(u.LastName) > 20 {
		return "last_name deve ter entre 2 e 20 caracteres"
	}
	if len(u.Biography) < 20 || len(u.Biography) > 450 {
		return "biography deve ter entre 20 e 450 caracteres"
	}
	return ""
}

func createUser(w http.ResponseWriter, r *http.Request) {
	var u User
	json.NewDecoder(r.Body).Decode(&u)

	if msg := validate(u); msg != "" {
		writeError(w, 400, msg)
		return
	}

	newUser := Insert(u)
	writeJSON(w, 201, newUser)
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, FindAll())
}

func getUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 404, "usuário não encontrado")
		return
	}

	u, ok := FindById(id)
	if !ok {
		writeError(w, 404, "usuário não encontrado")
		return
	}
	writeJSON(w, 200, u)
}

func updateUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 404, "usuário não encontrado")
		return
	}

	var u User
	json.NewDecoder(r.Body).Decode(&u)

	if msg := validate(u); msg != "" {
		writeError(w, 400, msg)
		return
	}

	updated, ok := Update(id, u)
	if !ok {
		writeError(w, 404, "usuário não encontrado")
		return
	}
	writeJSON(w, 200, updated)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, 404, "usuário não encontrado")
		return
	}

	deleted, ok := Delete(id)
	if !ok {
		writeError(w, 404, "usuário não encontrado")
		return
	}
	writeJSON(w, 200, deleted)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
