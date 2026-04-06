package main

import (
	"bufio"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

func selectCategory(scanner *bufio.Scanner) string {
	fmt.Println("Выберите категорию:")
	for i, cat := range validCategories {
		fmt.Printf("%d. %s\n", i+1, cat)
	}
	fmt.Print("Введите номер (1-4): ")
	scanner.Scan()
	choice, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || choice < 1 || choice > len(validCategories) {
		fmt.Println("Неверный выбор. Используется категория по умолчанию: 'работа'.")
		return CategoryWork
	}
	return validCategories[choice-1]
}

func selectPriority(scanner *bufio.Scanner) string {
	fmt.Println("Выберите приоритет:")
	for i, p := range validPriorities {
		fmt.Printf("%d. %s\n", i+1, p)
	}
	fmt.Print("Введите номер (1-3): ")
	scanner.Scan()
	choice, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil || choice < 1 || choice > len(validPriorities) {
		fmt.Println("Неверный выбор. Используется приоритет: 'средний'.")
		return PriorityMedium
	}
	return validPriorities[choice-1]
}

func inputDate(scanner *bufio.Scanner, prompt string) time.Time {
	fmt.Print(prompt + " (ДД-ММ-ГГГГ): ")
	scanner.Scan()
	dateStr := strings.TrimSpace(scanner.Text())
	if dateStr == "" {
		fmt.Println("Дата не указана. Используется сегодня.")
		return time.Now().UTC()
	}
	t, err := time.Parse("02-01-2006", dateStr)
	if err != nil {
		fmt.Println("Неверный формат даты. Используется сегодня.")
		return time.Now().UTC()
	}
	return t
}

func (app *App) addTask(scanner *bufio.Scanner) {
	if app.currentUser == nil {
		fmt.Println("Ошибка: пользователь не загружен.")
		return
	}

	fmt.Print("Введите название задачи: ")
	scanner.Scan()
	title := strings.TrimSpace(scanner.Text())
	if title == "" {
		fmt.Println("Название не может быть пустым.")
		return
	}

	category := selectCategory(scanner)
	priority := selectPriority(scanner)
	createdAt := time.Now().UTC()
	deadline := inputDate(scanner, "Введите срок выполнения")

	task := Task{
		ID:        app.currentUser.nextID,
		Title:     title,
		Category:  category,
		Status:    StatusPending,
		CreatedAt: createdAt,
		Deadline:  deadline,
		Priority:  priority,
	}

	app.currentUser.Tasks = append(app.currentUser.Tasks, task)
	app.currentUser.nextID++
	app.users[app.currentUser.Username] = *app.currentUser
	app.saveUsers()
	fmt.Println("Задача добавлена!")
}

func (app *App) updateTaskStatus(scanner *bufio.Scanner) {
	if app.currentUser == nil || len(app.currentUser.Tasks) == 0 {
		fmt.Println("Нет задач.")
		return
	}

	app.listTasks()
	fmt.Print("Введите ID задачи: ")
	scanner.Scan()
	idStr := strings.TrimSpace(scanner.Text())
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Println("Неверный ID.")
		return
	}

	for i := range app.currentUser.Tasks {
		if app.currentUser.Tasks[i].ID == id {
			fmt.Println("Текущий статус:", app.currentUser.Tasks[i].Status)
			fmt.Println("Выберите новый статус:")
			for i, s := range validStatuses {
				fmt.Printf("%d. %s\n", i+1, s)
			}
			fmt.Print("Номер (1-3): ")
			scanner.Scan()
			choice, _ := strconv.Atoi(strings.TrimSpace(scanner.Text()))
			if choice >= 1 && choice <= len(validStatuses) {
				app.currentUser.Tasks[i].Status = validStatuses[choice-1]
				app.users[app.currentUser.Username] = *app.currentUser
				app.saveUsers()
				fmt.Println("Статус обновлён!")
			} else {
				fmt.Println("Неверный выбор.")
			}
			return
		}
	}
	fmt.Println("Задача не найдена.")
}

func (app *App) listTasks() {
	if app.currentUser == nil || len(app.currentUser.Tasks) == 0 {
		fmt.Println("Список задач пуст.")
		return
	}

	tasks := make([]Task, len(app.currentUser.Tasks))
	copy(tasks, app.currentUser.Tasks)
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].Deadline.Before(tasks[j].Deadline)
	})

	fmt.Println("\n=== Ваши задачи ===")
	for _, t := range tasks {
		fmt.Printf("ID: %d | %s\n", t.ID, t.Title)
		fmt.Printf("    Категория: %s | Приоритет: %s | Статус: %s\n", t.Category, t.Priority, t.Status)
		fmt.Printf("    Создано: %s | Дедлайн: %s\n",
			t.CreatedAt.Format("02-01-2006"),
			t.Deadline.Format("02-01-2006"))
		fmt.Println()
	}
}

func (app *App) showNotifications() {
	if app.currentUser == nil || len(app.currentUser.Tasks) == 0 {
		fmt.Println("Нет задач.")
		return
	}

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	var upcoming, overdue []Task

	for _, t := range app.currentUser.Tasks {
		if t.Status == StatusCompleted {
			continue
		}

		deadlineDay := time.Date(t.Deadline.Year(), t.Deadline.Month(), t.Deadline.Day(), 0, 0, 0, 0, time.UTC)

		if deadlineDay.Before(today) {
			overdue = append(overdue, t)
		} else if deadlineDay.Equal(today) {
			upcoming = append(upcoming, t)
		}
	}

	if len(overdue) > 0 {
		fmt.Println("\n=== ПРОСРОЧЕННЫЕ ЗАДАЧИ ===")
		for _, t := range overdue {
			fmt.Printf("  [%s] %s (до %s)\n", t.Priority, t.Title, t.Deadline.Format("02-01-2006"))
		}
	}

	if len(upcoming) > 0 {
		fmt.Println("\n=== ПРЕДСТОЯЩИЕ ЗАДАЧИ ===")
		for _, t := range upcoming {
			fmt.Printf("  [%s] %s (до %s)\n", t.Priority, t.Title, t.Deadline.Format("02-01-2006"))
		}
	}

	if len(overdue) == 0 && len(upcoming) == 0 {
		fmt.Println("Нет предстоящих или просроченных задач.")
	}
}
