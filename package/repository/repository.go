package repository

import (
	todo4 "todo"

	"github.com/jmoiron/sqlx"
)

type Authorization interface {
	CreateUser(user todo4.User) (int, error)
	GetUser(username, password string) (todo4.User, error)
}

type TodoList interface {
	Create(userId int, list todo4.TodoList) (int, error)
	GetAll(userId int) ([]todo4.TodoList, error)
	GetListById(userId, listId int) (todo4.TodoList, error)
	Delete(userId, listId int) error
	Update(userId, listId int, input todo4.UpdateListInput) error
}

type TodoItem interface {
	Create(listId int, item todo4.TodoItem) (int, error)
	GetAll(userId, listId int) ([]todo4.TodoItem, error)
	GetById(userId, itemId int) (todo4.TodoItem, error)
	Delete(userId, itemId int) error
	Update(userId, itemId int, input todo4.UpdateItemInput) error
}

type Repository struct {
	Authorization
	TodoList
	TodoItem
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		TodoList:      NewTodoListPostgres(db),
		TodoItem:      NewTodoItemPostgres(db),
	}
}
