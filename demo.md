```go
package config

import (
	"fmt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	database, err := gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect database!")
	}
	DB = database
	fmt.Println("✅ Database connected successfully")
}
```

```go
package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"go-gin-crud/config"
	"go-gin-crud/models"
)

// POST /users
func CreateUser(c *gin.Context) {
	var input models.User

	// Lấy dữ liệu text
	input.Name = c.PostForm("name")
	input.Email = c.PostForm("email")
	password := c.PostForm("password")
	dobStr := c.PostForm("dob")

	if input.Name == "" || input.Email == "" || password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing required fields"})
		return
	}

	// Parse DOB
	if dobStr != "" {
		dob, err := time.Parse("2006-01-02", dobStr)
		if err == nil {
			input.DOB = dob
		}
	}

	// Hash password
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	input.Password = string(hash)

	// Upload file (nếu có)
	file, err := c.FormFile("avatar")
	if err == nil {
		os.MkdirAll("uploads", os.ModePerm)
		filename := fmt.Sprintf("avatar_%d%s", time.Now().Unix(), filepath.Ext(file.Filename))
		path := filepath.Join("uploads", filename)
		if err := c.SaveUploadedFile(file, path); err == nil {
			input.Avatar = "/" + path
		}
	}

	// Save DB
	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email already exists"})
		return
	}

	c.JSON(http.StatusOK, input)
}

// GET /users
func GetUsers(c *gin.Context) {
	var users []models.User
	config.DB.Find(&users)
	c.JSON(http.StatusOK, users)
}

// GET /users/:id
func GetUser(c *gin.Context) {
	var user models.User
	id := c.Param("id")

	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// PUT /users/:id
func UpdateUser(c *gin.Context) {
	var user models.User
	id := c.Param("id")

	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	name := c.PostForm("name")
	dobStr := c.PostForm("dob")
	file, _ := c.FormFile("avatar")

	if name != "" {
		user.Name = name
	}
	if dobStr != "" {
		if dob, err := time.Parse("2006-01-02", dobStr); err == nil {
			user.DOB = dob
		}
	}
	if file != nil {
		filename := fmt.Sprintf("avatar_%d%s", time.Now().Unix(), filepath.Ext(file.Filename))
		path := filepath.Join("uploads", filename)
		os.MkdirAll("uploads", os.ModePerm)
		c.SaveUploadedFile(file, path)
		user.Avatar = "/" + path
	}

	config.DB.Save(&user)
	c.JSON(http.StatusOK, user)
}

// DELETE /users/:id
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&models.User{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot delete user"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}

```

```go
package routes

import (
	"github.com/gin-gonic/gin"
	"go-gin-crud/controllers"
)

func UserRoutes(r *gin.Engine) {
	r.POST("/users", controllers.CreateUser)
	r.GET("/users", controllers.GetUsers)
	r.GET("/users/:id", controllers.GetUser)
	r.PUT("/users/:id", controllers.UpdateUser)
	r.DELETE("/users/:id", controllers.DeleteUser)
}

```

```go
package main

import (
	"github.com/gin-gonic/gin"
	"go-gin-crud/config"
	"go-gin-crud/models"
	"go-gin-crud/routes"
)

func main() {
	r := gin.Default()

	// Static file serve (cho avatar)
	r.Static("/uploads", "./uploads")

	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.User{})

	routes.UserRoutes(r)

	r.Run(":8080")
}

```

```go
go mod tidy
go run main.go

```

Middleware JWT auth

Pagination (?page=1&limit=10)

Swagger API docs (swaggo/gin-swagger)

Dockerfile + docker-compose (SQLite → MySQL)

Clean Architecture (services, repository, dto)
JWT Login/Register + validate đầu vào bằng go-playground/validator
