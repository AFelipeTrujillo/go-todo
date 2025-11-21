package main

import (
	"context"
	"fmt"
	"log"

	"github.com/AFelipeTrujillo/go-todo/db"
	"github.com/AFelipeTrujillo/go-todo/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	client, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err = client.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	fmt.Println("Successfully connected to MongoDB!")

	router := gin.Default()
	routes.SetupRoutes(router, client)

	router.Run(":9999")
}
