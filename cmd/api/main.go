package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/titach/skilltree-api/database"
	"github.com/titach/skilltree-api/routes"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	db, err := database.Connect()
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	log.Println("Database connected successfully!")

	routes.Routes(db)
}