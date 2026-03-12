package service

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_ClosedState(t *testing.T) {
	cb := NewCircuitBreaker(3, 1*time.Second)

	// Успешные вызовы должны проходить
	err := cb.Execute(func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestCircuitBreaker_OpensAfterFailures(t *testing.T) {
	cb := NewCircuitBreaker(3, 1*time.Second)
	testErr := errors.New("service unavailable")

	// 3 неудачных вызова
	for i := 0; i < 3; i++ {
		cb.Execute(func() error {
			return testErr
		})
	}

	// Следующий вызов должен быть заблокирован
	err := cb.Execute(func() error {
		return nil
	})
	if err == nil {
		t.Fatal("expected circuit breaker error, got nil")
	}
}

func TestCircuitBreaker_RecoverAfterTimeout(t *testing.T) {
	cb := NewCircuitBreaker(2, 100*time.Millisecond)
	testErr := errors.New("service unavailable")

	// 2 неудачных вызова — circuit breaker открывается
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return testErr
		})
	}

	// Ждём таймаут сброса
	time.Sleep(150 * time.Millisecond)

	// Теперь должен перейти в half-open и разрешить вызов
	err := cb.Execute(func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("expected circuit breaker to recover, got %v", err)
	}
}

func TestCircuitBreaker_ResetsOnSuccess(t *testing.T) {
	cb := NewCircuitBreaker(3, 1*time.Second)
	testErr := errors.New("service unavailable")

	// 2 неудачных вызова (не достигаем порога)
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return testErr
		})
	}

	// Успешный вызов сбрасывает счётчик
	err := cb.Execute(func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Ещё 2 неудачных — не должны открыть (счётчик сброшен)
	for i := 0; i < 2; i++ {
		cb.Execute(func() error {
			return testErr
		})
	}

	// Вызов должен пройти (всего 2, а порог 3)
	err = cb.Execute(func() error {
		return nil
	})
	if err != nil {
		t.Fatalf("expected no error after reset, got %v", err)
	}
}
