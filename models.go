package main

import (
	"sync"
	"time"
)

type User struct {
	ID           int64
	Username     string
	FirstName    string
	LastName     string
	RegisteredAt time.Time
}

type Organizer struct {
	ID   int
	Name string
}

type Quiz struct {
	ID              string
	Organizer       Organizer
	Location        string
	Topic           string
	Price           float64
	DateTime        time.Time
	MaxParticipants int
	Participants    map[int64]bool // userID -> registered
	CreatedBy       int64
	CreatedAt       time.Time
}

type UserQuiz struct {
	UserID    int64
	QuizID    string
	CreatedAt time.Time
}

type UserState struct {
	State    string
	QuizData *Quiz
	TempData map[string]interface{}
}

type Storage struct {
	users         map[int64]*User
	quizzes       map[string]*Quiz
	userQuizzes   map[int64]map[string]*UserQuiz
	organizers    []Organizer
	userStates    map[int64]*UserState
	lastUserInput map[int64]map[string]interface{} // userID -> field -> value
	mu            sync.RWMutex
}

func NewStorage() *Storage {
	return &Storage{
		users:       make(map[int64]*User),
		quizzes:     make(map[string]*Quiz),
		userQuizzes: make(map[int64]map[string]*UserQuiz),
		organizers: []Organizer{
			{ID: 1, Name: "Квиз-тайм"},
			{ID: 2, Name: "Мозгобойня"},
			{ID: 3, Name: "Интеллектуал"},
		},
		userStates:    make(map[int64]*UserState),
		lastUserInput: make(map[int64]map[string]interface{}),
	}
}
