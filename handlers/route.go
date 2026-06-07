package handlers

import (
	"logistic-system/models"
	"logistic-system/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RouteHandler struct {
	service *services.Service
}

func NewRouteHandler(s *services.Service) *RouteHandler {
	return &RouteHandler{service: s}
}

func (h *RouteHandler) GetRoutes(c *gin.Context) {
	role, _ := c.Get("role")
	userID, _ := c.Get("user_id")
	userIDInt := userID.(int)

	var list []models.Route
	var err error

	switch role {
	case "Administrator", "Logistician":
		list, err = h.service.GetAllRoutes()
	case "Driver":
		list, err = h.service.GetRoutesByDriverID(userIDInt)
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

func (h *RouteHandler) CreateRoute(c *gin.Context) {
	var r models.Route
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный формат"})
		return
	}
	if err := h.service.CreateRoute(r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Маршрут создан"})
}

func (h *RouteHandler) ConfirmRoute(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}
	if err := h.service.ConfirmRoute(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Маршрут подтверждён"})
}

func (h *RouteHandler) DeleteRoute(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Неверный ID"})
		return
	}
	if err := h.service.DeleteRoute(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Маршрут удалён"})
}
