package routes

import (
	"time"

	"lost-found-server/internal/app"
	"lost-found-server/internal/config"
	"lost-found-server/internal/controllers"
	"lost-found-server/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, a *app.App, cfg config.Config) {
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8080", "http://127.0.0.1:8080"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", controllers.Health)

	authCtl := &controllers.AuthController{App: a}
	postCtl := &controllers.PostController{App: a}
	adminCtl := &controllers.AdminController{App: a}
	chatCtl := &controllers.ChatController{App: a}
	userCtl := &controllers.UserController{App: a}

	api := r.Group("/api")
	{
		api.POST("/auth/register", authCtl.Register)
		api.POST("/auth/login", authCtl.Login)
		api.GET("/auth/me", middleware.AuthRequired(a), authCtl.Me)

		api.GET("/users/:id", middleware.AuthRequired(a), userCtl.GetPublic)

		api.GET("/posts", middleware.AuthRequired(a), postCtl.List)
		api.POST("/posts", middleware.AuthRequired(a), postCtl.Create)
		api.GET("/posts/:id", middleware.AuthRequired(a), postCtl.Get)
		api.PUT("/posts/:id", middleware.AuthRequired(a), postCtl.Update)
		api.DELETE("/posts/:id", middleware.AuthRequired(a), postCtl.Delete)

		api.GET("/chats/rooms", middleware.AuthRequired(a), chatCtl.ListRooms)
		api.GET("/chats/messages", middleware.AuthRequired(a), chatCtl.ListMessages)
		api.POST("/chats/messages", middleware.AuthRequired(a), chatCtl.SendMessage)

		admin := api.Group("/admin", middleware.AuthRequired(a), middleware.AdminOnly())
		{
			admin.GET("/users", adminCtl.ListUsers)
			admin.POST("/users", adminCtl.CreateUser)
			admin.PATCH("/users/:id", adminCtl.UpdateUser)
			admin.DELETE("/users/:id", adminCtl.DeleteUser)

			admin.GET("/posts", adminCtl.ListPosts)
		}
	}
}
