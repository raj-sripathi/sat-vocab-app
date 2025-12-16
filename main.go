package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// .env file is optional, so just log the info
		fmt.Println("No .env file found, using environment variables")
	} else {
		fmt.Println("Loaded configuration from .env file")
	}

	// Initialize database
	db, err := NewDatabase("sat_vocab.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Insert SAT words if database is empty
	count, err := db.GetWordCount()
	if err != nil {
		log.Fatalf("Failed to get word count: %v", err)
	}

	if count == 0 {
		fmt.Println("Initializing database with SAT words...")
		if err := db.InsertWords(SATWords); err != nil {
			log.Fatalf("Failed to insert words: %v", err)
		}
		fmt.Printf("Inserted %d SAT words\n", len(SATWords))
	} else {
		fmt.Printf("Database already contains %d words\n", count)
	}

	// Initialize LLM client
	llm := NewLLMClient()

	// Check for API key
	if os.Getenv("OPENAI_API_KEY") == "" {
		fmt.Println("\n⚠️  WARNING: OPENAI_API_KEY is not set!")
		fmt.Println("Option 1: Create a .env file with: OPENAI_API_KEY=your-api-key")
		fmt.Println("Option 2: Export it with: export OPENAI_API_KEY='your-api-key'")
		fmt.Println("Get an API key from: https://platform.openai.com/api-keys")
		fmt.Println("\nThe application will not work without an API key.\n")
	}

	// Create app
	app := NewApp(db, llm)

	// Preload the first question for faster initial load
	fmt.Println("Preloading first question...")
	go app.preloadNextQuestion()

	// Set up routes
	http.HandleFunc("/", app.HandleHome)
	http.HandleFunc("/api/question", app.HandleGetQuestion)
	http.HandleFunc("/api/submit", app.HandleSubmitAnswer)
	http.HandleFunc("/api/progress", app.HandleGetProgress)

	// Serve static files
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Start server
	port := "8080"
	fmt.Printf("\n🚀 SAT Vocabulary Practice App running at http://localhost:%s\n\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
