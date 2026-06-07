package routes

import (
	"logistic-system/config"
	"logistic-system/handlers"
	"logistic-system/middleware"
	"logistic-system/services"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine, svc *services.Service, cfg *config.Config) {
	cargoHandler := handlers.NewCargoHandler(svc)
	vehicleHandler := handlers.NewVehicleHandler(svc)
	routeHandler := handlers.NewRouteHandler(svc)
	userHandler := handlers.NewUserHandler(svc)

	// ========== СТАТИКА И ШАБЛОНЫ ==========
	r.LoadHTMLGlob("templates/*.html")
	r.Static("/static", "./static")

	// ========== ПУБЛИЧНЫЕ МАРШРУТЫ (без авторизации) ==========
	r.GET("/login", handlers.ServeLogin)
	r.POST("/login", handlers.Login(svc))
	r.GET("/logout", handlers.Logout)

	// ========== СТРАНИЦЫ HTML (с авторизацией) ==========
	r.GET("/", handlers.RedirectToLogin)
	r.GET("/admin", middleware.AuthMiddleware("Administrator"), handlers.ServeAdmin)
	r.GET("/logistician", middleware.AuthMiddleware("Logistician"), handlers.ServeLogistician)
	r.GET("/driver", middleware.AuthMiddleware("Driver"), handlers.ServeDriver)

	// ========== API МАРШРУТЫ ==========
	api := r.Group("/api")
	api.Use(middleware.APIAuthMiddleware)
	{
		// Грузы
		api.GET("/cargo", cargoHandler.GetCargoList)
		api.POST("/cargo", middleware.RoleMiddleware("Administrator", "Logistician"), cargoHandler.CreateCargo)
		api.PUT("/cargo/:id/status", middleware.RoleMiddleware("Driver", "Administrator", "Logistician"), cargoHandler.UpdateCargoStatus)
		api.DELETE("/cargo/:id", middleware.RoleMiddleware("Administrator", "Logistician"), cargoHandler.DeleteCargo)

		// Транспортные средства
		api.GET("/vehicles", vehicleHandler.GetVehicles)
		api.POST("/vehicles", middleware.RoleMiddleware("Administrator", "Logistician"), vehicleHandler.CreateVehicle)
		api.PUT("/vehicles/:id/status", middleware.RoleMiddleware("Administrator", "Logistician"), vehicleHandler.UpdateVehicleStatus)
		api.DELETE("/vehicles/:id", middleware.RoleMiddleware("Administrator", "Logistician"), vehicleHandler.DeleteVehicle)

		// Маршруты
		api.GET("/routes", routeHandler.GetRoutes)
		api.POST("/routes", middleware.RoleMiddleware("Administrator", "Logistician"), routeHandler.CreateRoute)
		api.PUT("/routes/:id/confirm", middleware.RoleMiddleware("Administrator", "Logistician"), routeHandler.ConfirmRoute)
		api.DELETE("/routes/:id", middleware.RoleMiddleware("Administrator", "Logistician"), routeHandler.DeleteRoute)

		// Пользователи (только администратор)
		api.GET("/users", middleware.RoleMiddleware("Administrator"), userHandler.GetUsers)
		api.POST("/users", middleware.RoleMiddleware("Administrator"), userHandler.CreateUser)
		api.DELETE("/users/:id", middleware.RoleMiddleware("Administrator"), userHandler.DeleteUser)
		api.GET("/me", userHandler.GetCurrentUser)
	}
}
