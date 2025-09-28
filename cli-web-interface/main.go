package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type CLICommand struct {
	Tool    string `json:"tool"`
	Command string `json:"command"`
	Args    string `json:"args"`
}

type CommandResponse struct {
	Output string `json:"output"`
	Error  string `json:"error"`
	Tool   string `json:"tool"`
}

type ToolInfo struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Usage       string `json:"usage"`
	Example     string `json:"example"`
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var tools = map[string]ToolInfo{
	"budget-tracker": {
		Name:        "Budget Tracker",
		Description: "Track your expenses and income",
		Usage:       "budget-tracker [add|list|delete|summary|export] [options]",
		Example:     "budget-tracker add --amount 100 --type expense --category food",
	},
	"codebase-analyzer": {
		Name:        "Codebase Analyzer",
		Description: "Analyze codebase statistics and file information",
		Usage:       "codebase-analyzer [directory]",
		Example:     "codebase-analyzer ./src",
	},
	"git-commit-analyzer": {
		Name:        "Git Commit Analyzer",
		Description: "Analyze git repository commit statistics",
		Usage:       "git-commit-analyzer [directory]",
		Example:     "git-commit-analyzer .",
	},
	"go-reminder": {
		Name:        "Go Reminder",
		Description: "Schedule reminders with notifications",
		Usage:       "go-reminder <time> <message> [priority]",
		Example:     "go-reminder 15:30 'Meeting with team' -priority high",
	},
	"go-stock-scraper": {
		Name:        "Stock Scraper",
		Description: "Fetch and analyze stock market data",
		Usage:       "go-stock-scraper [symbols...]",
		Example:     "go-stock-scraper AAPL MSFT GOOGL",
	},
	"leet-helper": {
		Name:        "LeetCode Helper",
		Description: "Generate LeetCode problem solutions",
		Usage:       "leet-helper dsa <problem-name>",
		Example:     "leet-helper dsa two-sum",
	},
	"quiz-app": {
		Name:        "Quiz App",
		Description: "Interactive quiz application",
		Usage:       "quiz-app [options]",
		Example:     "quiz-app -f quiz.csv -t 30",
	},
	"website-status-checker": {
		Name:        "Website Status Checker",
		Description: "Check website availability and status",
		Usage:       "website-status-checker --domain <domain> [--port <port>]",
		Example:     "website-status-checker --domain google.com --port 80",
	},
	"mailchecker": {
		Name:        "Mail Checker",
		Description: "Check email domain configuration (MX, SPF, DMARC)",
		Usage:       "mailchecker <domain>",
		Example:     "mailchecker gmail.com",
	},
}

func main() {
	r := mux.NewRouter()

	// Serve static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))
	r.HandleFunc("/", serveIndex)
	r.HandleFunc("/api/tools", getTools)
	r.HandleFunc("/api/execute", executeCommand)
	r.HandleFunc("/ws", handleWebSocket)

	fmt.Println("🚀 CLI Web Interface starting on http://localhost:8080")
	fmt.Println("📋 Available tools:")
	for name, info := range tools {
		fmt.Printf("  • %s: %s\n", name, info.Description)
	}

	log.Fatal(http.ListenAndServe(":8080", r))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/index.html")
}

func getTools(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tools)
}

func executeCommand(w http.ResponseWriter, r *http.Request) {
	var cmd CLICommand
	if err := json.NewDecoder(r.Body).Decode(&cmd); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	response := CommandResponse{Tool: cmd.Tool}

	// Build the command
	var execCmd *exec.Cmd
	args := strings.Fields(cmd.Args)

	// Get the tool path - handle different executable names
	var toolPath string
	switch cmd.Tool {
	case "git-commit-analyzer":
		toolPath = filepath.Join("..", "git-commit-analyzer", "git-commit-analyzer.exe")
	case "go-reminder":
		toolPath = filepath.Join("..", "go-reminder", "reminder.exe")
	case "budget-tracker":
		toolPath = filepath.Join("..", "budget-tracker", "budget-tracker.exe")
	case "codebase-analyzer":
		toolPath = filepath.Join("..", "codebase-analyzer", "codebase-analyzer.exe")
	case "go-stock-scraper":
		toolPath = filepath.Join("..", "go-stock-scraper", "go-stock-scraper.exe")
	case "leet-helper":
		toolPath = filepath.Join("..", "leet-helper", "leet-helper.exe")
	case "quiz-app":
		toolPath = filepath.Join("..", "Quiz-App", "quiz-app.exe")
	case "website-status-checker":
		toolPath = filepath.Join("..", "website-status-checker", "website-status-checker.exe")
	case "mailchecker":
		toolPath = filepath.Join("..", "mailchecker", "mailchecker.exe")
	default:
		response.Error = "Unknown tool: " + cmd.Tool
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	if len(args) > 0 {
		execCmd = exec.Command(toolPath, args...)
	} else {
		execCmd = exec.Command(toolPath)
	}

	// Set working directory
	execCmd.Dir = ".."

	// Execute the command
	output, err := execCmd.CombinedOutput()

	if err != nil {
		response.Error = err.Error()
	}

	response.Output = string(output)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer conn.Close()

	for {
		var cmd CLICommand
		err := conn.ReadJSON(&cmd)
		if err != nil {
			log.Println("WebSocket read error:", err)
			break
		}

		response := CommandResponse{Tool: cmd.Tool}

		// Build and execute command
		var execCmd *exec.Cmd
		args := strings.Fields(cmd.Args)

		// Get the tool path - handle different executable names
		var toolPath string
		switch cmd.Tool {
		case "git-commit-analyzer":
			toolPath = filepath.Join("..", "git-commit-analyzer", "git-commit-analyzer.exe")
		case "go-reminder":
			toolPath = filepath.Join("..", "go-reminder", "reminder.exe")
		case "budget-tracker":
			toolPath = filepath.Join("..", "budget-tracker", "budget-tracker.exe")
		case "codebase-analyzer":
			toolPath = filepath.Join("..", "codebase-analyzer", "codebase-analyzer.exe")
		case "go-stock-scraper":
			toolPath = filepath.Join("..", "go-stock-scraper", "go-stock-scraper.exe")
		case "leet-helper":
			toolPath = filepath.Join("..", "leet-helper", "leet-helper.exe")
		case "quiz-app":
			toolPath = filepath.Join("..", "Quiz-App", "quiz-app.exe")
		case "website-status-checker":
			toolPath = filepath.Join("..", "website-status-checker", "website-status-checker.exe")
		case "mailchecker":
			toolPath = filepath.Join("..", "mailchecker", "mailchecker.exe")
		default:
			response.Error = "Unknown tool: " + cmd.Tool
			if err := conn.WriteJSON(response); err != nil {
				log.Println("WebSocket write error:", err)
			}
			continue
		}

		if len(args) > 0 {
			execCmd = exec.Command(toolPath, args...)
		} else {
			execCmd = exec.Command(toolPath)
		}

		execCmd.Dir = ".."
		output, err := execCmd.CombinedOutput()

		if err != nil {
			response.Error = err.Error()
		}

		response.Output = string(output)

		// Send response back
		if err := conn.WriteJSON(response); err != nil {
			log.Println("WebSocket write error:", err)
			break
		}
	}
}
