package api

import (
	"demo-golang-stock/db"
	"demo-golang-stock/interceptor"
	"demo-golang-stock/model"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)



func SetupAuthenAPI(router *gin.Engine) {
	authenAPI := router.Group("api/v1")
	{
		authenAPI.POST("/login",login)
		authenAPI.POST("/register", register)
	}
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func login(c *gin.Context) {
	var user model.User

	if c.ShouldBind(&user) == nil {
		var queryUser model.User
		if err := db.Conn.First(&queryUser, "username = ?", user.Username).Error; err != nil {
			c.JSON(http.StatusOK, gin.H{"result": "nok", "error": err})
		}else if checkPasswordHash(user.Password, queryUser.Password) == false {
			c.JSON(http.StatusOK, gin.H{"result": "nok", "error": "invalid password"})
		}else{

			token := interceptor.JwtSign(queryUser)
			c.JSON(http.StatusOK, gin.H{"result": "ok", "token": token})
		}
	}else{
		c.JSON(http.StatusOK, gin.H{"status": "unable to bind data"})
	}
}

func register(c *gin.Context) {
	var user model.User
	if c.ShouldBind(&user) == nil {
		user.Password, _ = hashPassword(user.Password)
		user.CreatedAt = time.Now()
		if err := db.Conn.Create(&user).Error; err != nil {
			c.JSON(http.StatusOK, gin.H{"result": "nok", "error": err})
		}else{
			c.JSON(http.StatusOK, gin.H{"result": "ok", "data": user})
		}
	}else{
		c.JSON(http.StatusUnauthorized, gin.H{"status": "unable to bind data"})
	}
}