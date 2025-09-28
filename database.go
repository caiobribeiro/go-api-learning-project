package main

type ClientProfile struct {
	Email string `json:"email"`
	Id    string `json:"id"`
	Name  string `json:"name"`
	Token string `json:"token"`
}

var database = map[string]ClientProfile{
	"user1": {
		Email: "user1@example.com",
		Id:    "user1",
		Name:  "José Doe",
		Token: "123",
	},
	"user2": {
		Email: "user2@example.com",
		Id:    "user2",
		Name:  "Maria Doe",
		Token: "123",
	},
}
