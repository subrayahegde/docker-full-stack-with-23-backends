package main

import (
	"context"
	"log"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Product struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	CreatedAt   time.Time `json:"created_at"`
}

var db *pgxpool.Pool

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set")
	}

	var err error
	db, err = pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer db.Close()

	app := fiber.New()

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3000",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	api := app.Group("/api/products")
	api.Get("/", getProducts)
	api.Get("/:id", getProduct)
	api.Post("/", createProduct)
	api.Put("/:id", updateProduct)
	api.Delete("/:id", deleteProduct)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	log.Fatal(app.Listen(":" + port))
}

func getProducts(c *fiber.Ctx) error {
	rows, err := db.Query(context.Background(), "SELECT id, name, COALESCE(description, ''), price, created_at FROM products ORDER BY id ASC")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer rows.Close()

	products := []Product{}
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.CreatedAt); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		products = append(products, p)
	}
	return c.JSON(products)
}

func getProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	var p Product
	err := db.QueryRow(context.Background(),
		"SELECT id, name, COALESCE(description, ''), price, created_at FROM products WHERE id=$1", id).
		Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.CreatedAt)

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Product not found"})
	}
	return c.JSON(p)
}

func createProduct(c *fiber.Ctx) error {
	p := new(Product)
	if err := c.BodyParser(p); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	err := db.QueryRow(context.Background(),
		"INSERT INTO products (name, description, price) VALUES ($1, $2, $3) RETURNING id, created_at",
		p.Name, p.Description, p.Price).Scan(&p.ID, &p.CreatedAt)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(p)
}

func updateProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	p := new(Product)
	if err := c.BodyParser(p); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	res, err := db.Exec(context.Background(),
		"UPDATE products SET name=$1, description=$2, price=$3 WHERE id=$4",
		p.Name, p.Description, p.Price, id)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if res.RowsAffected() == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Product not found"})
	}
	return c.JSON(fiber.Map{"message": "Product updated successfully"})
}

func deleteProduct(c *fiber.Ctx) error {
	id := c.Params("id")
	res, err := db.Exec(context.Background(), "DELETE FROM products WHERE id=$1", id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if res.RowsAffected() == 0 {
		return c.Status(404).JSON(fiber.Map{"error": "Product not found"})
	}
	return c.SendStatus(204)
}
