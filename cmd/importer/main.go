package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// Article matches the structure of the JSON data
type Article struct {
	ID              string   `json:"id"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	URL             string   `json:"url"`
	PublicationDate string   `json:"publication_date"`
	SourceName      string   `json:"source_name"`
	Category        []string `json:"category"`
	RelevanceScore  float64  `json:"relevance_score"`
	Latitude        float64  `json:"latitude"`
	Longitude       float64  `json:"longitude"`
}

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default environment variables")
	}

	// --- 1. Read the JSON data file ---
	jsonFile, err := os.Open("resources/news_data.json")
	if err != nil {
		log.Fatalf("Failed to open news_data.json: %v", err)
	}
	defer jsonFile.Close()

	byteValue, _ := ioutil.ReadAll(jsonFile)

	var articles []Article
	if err := json.Unmarshal(byteValue, &articles); err != nil {
		log.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	// Convert the articles slice back to a JSON string for the stored procedure
	articlesJSON, err := json.Marshal(articles)
	if err != nil {
		log.Fatalf("Failed to marshal articles to JSON: %v", err)
	}

	// --- 2. Connect to the database ---
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatalf("Failed to open database connection: %v", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Successfully connected to the database.")

	// --- 3. Apply the schema migration ---
	migration, err := ioutil.ReadFile("migrations/001_initial_schema.sql")
	if err != nil {
		log.Fatalf("Failed to read migration file: %v", err)
	}

	if _, err := db.ExecContext(context.Background(), string(migration)); err != nil {
		// We don't fail here, as the schema might already exist.
		// A proper migration tool would handle this better.
		log.Printf("Could not apply migration (might already exist): %v", err)
	} else {
		log.Println("Database schema migration applied successfully.")
	}

	// --- 4. Call the stored procedure to insert data ---
	// The stored procedure `insert_articles_batch` expects a single JSONB argument.
	_, err = db.ExecContext(context.Background(), "SELECT insert_articles_batch($1)", string(articlesJSON))
	if err != nil {
		log.Fatalf("Failed to execute stored procedure: %v", err)
	}

	log.Printf("Successfully inserted/updated %d articles into the database.", len(articles))
}
