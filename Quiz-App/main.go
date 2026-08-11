package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

type problem struct {
	question string
	answer   string
}

func problemPuller(fileName string) ([]problem, error) {
	if fObj, err := os.Open(fileName); err == nil {
		defer fObj.Close()
		csvR := csv.NewReader(fObj)

		if cLines, err := csvR.ReadAll(); err == nil {
			return parseProblem(cLines), nil
		} else {
			return nil, fmt.Errorf("error in reading data in csv"+"format from %s file;%s", fileName, err.Error())

		}
	} else {
		return nil, fmt.Errorf("error opening %s file;%s", fileName, err.Error())
	}
}

func main() {
	fName := flag.String("f", "quiz.csv", "path of csv file")
	timer := flag.Int("t", 15, "timer for quiz")
	webMode := flag.Bool("web", false, "run in web mode")
	flag.Parse()
	problems, err := problemPuller(*fName)
	if err != nil {
		exit(fmt.Sprintf("something went wrong:%s", err.Error()))
	}
	if *webMode {
		runWebServer(problems, *timer)
	} else {
		runQuiz(problems, *timer)
	}
}
func runQuiz(problems []problem, timer int) {
	correctAnswer := 0
	reader := bufio.NewReader(os.Stdin)
	ansC := make(chan string, 1)

	// A single, long-lived goroutine owns all reads from stdin. Spawning a
	// fresh reader goroutine per problem (the old approach) let a
	// still-blocked read from a timed-out problem race a new goroutine's
	// read on the same bufio.Reader on the next iteration, and could
	// deliver that stale answer into the following problem's select.
	go func() {
		for {
			ans, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			ansC <- strings.TrimSpace(ans)
		}
	}()

problemLoop:
	for i, p := range problems {
		fmt.Printf("Problem %d: %s=", i+1, p.question)

		// Discard any answer left over from a previous, timed-out problem.
		select {
		case <-ansC:
		default:
		}

		tObj := time.NewTimer(time.Duration(timer) * time.Second)
		select {
		case <-tObj.C:
			fmt.Println("\nTime's up!")
			break problemLoop
		case iAns := <-ansC:
			tObj.Stop()
			if iAns == p.answer {
				correctAnswer++
			}
		}
	}
	fmt.Printf("Your score is %d out of %d\n", correctAnswer, len(problems))
	fmt.Printf("Press Enter to exit the quiz")
	<-ansC
}
func parseProblem(lines [][]string) []problem {
	r := make([]problem, len(lines))
	for i := 0; i < len(lines); i++ {
		r[i] = problem{question: lines[i][0], answer: lines[i][1]}
	}
	return r
}
func runWebServer(problems []problem, timer int) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Received request for /")
		if _, err := os.Stat("index.html"); os.IsNotExist(err) {
			fmt.Println("index.html not found in current directory")
			http.Error(w, "index.html not found", http.StatusNotFound)
			return
		}
		http.ServeFile(w, r, "index.html")
	})
	http.HandleFunc("/quiz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Received request for /quiz")
		w.Header().Set("Content-Type", "application/json")

		type jsonProblem struct {
			Question string `json:"question"`
			Answer   string `json:"answer"`
		}
		response := struct {
			Problems []jsonProblem `json:"problems"`
			Timer    int           `json:"timer"`
		}{
			Problems: make([]jsonProblem, len(problems)),
			Timer:    timer,
		}
		for i, p := range problems {
			response.Problems[i] = jsonProblem{Question: p.question, Answer: p.answer}
		}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			fmt.Println("Error encoding quiz data:", err.Error())
			http.Error(w, "Failed to encode quiz data", http.StatusInternalServerError)
		}
	})

	http.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Received request for /submit")
		if r.Method != http.MethodPost {
			fmt.Println("Method not allowed:", r.Method)
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var submission struct {
			Question string `json:"question"`
			Answer   string `json:"answer"`
		}
		if err := json.NewDecoder(r.Body).Decode(&submission); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		response := struct {
			Correct bool `json:"correct"`
		}{false}
		for _, p := range problems {
			if p.question == submission.Question && strings.TrimSpace(p.answer) == strings.TrimSpace(submission.Answer) {
				response.Correct = true
				break
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(response); err != nil {
			fmt.Println("Error encoding response:", err.Error())
			http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		}
	})
	fmt.Println("Server starting on port:8082")
	if err := http.ListenAndServe(":8082", nil); err != nil {
		fmt.Printf("Server failed :%s\n", err.Error())
		os.Exit(1)
	}
}
func exit(msg string) {
	fmt.Println(msg)
	os.Exit(1)
}
