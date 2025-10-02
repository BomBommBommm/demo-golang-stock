package api

import (
	"demo-golang-stock/interceptor"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupProductAPI(router *gin.Engine) {
	productAPI := router.Group("api/v1")
	{
		productAPI.GET("/product", interceptor.JwtVerify, getProduct)
		productAPI.POST("/product", createProduct)
	}
}

func getProduct(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"result": "Get Product",
		"username": c.GetString("jwt_username"),
		"level": c.GetString("jwt_level"),
	})
}
func createProduct(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"result": "Create Product"})
}