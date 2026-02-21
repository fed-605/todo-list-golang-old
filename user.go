package todo4

// бинды нужны для валидации  полей :
// Если клиент отправил JSON без этих полей,
// Gin сам вернёт ошибку (обычно 400 Bad Request) и не будет даже вызывать твой хендлер.

type User struct {
	Id       int    `json:"-" db:"id"`
	Name     string `json:"name" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
