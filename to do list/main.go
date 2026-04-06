package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func showMenu(username string) {
	fmt.Printf("\nВы вошли как: %s\n", username)
	fmt.Println("=== Список дел ===")
	fmt.Println("1. Добавить задачу")
	fmt.Println("2. Сменить/создать аккаунт")
	fmt.Println("3. Показать все задачи")
	fmt.Println("4. Изменить статус задачи")
	fmt.Println("5. Уведомления (просроченные / предстоящие)")
	fmt.Println("6. Выйти")
	fmt.Print("Выберите действие (1-6): ")
}

func main() {
	app := &App{
		users: make(map[string]User),
	}

	if err := app.loadUsers(); err != nil {
		fmt.Printf("Ошибка загрузки данных: %v\n", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	app.chooseAuth(scanner)

	for {
		showMenu(app.currentUser.Username)
		scanner.Scan()
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			app.addTask(scanner)
		case "2":
			fmt.Println("Смена аккаунта...")
			app.chooseAuth(scanner)
		case "3":
			app.listTasks()
		case "4":
			app.updateTaskStatus(scanner)
		case "5":
			app.showNotifications()
		case "6":
			fmt.Println("До свидания!")
			os.Exit(0)
		default:
			fmt.Println("Неверный выбор. Введите число от 1 до 6.")
		}
	}
}
