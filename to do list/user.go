package main

import (
	"bufio"
	"fmt"
	"strings"
)

func inputPassword(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func (app *App) register(scanner *bufio.Scanner) {
	for {
		fmt.Print("Придумайте имя пользователя: ")
		scanner.Scan()
		username := strings.TrimSpace(scanner.Text())
		if username == "" {
			fmt.Println("Имя не может быть пустым.")
			continue
		}
		if _, exists := app.users[username]; exists {
			fmt.Println("Пользователь с таким именем уже существует.")
			continue
		}

		password := inputPassword(scanner, "Придумайте пароль: ")
		if password == "" {
			fmt.Println("Пароль не может быть пустым.")
			continue
		}

		app.currentUser = &User{
			Username: username,
			Password: password,
			Tasks:    []Task{},
			nextID:   1,
		}
		app.users[username] = *app.currentUser
		app.saveUsers()
		fmt.Printf("Аккаунт '%s' успешно создан! Добро пожаловать!\n", username)
		return
	}
}

func (app *App) login(scanner *bufio.Scanner) {
	for {
		fmt.Print("Введите имя пользователя: ")
		scanner.Scan()
		username := strings.TrimSpace(scanner.Text())
		if username == "" {
			fmt.Println("Имя не может быть пустым.")
			continue
		}

		user, exists := app.users[username]
		if !exists {
			fmt.Println("Пользователь не найден.")
			continue
		}

		password := inputPassword(scanner, "Введите пароль: ")
		if password != user.Password {
			fmt.Println("Неверный пароль.")
			continue
		}

		user.nextID = 1
		for _, t := range user.Tasks {
			if t.ID >= user.nextID {
				user.nextID = t.ID + 1
			}
		}
		app.currentUser = &user
		app.users[username] = user
		fmt.Printf("Добро пожаловать, %s!\n", username)
		return
	}
}

func (app *App) chooseAuth(scanner *bufio.Scanner) {
	for {
		fmt.Println("\n=== Добро пожаловать! ===")
		fmt.Println("1. Войти")
		fmt.Println("2. Зарегистрироваться")
		fmt.Print("Выберите (1 или 2): ")
		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			app.login(scanner)
			return
		case "2":
			app.register(scanner)
			return
		default:
			fmt.Println("Введите 1 или 2.")
		}
	}
}
