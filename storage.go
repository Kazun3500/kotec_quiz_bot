package main

import (
	"fmt"
	"log"
	"time"
)

// User methods
func (s *Storage) GetOrCreateUser(userID int64, username, firstName, lastName string) *User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, exists := s.users[userID]
	if !exists {
		user = &User{
			ID:           userID,
			Username:     username,
			FirstName:    firstName,
			LastName:     lastName,
			RegisteredAt: time.Now(),
		}
		s.users[userID] = user
	}
	return user
}

// Quiz methods
func (s *Storage) CreateQuiz(quiz *Quiz) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Генерируем ID если его нет
	if quiz.ID == "" {
		quiz.ID = fmt.Sprintf("quiz_%d", time.Now().UnixNano())
	}

	// Инициализируем карту участников если она nil
	if quiz.Participants == nil {
		quiz.Participants = make(map[int64]bool)
	}

	quiz.CreatedAt = time.Now()
	s.quizzes[quiz.ID] = quiz

	log.Printf("Quiz created: %+v", quiz) // Для отладки
}

func (s *Storage) GetQuiz(quizID string) (*Quiz, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	quiz, exists := s.quizzes[quizID]
	return quiz, exists
}

func (s *Storage) GetAllQuizzes() []*Quiz {
	s.mu.RLock()
	defer s.mu.RUnlock()

	quizzes := make([]*Quiz, 0, len(s.quizzes))
	for _, quiz := range s.quizzes {
		quizzes = append(quizzes, quiz)
	}
	return quizzes
}

func (s *Storage) GetActiveQuizzes() []*Quiz {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	quizzes := make([]*Quiz, 0)
	for _, quiz := range s.quizzes {
		if quiz.DateTime.After(now) {
			quizzes = append(quizzes, quiz)
		}
	}
	return quizzes
}

// Registration methods
func (s *Storage) RegisterUserToQuiz(userID int64, quizID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	quiz, exists := s.quizzes[quizID]
	if !exists {
		return fmt.Errorf("quiz not found")
	}

	if len(quiz.Participants) >= quiz.MaxParticipants {
		return fmt.Errorf("quiz is full")
	}

	if _, registered := quiz.Participants[userID]; registered {
		return fmt.Errorf("already registered")
	}

	quiz.Participants[userID] = true

	if s.userQuizzes[userID] == nil {
		s.userQuizzes[userID] = make(map[string]*UserQuiz)
	}

	s.userQuizzes[userID][quizID] = &UserQuiz{
		UserID:    userID,
		QuizID:    quizID,
		CreatedAt: time.Now(),
	}

	return nil
}

func (s *Storage) UnregisterUserFromQuiz(userID int64, quizID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	quiz, exists := s.quizzes[quizID]
	if !exists {
		return fmt.Errorf("quiz not found")
	}

	if _, registered := quiz.Participants[userID]; !registered {
		return fmt.Errorf("not registered")
	}

	delete(quiz.Participants, userID)
	delete(s.userQuizzes[userID], quizID)

	return nil
}

func (s *Storage) GetUserQuizzes(userID int64) []*Quiz {
	s.mu.RLock()
	defer s.mu.RUnlock()

	quizzes := make([]*Quiz, 0)
	if userQuizzes, exists := s.userQuizzes[userID]; exists {
		for quizID := range userQuizzes {
			if quiz, ok := s.quizzes[quizID]; ok {
				quizzes = append(quizzes, quiz)
			}
		}
	}
	return quizzes
}

// Organizer methods
func (s *Storage) GetOrganizers() []Organizer {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.organizers
}

func (s *Storage) AddOrganizer(name string) Organizer {
	s.mu.Lock()
	defer s.mu.Unlock()

	organizer := Organizer{
		ID:   len(s.organizers) + 1,
		Name: name,
	}
	s.organizers = append(s.organizers, organizer)
	return organizer
}

func (s *Storage) FindOrganizerByName(name string) (Organizer, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, org := range s.organizers {
		if org.Name == name {
			return org, true
		}
	}
	return Organizer{}, false
}

// State methods
func (s *Storage) GetUserState(userID int64) (*UserState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	state, exists := s.userStates[userID]
	return state, exists
}

func (s *Storage) SetUserState(userID int64, state *UserState) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.userStates[userID] = state
}

func (s *Storage) ClearUserState(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.userStates, userID)
}

// Last input methods
func (s *Storage) GetLastInput(userID int64, field string) interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if userInput, exists := s.lastUserInput[userID]; exists {
		return userInput[field]
	}
	return nil
}

func (s *Storage) SetLastInput(userID int64, field string, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.lastUserInput[userID] == nil {
		s.lastUserInput[userID] = make(map[string]interface{})
	}
	s.lastUserInput[userID][field] = value
}
