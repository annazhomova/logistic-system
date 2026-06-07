package handlers

import (
	"logistic-system/models"
	"logistic-system/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CargoHandler struct {
	service *services.Service
}

func NewCargoHandler(s *services.Service) *CargoHandler {
	return &CargoHandler{service: s}
}

func (h *CargoHandler) GetCargoList(c *gin.Context) {
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")
	userIDInt := userID.(int)

	var list []models.Cargo
	var err error

	switch role {
	case "Administrator", "Logistician":
		list, err = h.service.GetAllCargo()
	case "Driver":
		list, err = h.service.GetCargoByDriverID(userIDInt)
	default:
		c.JSON(http.StatusForbidden, gin.H{"error": "Неизвестная роль"})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}

func (h *CargoHandler) CreateCargo(c *gin.Context) {
	var cargo models.Cargo
	if err := c.ShouldBindJSON(&cargo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат"})
		return
	}
	if err := h.service.CreateCargo(cargo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Груз добавлен"})
}

func (h *CargoHandler) UpdateCargoStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат"})
		return
	}
	if err := h.service.UpdateCargoStatus(id, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Статус обновлён"})
}

func (h *CargoHandler) DeleteCargo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}
	if err := h.service.DeleteCargo(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Груз удалён"})
}
