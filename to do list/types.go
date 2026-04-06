package main

import "time"

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	Deadline  time.Time `json:"deadline"`
	Priority  string    `json:"priority"`
}

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Tasks    []Task `json:"tasks"`
	nextID   int
}

type App struct {
	users       map[string]User
	currentUser *User
}
