package main

import (
	"log"

	"uas_backend_go/config"
	"uas_backend_go/database"
	"uas_backend_go/route"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {

	// 1️⃣ Load .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// 2️⃣ Load config
	cfg := config.Load()

	// 3️⃣ Connect PostgreSQL
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}

	// ⬇️ TAMBAHAN INI (PENTING)
	// supaya tidak error: declared and not used: db
	_ = db

	// 4️⃣ Create Fiber app
	app := fiber.New()

	// 5️⃣ Middleware
	app.Use(cors.New())
	app.Use(logger.New())

	// 6️⃣ Register Routes
	api := app.Group("/api")
	route.Register(api)

	// 7️⃣ Run server
	log.Println("Server running on port", cfg.AppPort)
	log.Fatal(app.Listen(":" + cfg.AppPort))
}
