package main

import (
	"logistic-system/config"
	"logistic-system/database"
	"logistic-system/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)

	cfg := config.LoadConfig()
	database.InitDB(cfg)
	defer database.DB.Close()

	r := gin.Default()

	r.LoadHTMLGlob("templates/*.html")
	r.Static("/static", "./static")

	// Публичные маршруты
	r.GET("/login", handlers.ServeLogin)
	r.POST("/login", handlers.Login(database.DB))
	r.GET("/logout", handlers.Logout)

	// Страницы
	r.GET("/", handlers.RedirectToLogin)
	r.GET("/admin", handlers.AuthMiddleware("Administrator"), handlers.ServeAdmin)
	r.GET("/logistician", handlers.AuthMiddleware("Logistician"), handlers.ServeLogistician)
	r.GET("/driver", handlers.AuthMiddleware("Driver"), handlers.ServeDriver)

	// API
	api := r.Group("/api")
	api.Use(handlers.APIAuthMiddleware())
	{
		api.GET("/me", handlers.GetCurrentUser)

		// Грузы
		api.GET("/cargo", handlers.GetCargoList(database.DB))
		api.POST("/cargo", handlers.RoleMiddleware("Administrator", "Logistician"), handlers.CreateCargo(database.DB))
		api.PUT("/cargo/:id/status", handlers.RoleMiddleware("Driver", "Administrator", "Logistician"), handlers.UpdateCargoStatus(database.DB))
		api.DELETE("/cargo/:id", handlers.RoleMiddleware("Administrator", "Logistician"), handlers.DeleteCargo(database.DB))

		// Маршруты
		api.GET("/routes", handlers.GetRoutes(database.DB))
		api.POST("/routes", handlers.RoleMiddleware("Administrator", "Logistician"), handlers.CreateRoute(database.DB))
		api.PUT("/routes/:id/confirm", handlers.RoleMiddleware("Administrator", "Logistician"), handlers.ConfirmRoute(database.DB))
		api.DELETE("/routes/:id", handlers.RoleMiddleware("Administrator", "Logistician"), handlers.DeleteRoute(database.DB))

		// ТС
		api.GET("/vehicles", handlers.GetVehicles(database.DB))
		api.POST("/vehicles", handlers.RoleMiddleware("Administrator", "Logistician"), handlers.CreateVehicle(database.DB))
		api.PUT("/vehicles/:id/status", handlers.RoleMiddleware("Administrator", "Logistician"), handlers.UpdateVehicleStatus(database.DB))
		api.DELETE("/vehicles/:id", handlers.RoleMiddleware("Administrator", "Logistician"), handlers.DeleteVehicle(database.DB))

		// Пользователи
		api.GET("/users", handlers.RoleMiddleware("Administrator"), handlers.GetUsers(database.DB))
		api.POST("/users", handlers.RoleMiddleware("Administrator"), handlers.CreateUser(database.DB))
		api.DELETE("/users/:id", handlers.RoleMiddleware("Administrator"), handlers.DeleteUser(database.DB))
	}

	r.Run(":" + cfg.ServerPort)
}
