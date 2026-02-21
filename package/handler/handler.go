package handler

import (
	"todo/package/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	services *service.Service
}

func NewHandler(services *service.Service) *Handler {
	return &Handler{services: services}
}

func (h *Handler) InitRoutes() *gin.Engine {
	router := gin.New()
	auth := router.Group("/auth")
	{
		auth.POST("/sign-up", h.signUp)
		auth.POST("/sign-in", h.signIn)
	}
	api := router.Group("/api", h.userIdentity)
	{
		lists := api.Group("/lists")
		{
			lists.POST("/", h.createList)      // создать список
			lists.GET("/", h.getAllLists)      // получить все списки
			lists.GET("/:id", h.getListById)   // получить список по ид
			lists.PUT("/:id", h.updateList)    // обновить список по ид
			lists.DELETE("/:id", h.deleteList) // удалить
			items := lists.Group("/:id/items")
			{
				items.POST("/", h.createItem) // create a task
				items.GET("/", h.getAllItems) // get all tasks
			}
		}
		items := api.Group("/items")
		{
			items.GET("/:id", h.getItemById)   // get a task by id
			items.PUT("/:id", h.updateItem)    // update a tsk
			items.DELETE("/:id", h.deleteItem) // delete a task
		}
	}
	return router
}
