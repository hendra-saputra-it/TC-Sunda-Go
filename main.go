package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type Item struct {
	ItemID   string  `json:"item_id"`
	ItemName string  `json:"item_name"`
	Price    float64 `json:"price"`
}

// Memory database sementara
var (
	items = []Item{
		{ItemID: "SABUN", ItemName: "Sabun Molto", Price: 15000},
		{ItemID: "SIKAT", ItemName: "Sikat", Price: 20000},
		{ItemID: "PEWANGI", ItemName: "Pewangi", Price: 30000},
		{ItemID: "Kispray", ItemName: "Kispray", Price: 40000},
		{ItemID: "AIR", ItemName: "Air Mineral", Price: 50000},
		{ItemID: "test", ItemName: "Air Mineral", Price: 50000},
	}
	mutex sync.Mutex
)

func handleItems(w http.ResponseWriter, r *http.Request) {
	// 1. Setup Header CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Preflight request untuk CORS
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	// 2. GET API - Ambil semua barang
	if r.Method == http.MethodGet {
		mutex.Lock()
		defer mutex.Unlock()
		json.NewEncoder(w).Encode(items)
		return
	}

	// 3. POST API - Tambah barang baru
	if r.Method == http.MethodPost {
		var newItem Item
		err := json.NewDecoder(r.Body).Decode(&newItem)
		if err != nil {
			http.Error(w, "Data tidak valid", http.StatusBadRequest)
			return
		}

		mutex.Lock()
		items = append(items, newItem)
		mutex.Unlock()

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newItem)
		return
	}

	http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
}

func main() {
	http.HandleFunc("/api/items", handleItems)

	fmt.Println("Server running di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
