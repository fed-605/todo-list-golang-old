package repository

import (
	"fmt"
	"strings"
	todo4 "todo"

	"github.com/jmoiron/sqlx"
)

type todoItemPostgres struct {
	db *sqlx.DB
}

func NewTodoItemPostgres(db *sqlx.DB) *todoItemPostgres {
	return &todoItemPostgres{
		db: db,
	}
}

func (r *todoItemPostgres) Create(listId int, item todo4.TodoItem) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	var itemId int

	createItemQuery := fmt.Sprintf("INSERT INTO %s(title,description) VALUES ($1,$2) RETURNING id", todoItemsTable)
	row := tx.QueryRow(createItemQuery, item.Title, item.Description)
	if err = row.Scan(&itemId); err != nil {
		tx.Rollback()
		return 0, err

	}
	createListsItemsQuery := fmt.Sprintf("INSERT INTO %s(list_id,item_id) VALUES ($1,$2) RETURNING id", listsItemsTable)
	_, err = tx.Exec(createListsItemsQuery, listId, itemId)
	if err != nil {
		tx.Rollback()
		return 0, err

	}
	return itemId, tx.Commit()

}

func (r *todoItemPostgres) GetAll(userId, listId int) ([]todo4.TodoItem, error) {
	var items []todo4.TodoItem
	query := fmt.Sprintf("SELECT ti.id,ti.title,ti.description,ti.done FROM %s ti JOIN %s li ON ti.id = li.item_id JOIN %s ul ON ul.list_id = li.list_id WHERE li.list_id = $1 AND ul.user_id = $2", todoItemsTable, listsItemsTable, userListsTable)
	if err := r.db.Select(&items, query, listId, userId); err != nil {
		return nil, err
	}
	return items, nil
}

func (r *todoItemPostgres) GetById(userId, itemId int) (todo4.TodoItem, error) {
	var item todo4.TodoItem
	query := fmt.Sprintf("SELECT ti.id,ti.title,ti.description,ti.done FROM %s ti JOIN %s li ON ti.id = li.item_id JOIN %s ul ON ul.list_id = li.list_id WHERE ti.id = $1 AND ul.user_id = $2", todoItemsTable, listsItemsTable, userListsTable)
	if err := r.db.Get(&item, query, itemId, userId); err != nil {
		return item, err
	}
	return item, nil
}

func (r *todoItemPostgres) Delete(userId, itemId int) error {
	query := fmt.Sprintf("DELETE FROM %s ti USING %s li, %s ul WHERE ti.id = li.item_id AND li.list_id = ul.list_id AND ul.user_id  = $1 AND ti.id = $2", todoItemsTable, listsItemsTable, userListsTable)
	_, err := r.db.Exec(query, userId, itemId)
	return err
}

func (r *todoItemPostgres) Update(userId, itemId int, input todo4.UpdateItemInput) error {
	setValues := make([]string, 0)
	args := make([]interface{}, 0)
	argId := 1
	if input.Title != nil {
		setValues = append(setValues, fmt.Sprintf("title=$%d", argId))
		args = append(args, *input.Title)
		argId++
	}
	if input.Description != nil {
		setValues = append(setValues, fmt.Sprintf("description=$%d", argId))
		args = append(args, *input.Description)
		argId++
	}
	if input.Done != nil {
		setValues = append(setValues, fmt.Sprintf("done=$%d", argId))
		args = append(args, *input.Done)
		argId++
	}
	setQuery := strings.Join(setValues, ", ")

	query := fmt.Sprintf(
		"UPDATE %s ti SET %s FROM %s li, %s ul WHERE ti.id = li.item_id AND li.list_id = ul.list_id AND ul.user_id = $%d AND ti.id = $%d",
		todoItemsTable,
		setQuery,
		listsItemsTable,
		userListsTable,
		argId,
		argId+1,
	)
	args = append(args, userId, itemId)

	_, err := r.db.Exec(query, args...)
	return err
}
