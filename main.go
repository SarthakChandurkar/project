package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"path"
	"project/internal/models"

	"github.com/redis/go-redis/v9"
)

// type apiData struct {
// 	users *[]models.User
// }

type apiData struct {
	redis *redis.Client
	users *[]models.User
}

func main() {

	// database related code here
	data := &apiData{
		redis: redis.NewClient(&redis.Options{
			Addr: "localhost:6379",
			DB:   0,
		}),
		users: &[]models.User{},
	}

	ctx := context.Background()

	if err := data.redis.Ping(ctx).Err(); err != nil {
		log.Fatalf("Connection Error with DB , %v", err)
	}

	log.Println("Connection happened with database")

	server := &http.Server{}

	server.Addr = ":8000"

	server.Protocols = new(http.Protocols)
	server.Protocols.SetHTTP1(true)
	server.Protocols.SetUnencryptedHTTP2(true)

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

func (data *apiData) userHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:

		ctx := r.Context()
		keys, err := data.redis.Keys(ctx, "user:*").Result()

		if err != nil {
			log.Printf("Error while fetching keys in redis %v", err)
			return
		}

		users_data, err := data.redis.MGet(ctx, keys...).Result()

		*data.users = []models.User{}

		for _, entity := range users_data {
			if user, ok := entity.(string); ok {
				var a models.User
				json.Unmarshal([]byte(user), &a)
				*data.users = append(*data.users, a)
			}
		}

		if len(*data.users) == 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode("No Users Found")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(*data.users)

	case http.MethodPost:
		var a models.User
		err := json.NewDecoder(r.Body).Decode(&a)
		if err != nil {
			log.Printf("JSON Decode Error: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode("Invalid Request Body")
			return
		}

		a_bytes, err := json.Marshal(a)
		if err != nil {
			log.Printf("Error in marshalling go object to bytes %v", err)
			return
		}

		ctx := r.Context()

		if err := data.redis.Set(ctx, "user:"+a.Email, a_bytes, 0).Err(); err != nil {
			log.Printf("Error Occured in adding object to the redis : %v", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode("User Created Successfully")

	case http.MethodPut:
		var updatedUser models.User
		err := json.NewDecoder(r.Body).Decode(&updatedUser)
		if err != nil {
			log.Printf("JSON Decode Error: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode("Invalid Request Body")
			return
		}

		email := updatedUser.Email

		ctx := r.Context()
		userKey := "user:" + email

		exists, err := data.redis.Exists(ctx, userKey).Result()
		if err != nil {
			log.Printf("Redis Exists Error: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if exists == 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode("No Such User Found")
			return
		}

		userBytes, err := json.Marshal(updatedUser)
		if err != nil {
			log.Printf("Error marshalling object: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		if err := data.redis.Set(ctx, userKey, userBytes, 0).Err(); err != nil {
			log.Printf("Error saving to redis: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode("User Updated Successfully")

	default:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode("No such Method Allowed")
	}
}

func (data *apiData) deleteHandler(w http.ResponseWriter, r *http.Request) {
	email := path.Base(r.URL.Path)
	ctx := r.Context()
	userKey := "user:" + email

	deletedCount, err := data.redis.Del(ctx, userKey).Result()

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Error happens while deleting user")
		return
	}

	if deletedCount == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("No Such User Found")

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode("User Deleted")
}

func logger(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Protocol: %v, Method: %v, Path: %v", r.Proto, r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})

}
