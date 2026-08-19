package main

import (
	"encoding/json"
	"log"
	"net/http"
	"path"
	"project/internal/models"
	"slices"
)

type apiData struct {
	users *[]models.User
}

func main() {

	data := &apiData{
		users: &[]models.User{},
	}

	server := &http.Server{}

	server.Addr = ":8000"

	mux := http.NewServeMux()

	mux.HandleFunc("/", rootHandler)
	mux.HandleFunc("/users", data.userHandler)
	mux.HandleFunc("DELETE /users/", data.deleteHandler)
	server.Handler = logger(mux)

	log.Printf("Server is starting at PORT %v", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func rootHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("This is the Root Directory"))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write([]byte("Method Not Allowed"))
	}
}

func (api *apiData) userHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if len(*api.users) == 0 {
			w.WriteHeader(http.StatusNotFound)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode("No Users Found")
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(*api.users)

	case http.MethodPost:
		var a models.User
		err := json.NewDecoder(r.Body).Decode(&a)
		if err != nil {
			log.Printf("JSON Decode Error: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode("Invalid Request Body")
			return
		}
		*api.users = append(*api.users, a)
		w.WriteHeader(http.StatusCreated)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode("User Created Successfully")

	case http.MethodPut:
		var a models.User
		err := json.NewDecoder(r.Body).Decode(&a)
		if err != nil {
			log.Printf("JSON Decode Error: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode("Invalid Request Body")
		}

		email := a.Email

		for i, item := range *api.users {
			if item.Email == email {
				(*api.users)[i] = a
				w.WriteHeader(http.StatusOK)
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(&a)
				return
			}
		}
		w.WriteHeader(http.StatusBadRequest)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode("No Such User Found")

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode("No such Method Allowed")
	}
}

func (api *apiData) deleteHandler(w http.ResponseWriter, r *http.Request) {
	email := path.Base(r.URL.Path)

	for idx, item := range *api.users {
		if item.Email == email {
			*api.users = slices.Delete(*api.users, idx, idx+1)
			w.WriteHeader(http.StatusOK)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode("User Deleted")
			return
		}
	}

	w.WriteHeader(http.StatusBadRequest)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode("No Such User Found")
}

func logger(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Method: %v, Path: %v", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})

}
