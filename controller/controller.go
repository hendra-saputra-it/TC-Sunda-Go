package controller

import (
	"belajar-go/models"
	"encoding/json"
	"net/http"
)

// 2. Handler function untuk endpoint /api/products
func GetProductsHandler(w http.ResponseWriter, r *http.Request) {
	// Set Header agar browser/React tahu ini adalah data JSON & mengizinkan CORS
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*") // Penting agar tidak terblokir CORS di React!

	// Contoh data dummy
	products := []models.Item{
		{ItemID: "SABUN", ItemName: "Sabun Molto", Price: 15000000},
		{ItemID: "SIKAT", ItemName: "Sikat", Price: 20000000},
		{ItemID: "PEWANGI", ItemName: "Pewangi", Price: 30000000},
		{ItemID: "Kispray", ItemName: "Kispray", Price: 40000000},
		{ItemID: "AIR", ItemName: "Air Mineral", Price: 50000000},
		{ItemID: "test", ItemName: "Air Mineral", Price: 50000000},
	}

	// Ubah data struct Go menjadi format JSON lalu kirim ke Response
	json.NewEncoder(w).Encode(products)
}
