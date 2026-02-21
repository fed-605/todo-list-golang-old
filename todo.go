package todo4

import "errors"

// список задач

type TodoList struct {
	Id          int    `json:"id" db:"id"`                          // id списка
	Title       string `json:"title" binding:"required" db:"title"` // название списка
	Description string `json:"description" db:"description"`        // для чего нужен список
}

//	Это связующая таблица (многие-ко-многим) между пользователем и списками.
//
// какой пользователь имееет доступ к какому списку
type UsersList struct {
	Id     int
	UserId int // айди пользователя

	ListId int // id списка задач
}

// Конкретная задача=
type TodoItem struct {
	Id          int    `json:"id" db:"id"`
	Title       string `json:"title" db:"title" binding:"required"`
	Description string `json:"description" db:"description"`
	Done        bool   `json:"done" db:"done"`
}

// Это тоже связующая таблица, но уже между списками и задачами.
// какая задача находится в каком списке.
type ListsItem struct {
	Id     int
	ListId int // к какому списку относится задача

	ItemId int // id задачи
}

type UpdateListInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

func (i UpdateListInput) Validate() error {
	if i.Title == nil && i.Description == nil {
		return errors.New("invalid update values")
	}
	return nil
}

type UpdateItemInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Done        *bool   `json:"done" db:"done"`
}

func (i UpdateItemInput) Validate() error {
	if i.Title == nil && i.Description == nil && i.Done == nil {
		return errors.New("invalid update values")
	}
	return nil
}
