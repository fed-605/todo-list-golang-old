package service

import (
	todo4 "todo"
	"todo/package/repository"
)

type Authorization interface {
	CreateUser(user todo4.User) (int, error)
	GenerateToken(username, password string) (string, error)
	ParseToken(token string) (int, error)
}

type TodoList interface {
	Create(userId int, list todo4.TodoList) (int, error)
	GetAll(userId int) ([]todo4.TodoList, error)
	GetListById(userId, listId int) (todo4.TodoList, error)
	Delete(userId, listId int) error
	Update(userId, listId int, input todo4.UpdateListInput) error
}

type TodoItem interface {
	Create(userId, listId int, item todo4.TodoItem) (int, error)
	GetAll(userId, listId int) ([]todo4.TodoItem, error)
	GetById(userId, itemId int) (todo4.TodoItem, error)
	Delete(userId, ItemId int) error
	Update(userId, itemId int, input todo4.UpdateItemInput) error
}

type Service struct {
	Authorization
	TodoList
	TodoItem
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization),
		TodoList:      NewTodoListService(repos.TodoList),
		TodoItem:      NewTodoItemService(repos.TodoItem, repos.TodoList),
	}
}
