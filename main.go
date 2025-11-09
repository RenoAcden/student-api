package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Student struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Roll    string  `json:"roll"`
	Marks   []int   `json:"marks"`
	Total   int     `json:"total"`
	Average float64 `json:"average"`
	Grade   string  `json:"grade"`
}

var (
	students = make(map[string]Student)
	mu       sync.RWMutex
	nextID   = 1
)

func calculateGrade(avg float64) string {
	if avg >= 90 {
		return "A"
	} else if avg >= 80 {
		return "B"
	} else if avg >= 70 {
		return "C"
	} else if avg >= 60 {
		return "D"
	}
	return "F"
}

func logger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("%s %s", r.Method, r.URL.Path)
		next(w, r)
		log.Printf("Completed in %v", time.Since(start))
	}
}

func handleStudents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "GET" {
		mu.RLock()
		list := make([]Student, 0, len(students))
		for _, s := range students {
			list = append(list, s)
		}
		mu.RUnlock()
		json.NewEncoder(w).Encode(list)
		return
	}

	if r.Method == "POST" {
		var s Student
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		s.ID = fmt.Sprintf("%d", nextID)
		nextID++

		s.Total = 0
		for _, mark := range s.Marks {
			s.Total += mark
		}
		s.Average = float64(s.Total) / float64(len(s.Marks))
		s.Grade = calculateGrade(s.Average)

		mu.Lock()
		students[s.ID] = s
		mu.Unlock()

		w.WriteHeader(201)
		json.NewEncoder(w).Encode(s)
		return
	}

	http.Error(w, "Method not allowed", 405)
}

func handleStudent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	id := strings.TrimPrefix(r.URL.Path, "/students/")

	if r.Method == "GET" {
		mu.RLock()
		s, exists := students[id]
		mu.RUnlock()

		if !exists {
			http.Error(w, "Not found", 404)
			return
		}
		json.NewEncoder(w).Encode(s)
		return
	}

	if r.Method == "DELETE" {
		mu.Lock()
		delete(students, id)
		mu.Unlock()
		w.WriteHeader(204)
		return
	}

	if r.Method == "PUT" {
		var updates Student
		if err := json.NewDecoder(r.Body).Decode(&updates); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		mu.Lock()
		s, exists := students[id]
		if !exists {
			mu.Unlock()
			http.Error(w, "Not found", 404)
			return
		}

		if updates.Name != "" {
			s.Name = updates.Name
		}
		if len(updates.Marks) > 0 {
			s.Marks = updates.Marks
			s.Total = 0
			for _, mark := range s.Marks {
				s.Total += mark
			}
			s.Average = float64(s.Total) / float64(len(s.Marks))
			s.Grade = calculateGrade(s.Average)
		}

		students[id] = s
		mu.Unlock()

		json.NewEncoder(w).Encode(s)
		return
	}

	http.Error(w, "Method not allowed", 405)
}

func main() {
	http.HandleFunc("/students", logger(handleStudents))
	http.HandleFunc("/students/", logger(handleStudent))

	fmt.Println("Server running on http://localhost:8080")
	fmt.Println("Try: curl http://localhost:8080/students")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
