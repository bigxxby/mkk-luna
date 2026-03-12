package service

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// EmailService — интерфейс для отправки email (мок внешнего сервиса)
type EmailService interface {
	SendInvitation(ctx context.Context, email, teamName string) error
}

// CircuitBreakerState — состояния circuit breaker
type CircuitBreakerState int

const (
	StateClosed   CircuitBreakerState = iota // нормальная работа
	StateOpen                                // цепь разомкнута, запросы блокируются
	StateHalfOpen                            // пробный режим
)

// CircuitBreaker реализует паттерн Circuit Breaker
type CircuitBreaker struct {
	mu              sync.Mutex
	state           CircuitBreakerState
	failureCount    int
	successCount    int
	maxFailures     int
	resetTimeout    time.Duration
	halfOpenMaxReqs int
	lastFailure     time.Time
}

func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:           StateClosed,
		maxFailures:     maxFailures,
		resetTimeout:    resetTimeout,
		halfOpenMaxReqs: 1,
	}
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()

	switch cb.state {
	case StateOpen:
		if time.Since(cb.lastFailure) > cb.resetTimeout {
			cb.state = StateHalfOpen
			cb.successCount = 0
			log.Println("Circuit breaker: transitioning to half-open")
		} else {
			cb.mu.Unlock()
			return fmt.Errorf("circuit breaker is open")
		}
	case StateHalfOpen:
		// Разрешаем ограниченное число запросов
	}

	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.failureCount++
		cb.lastFailure = time.Now()
		if cb.failureCount >= cb.maxFailures {
			cb.state = StateOpen
			log.Printf("Circuit breaker: opened after %d failures", cb.failureCount)
		}
		return err
	}

	// Success
	if cb.state == StateHalfOpen {
		cb.successCount++
		if cb.successCount >= cb.halfOpenMaxReqs {
			cb.state = StateClosed
			cb.failureCount = 0
			log.Println("Circuit breaker: closed (recovered)")
		}
	} else {
		cb.failureCount = 0
	}

	return nil
}

// mockEmailService — мок реализация email сервиса с circuit breaker
type mockEmailService struct {
	cb *CircuitBreaker
}

func NewEmailService() EmailService {
	cb := NewCircuitBreaker(3, 30*time.Second)
	return &mockEmailService{cb: cb}
}

func (s *mockEmailService) SendInvitation(ctx context.Context, email, teamName string) error {
	return s.cb.Execute(func() error {
		// Имитация вызова внешнего email сервиса
		log.Printf("Sending invitation email to %s for team %s", email, teamName)
		// В реальности здесь был бы HTTP вызов к email сервису
		// Для мока всегда успешно
		return nil
	})
}
