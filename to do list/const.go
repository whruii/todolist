package main

const (
	CategoryWork      = "работа"
	CategoryShopping  = "покупки"
	CategoryHousehold = "дела по дому"
	CategoryMeetings  = "встречи"
)

var validCategories = []string{CategoryWork, CategoryShopping, CategoryHousehold, CategoryMeetings}

const (
	PriorityLow    = "низкий"
	PriorityMedium = "средний"
	PriorityHigh   = "высокий"
)

var validPriorities = []string{PriorityLow, PriorityMedium, PriorityHigh}

const (
	StatusPending   = "в ожидании"
	StatusProgress  = "выполняется"
	StatusCompleted = "завершена"
)

var validStatuses = []string{StatusPending, StatusProgress, StatusCompleted}

const usersFile = "users.json"
