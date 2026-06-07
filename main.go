package main

import (
	"log"
	"logistic-system/config"
	"logistic-system/database"
	"logistic-system/routes"
	"logistic-system/services"

	"github.com/gin-gonic/gin"
)

func main() {
	gin.SetMode(gin.ReleaseMode)

	// Загрузка конфигурации
	cfg := config.LoadConfig()

	// Подключение к БД
	db, err := database.NewDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Создание сервиса (бизнес-логика)
	svc := services.NewService(db)

	// Создание роутера
	r := gin.Default()

	// Настройка маршрутов
	routes.SetupRoutes(r, svc, cfg)

	// Запуск сервера
	r.Run(":" + cfg.ServerPort)
}
