package main

import (
	"demo-golang-stock/api"
	"demo-golang-stock/db"

	"github.com/gin-gonic/gin"
)

func main() {
	db.ConnectDB()
	// db.Migrate()
	
	r := gin.Default()

	// r.GET("/ping", func(c *gin.Context) {
	// 	c.JSON(http.StatusOK, gin.H{
	// 		"message": "pong",
	// 	})
	// })

	api.Setup(r)

	r.Run() // listen and serve on 0.0.0.0:8080
}
