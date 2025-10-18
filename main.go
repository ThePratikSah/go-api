package main

import (
	"log"

	"github.com/ThePratikSah/goapi/database"
	"github.com/ThePratikSah/goapi/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	db, err := database.NewDatabase()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatal(err)
	}

	// register root route
	routes.RegisterRoutes(r, db)

	// Start the server
	log.Println("Server started on :8080")
	if err := r.Run(); err != nil {
		log.Fatalf("could not start server: %v", err)
	}
}
