package main

import (
	"fmt"
	"subscription-manage/config"
	"subscription-manage/database"
	"subscription-manage/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	config.InitEnv()
	config.InitDatabase()

	database.MigrateDatabase()

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "*",
	}))

	prefix := "/api/v1"

	routes.ApiRoutes(app, prefix)

	port := 9000
	fmt.Printf("Server running in port %d...\n", port)
	err := app.Listen(fmt.Sprintf(":%d", port))
	if err != nil {
		panic(err)
	}

}
