package main

import (
	"belajar-go/controller"
	"database/sql"
	"fmt"
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func main() {
	var err error

	dsn := "portfol2_tcsa:tcsunda@123@tcp(195.88.211.74:3306)/portfol2_tcsunda"

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal("Gagal konek database:", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("Database tidak merespon:", err)
	}

	// ⚠️ PENTING: Sambungkan koneksi DB ke package controller
	controller.SetDB(db)

	r := gin.Default()
	r.Use(cors.Default())

	api := r.Group("/api/items")
	{
		api.GET("", controller.GetItems)
		api.POST("", controller.CreateItem)
		api.PUT("/:id", controller.UpdateItem)
		api.DELETE("/:id", controller.DeleteItem)
	}

	fmt.Println("Server Gin3 jalan di http://localhost:8080")
	r.Run(":8080")
}
