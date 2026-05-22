package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ServeAdmin(c *gin.Context) {
	c.HTML(http.StatusOK, "admin.html", nil)
}

func ServeLogistician(c *gin.Context) {
	c.HTML(http.StatusOK, "logistician.html", nil)
}

func ServeDriver(c *gin.Context) {
	c.HTML(http.StatusOK, "driver.html", nil)
}
