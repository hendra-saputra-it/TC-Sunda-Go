package controller

import (
	"belajar-go/models"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

// Menampung instance database
var db *sql.DB

// SetDB digunakan untuk menginstansiasi koneksi dari main.go
func SetDB(database *sql.DB) {
	db = database
}

// --- Handlers ---

func GetItems(c *gin.Context) {
	if db == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Koneksi database belum diinisialisasi"})
		return
	}

	rows, err := db.Query("SELECT ITEM_ID, ITEM_NAME, PRICE FROM ITEM_MASTER")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	// Inisialisasi slice kosong agar jika data 0, JSON return [] bukan null
	items := []models.Item{}

	for rows.Next() {
		var item models.Item
		if err := rows.Scan(&item.ItemID, &item.ItemName, &item.Price); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		items = append(items, item)
	}

	// Cek error setelah perulangan selesai
	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, items)
}

func CreateItem(c *gin.Context) {
	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "INSERT INTO ITEM_MASTER (ITEM_ID, ITEM_NAME, PRICE) VALUES (?, ?, ?)"
	_, err := db.Exec(query, item.ItemID, item.ItemName, item.Price)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, item)
}

func UpdateItem(c *gin.Context) {
	id := c.Param("id")

	var item models.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "UPDATE ITEM_MASTER SET ITEM_NAME = ?, PRICE = ? WHERE ITEM_ID = ?"
	res, err := db.Exec(query, item.ItemName, item.Price, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item tidak ditemukan"})
		return
	}

	item.ItemID = id
	c.JSON(http.StatusOK, item)
}

func DeleteItem(c *gin.Context) {
	id := c.Param("id")

	query := "DELETE FROM ITEM_MASTER WHERE ITEM_ID = ?"
	res, err := db.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item berhasil dihapus.."})
}
