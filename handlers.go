package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type App struct {
	db              *Database
	llm             *LLMClient
	cache           map[string]*Question
	cacheMutex      sync.RWMutex
	currentWord     string
	answered        bool
	isCorrect       bool
	preloadedWord   string
	preloadedQ      *Question
	preloadedReview bool
	preloadMutex    sync.RWMutex
}

func NewApp(db *Database, llm *LLMClient) *App {
	return &App{
		db:    db,
		llm:   llm,
		cache: make(map[string]*Question),
	}
}

func (a *App) HandleHome(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "templates/index.html")
}

func (a *App) HandleGetQuestion(w http.ResponseWriter, r *http.Request) {
	// Check if we have a preloaded question
	a.preloadMutex.RLock()
	hasPreloaded := a.preloadedQ != nil
	preloadedWord := a.preloadedWord
	preloadedQ := a.preloadedQ
	preloadedReview := a.preloadedReview
	a.preloadMutex.RUnlock()

	var word string
	var question *Question
	var isReview bool
	var err error

	if hasPreloaded {
		// Use the preloaded question
		word = preloadedWord
		question = preloadedQ
		isReview = preloadedReview

		// Clear the preloaded question
		a.preloadMutex.Lock()
		a.preloadedQ = nil
		a.preloadedWord = ""
		a.preloadedReview = false
		a.preloadMutex.Unlock()
	} else {
		// No preloaded question, generate one now
		word, question, isReview, err = a.getNextQuestion()
		if err != nil {
			// Check if all words are answered
			answeredCount, _ := a.db.GetAnsweredCount()
			totalWords, _ := a.db.GetWordCount()

			if answeredCount >= totalWords {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(map[string]interface{}{
					"completed": true,
					"message":   "You've completed all words!",
				})
				return
			}

			http.Error(w, "Failed to get question: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	a.currentWord = word
	a.answered = false

	// Get progress info
	answeredCount, _ := a.db.GetAnsweredCount()
	totalWords, _ := a.db.GetWordCount()

	response := map[string]interface{}{
		"question":       question,
		"is_review":      isReview,
		"answered_count": answeredCount,
		"total_words":    totalWords,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

	// Preload the next question in the background
	go a.preloadNextQuestion()
}

func (a *App) HandleSubmitAnswer(w http.ResponseWriter, r *http.Request) {
	if a.answered {
		http.Error(w, "Already answered this question", http.StatusBadRequest)
		return
	}

	var request struct {
		SelectedIndex int `json:"selected_index"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	a.cacheMutex.RLock()
	question, exists := a.cache[a.currentWord]
	a.cacheMutex.RUnlock()

	if !exists {
		http.Error(w, "No current question", http.StatusBadRequest)
		return
	}

	isCorrect := request.SelectedIndex == question.CorrectIndex
	a.answered = true
	a.isCorrect = isCorrect

	// Get current progress
	currentIndex, totalCorrect, totalIncorrect, err := a.db.GetProgress()
	if err != nil {
		// Initialize if error
		currentIndex = 0
		totalCorrect = 0
		totalIncorrect = 0
	}

	// Mark word as answered
	if err := a.db.MarkWordAsAnswered(a.currentWord); err != nil {
		// Log error but don't fail the request
		fmt.Printf("Warning: Failed to mark word as answered: %v\n", err)
	}

	// Update counts
	if isCorrect {
		totalCorrect++
		// Remove from incorrect words if it was a review
		a.db.RemoveIncorrectWord(a.currentWord)
	} else {
		totalIncorrect++
		// Add to incorrect words
		a.db.AddIncorrectWord(a.currentWord)
	}

	// Save updated progress to database
	if err := a.db.UpdateProgress(currentIndex, totalCorrect, totalIncorrect); err != nil {
		http.Error(w, "Failed to update progress", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"correct":       isCorrect,
		"correct_index": question.CorrectIndex,
		"explanation":   fmt.Sprintf("The correct answer is: %s", question.CorrectAnswer),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (a *App) HandleGetProgress(w http.ResponseWriter, r *http.Request) {
	currentIndex, totalCorrect, totalIncorrect, err := a.db.GetProgress()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	wordCount, err := a.db.GetWordCount()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	incorrectWords, err := a.db.GetIncorrectWords()
	incorrectCount := 0
	if err == nil {
		incorrectCount = len(incorrectWords)
	}

	response := map[string]interface{}{
		"current_index":    currentIndex,
		"total_correct":    totalCorrect,
		"total_incorrect":  totalIncorrect,
		"total_words":      wordCount,
		"incorrect_count":  incorrectCount,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (a *App) getOrGenerateQuestion(word string) (*Question, error) {
	// Check cache first
	a.cacheMutex.RLock()
	question, exists := a.cache[word]
	a.cacheMutex.RUnlock()

	if exists {
		return question, nil
	}

	// Generate new question
	question, err := a.llm.GenerateQuestion(word)
	if err != nil {
		return nil, fmt.Errorf("failed to generate question: %w", err)
	}

	// Cache it
	a.cacheMutex.Lock()
	a.cache[word] = question
	a.cacheMutex.Unlock()

	return question, nil
}

// getNextQuestion determines and generates the next question (review or new word)
func (a *App) getNextQuestion() (word string, question *Question, isReview bool, err error) {
	// Check if we should ask an incorrect word first (review mode)
	incorrectWords, err := a.db.GetIncorrectWords()
	if err == nil && len(incorrectWords) > 0 {
		// Ask the oldest incorrect word
		word = incorrectWords[0].Word
		question, err = a.getOrGenerateQuestion(word)
		if err != nil {
			return "", nil, false, err
		}
		return word, question, true, nil
	}

	// Get a random unanswered word
	word, err = a.db.GetRandomUnansweredWord()
	if err != nil {
		return "", nil, false, err
	}

	question, err = a.getOrGenerateQuestion(word)
	if err != nil {
		return "", nil, false, err
	}

	return word, question, false, nil
}

// preloadNextQuestion loads the next question in the background
func (a *App) preloadNextQuestion() {
	word, question, isReview, err := a.getNextQuestion()
	if err != nil {
		// Silently fail - will generate on demand if preload fails
		return
	}

	// Store the preloaded question
	a.preloadMutex.Lock()
	a.preloadedWord = word
	a.preloadedQ = question
	a.preloadedReview = isReview
	a.preloadMutex.Unlock()
}
