package main

import (
	"LR5/db"
	"LR5/handlers"
	"log"
	"net/http"
)

func main() {
	db.Connect()

	http.HandleFunc("/", handlers.ListPlants)
	http.HandleFunc("/add", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.AddPlantForm(w, r)
		} else {
			handlers.AddPlant(w, r)
		}
	})
	http.HandleFunc("/edit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			handlers.EditPlantForm(w, r)
		} else {
			handlers.EditPlant(w, r)
		}
	})
	http.HandleFunc("/delete", handlers.DeletePlant)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
