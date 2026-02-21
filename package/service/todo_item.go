package service

import (
	todo4 "todo"
	"todo/package/repository"
)

type TodoItemService struct {
	repo      repository.TodoItem
	listsRepo repository.TodoList
}

func NewTodoItemService(repo repository.TodoItem, listRepo repository.TodoList) *TodoItemService {
	return &TodoItemService{
		repo:      repo,
		listsRepo: listRepo,
	}
}

func (s *TodoItemService) Create(userId, listId int, item todo4.TodoItem) (int, error) {
	// check for our list for existence
	_, err := s.listsRepo.GetListById(userId, listId)
	if err != nil {
		return 0, err
	}
	return s.repo.Create(listId, item)

}

func (s *TodoItemService) GetAll(userId, listId int) ([]todo4.TodoItem, error) {
	return s.repo.GetAll(userId, listId)
}

func (s *TodoItemService) GetById(userId, itemId int) (todo4.TodoItem, error) {
	return s.repo.GetById(userId, itemId)
}

func (s *TodoItemService) Delete(userId, itemId int) error {
	return s.repo.Delete(userId, itemId)
}
func (s *TodoItemService) Update(userId, itemId int, input todo4.UpdateItemInput) error {
	if err := input.Validate(); err != nil {
		return err
	}
	return s.repo.Update(userId, itemId, input)
}
