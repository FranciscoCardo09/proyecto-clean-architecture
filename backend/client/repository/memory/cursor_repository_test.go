// Tests de InMemoryCursorRepository.
// Verifica: cursor inexistente devuelve zero-value, primer advance crea el cursor,
// monotonicidad (valor menor no retrocede), idempotencia (mismo valor dos veces no rompe),
// auto-corrección de delivery cuando read lo supera, independencia entre distintos pares
// (user, conversación), y ausencia de data races bajo N goroutines concurrentes.
package memory

import (
	"sync"
	"testing"
)

func TestCursorRepo_Get_NonExistent(t *testing.T) {
	repo := NewInMemoryCursorRepository()
	c, err := repo.Get("alice", "conv-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastDeliveredSeq != 0 || c.LastReadSeq != 0 {
		t.Errorf("expected {0, 0}, got {%d, %d}", c.LastDeliveredSeq, c.LastReadSeq)
	}
}

func TestCursorRepo_AdvanceDelivery_CreatesFromZero(t *testing.T) {
	repo := NewInMemoryCursorRepository()
	c, err := repo.AdvanceDelivery("alice", "conv-1", 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastDeliveredSeq != 5 {
		t.Errorf("expected 5, got %d", c.LastDeliveredSeq)
	}
}

func TestCursorRepo_AdvanceDelivery_Monotonic(t *testing.T) {
	repo := NewInMemoryCursorRepository()
	repo.AdvanceDelivery("alice", "conv-1", 5)
	c, _ := repo.AdvanceDelivery("alice", "conv-1", 3)
	if c.LastDeliveredSeq != 5 {
		t.Errorf("expected 5 (monotonic), got %d", c.LastDeliveredSeq)
	}
}

func TestCursorRepo_AdvanceDelivery_Idempotent(t *testing.T) {
	repo := NewInMemoryCursorRepository()
	repo.AdvanceDelivery("alice", "conv-1", 5)
	c, _ := repo.AdvanceDelivery("alice", "conv-1", 5)
	if c.LastDeliveredSeq != 5 {
		t.Errorf("expected 5, got %d", c.LastDeliveredSeq)
	}
}

func TestCursorRepo_AdvanceRead_Basic(t *testing.T) {
	repo := NewInMemoryCursorRepository()
	c, err := repo.AdvanceRead("alice", "conv-1", 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.LastReadSeq != 3 {
		t.Errorf("expected 3, got %d", c.LastReadSeq)
	}
}

func TestCursorRepo_AdvanceRead_AutoCorrectsDelivery(t *testing.T) {
	repo := NewInMemoryCursorRepository()
	repo.AdvanceDelivery("alice", "conv-1", 2)
	c, _ := repo.AdvanceRead("alice", "conv-1", 5)
	if c.LastReadSeq != 5 {
		t.Errorf("expected read 5, got %d", c.LastReadSeq)
	}
	if c.LastDeliveredSeq != 5 {
		t.Errorf("expected delivered auto-corrected to 5, got %d", c.LastDeliveredSeq)
	}
}

func TestCursorRepo_IndependentKeys(t *testing.T) {
	repo := NewInMemoryCursorRepository()
	repo.AdvanceDelivery("alice", "conv-1", 5)
	repo.AdvanceDelivery("bob", "conv-1", 3)
	repo.AdvanceDelivery("alice", "conv-2", 7)

	c1, _ := repo.Get("alice", "conv-1")
	c2, _ := repo.Get("bob", "conv-1")
	c3, _ := repo.Get("alice", "conv-2")

	if c1.LastDeliveredSeq != 5 {
		t.Errorf("alice/conv-1: expected 5, got %d", c1.LastDeliveredSeq)
	}
	if c2.LastDeliveredSeq != 3 {
		t.Errorf("bob/conv-1: expected 3, got %d", c2.LastDeliveredSeq)
	}
	if c3.LastDeliveredSeq != 7 {
		t.Errorf("alice/conv-2: expected 7, got %d", c3.LastDeliveredSeq)
	}
}

func TestCursorRepo_Concurrent(t *testing.T) {
	repo := NewInMemoryCursorRepository()
	var wg sync.WaitGroup
	n := 100

	for i := 1; i <= n; i++ {
		wg.Add(1)
		go func(seq uint64) {
			defer wg.Done()
			repo.AdvanceDelivery("alice", "conv-1", seq)
		}(uint64(i))
	}

	wg.Wait()

	c, _ := repo.Get("alice", "conv-1")
	if c.LastDeliveredSeq != uint64(n) {
		t.Errorf("expected %d after concurrent advances, got %d", n, c.LastDeliveredSeq)
	}
}
