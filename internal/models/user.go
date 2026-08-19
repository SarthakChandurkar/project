package models

type User struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Adhar    uint64 `json:"adhar"`
	Password string `json:"password"`
}
