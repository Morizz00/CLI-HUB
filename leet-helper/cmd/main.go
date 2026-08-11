package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Morizz00/leet-helper/scraper"
	"github.com/joho/godotenv"
)

type SolveRequest struct {
	Problem  string `json:"problem"`
	Language string `json:"language"`
}

type SolveResponse struct {
	Success  bool   `json:"success"`
	Code     string `json:"code,omitempty"`
	Error    string `json:"error,omitempty"`
	Language string `json:"language,omitempty"`
}

type Problem struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Language  string    `json:"language"`
	Code      string    `json:"code"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	agent    *scraper.Agent
	problems []Problem
	nextID   = 1
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	if apiKey == "" {
		log.Fatal("API key not found, can't fetch solutions")
	}

	agent = scraper.NewAgent(apiKey)
	problems = make([]Problem, 0)

	http.HandleFunc("/solve", solveHandler)
	http.HandleFunc("/problems", problemsHandler)
	http.HandleFunc("/languages", languagesHandler)
	http.HandleFunc("/health", healthHandler)
	http.Handle("/", http.FileServer(http.Dir("./static/")))

	fmt.Println("Leet-Helper Web Server starting on :8080")
	fmt.Println("API Endpoints:")
	fmt.Println("   POST /solve - Generate solution")
	fmt.Println("   GET /problems - List all problems")
	fmt.Println("   GET /languages - List supported languages")
	fmt.Println("   GET /health - Health check")
	fmt.Println(" Web interface: http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", corsMiddleware(http.DefaultServeMux)))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func solveHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SolveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Problem == "" {
		http.Error(w, "Problem name is required", http.StatusBadRequest)
		return
	}

	if req.Language == "" {
		req.Language = "go"
	}

	code, err := agent.GetSolution(req.Problem, req.Language)
	if err != nil {
		response := SolveResponse{
			Success: false,
			Error:   fmt.Sprintf("Error generating solution: %v", err),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}
	problem := Problem{
		ID:        nextID,
		Name:      req.Problem,
		Language:  req.Language,
		Code:      code,
		CreatedAt: time.Now(),
	}
	problems = append(problems, problem)
	nextID++

	response := SolveResponse{
		Success:  true,
		Code:     code,
		Language: req.Language,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func problemsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(problems)
}

func languagesHandler(w http.ResponseWriter, r *http.Request) {
	languages := []string{"go", "python", "javascript", "java", "cpp", "rust", "ruby", "swift", "kotlin", "php", "typescript", "scala", "haskell", "ocaml", "erlang", "elixir", "clojure", "groovy", "dart"}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(languages)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}
