// Tests del repositorio en memoria de mensajes.
// Verifica Save con asignación de SeqID, independencia por conversación,
// concurrencia atómica, FindByConversationIDAfterSeq con filtrado y límite,
// GetLastSeq, FindLastByConversationID y el caso borde de conversación vacía.
package memory

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"
)

func TestMsgRepo_SaveAndFindByConversationID(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	msg1 := entities.Message{ID: "m1", ConversationID: "conv-1", SenderID: "u1", Content: "Hola", CreatedAt: time.Now()}
	msg2 := entities.Message{ID: "m2", ConversationID: "conv-1", SenderID: "u2", Content: "Hey", CreatedAt: time.Now()}

	repo.Save(msg1)
	repo.Save(msg2)

	msgs, err := repo.FindByConversationID("conv-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 2 {
		t.Errorf("expected 2 messages, got %d", len(msgs))
	}
}

func TestMsgRepo_FindLastByConversationID(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	msg1 := entities.Message{ID: "m1", ConversationID: "conv-1", SenderID: "u1", Content: "Primero", CreatedAt: time.Now()}
	msg2 := entities.Message{ID: "m2", ConversationID: "conv-1", SenderID: "u2", Content: "Segundo", CreatedAt: time.Now()}

	repo.Save(msg1)
	repo.Save(msg2)

	last, err := repo.FindLastByConversationID("conv-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if last == nil {
		t.Fatal("expected non-nil last message")
	}
	if last.Content != "Segundo" {
		t.Errorf("expected 'Segundo', got %q", last.Content)
	}
}

func TestMsgRepo_FindLastByConversationID_Empty(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	last, err := repo.FindLastByConversationID("conv-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if last != nil {
		t.Error("expected nil for empty conversation")
	}
}

func TestMsgRepo_Save_AssignsSeqID(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	saved1, _ := repo.Save(entities.Message{ID: "m1", ConversationID: "conv-1", SenderID: "u1", Content: "Primero", CreatedAt: time.Now()})
	saved2, _ := repo.Save(entities.Message{ID: "m2", ConversationID: "conv-1", SenderID: "u1", Content: "Segundo", CreatedAt: time.Now()})

	if saved1.SeqID != 1 {
		t.Errorf("expected SeqID 1, got %d", saved1.SeqID)
	}
	if saved2.SeqID != 2 {
		t.Errorf("expected SeqID 2, got %d", saved2.SeqID)
	}
}

func TestMsgRepo_Save_IndependentConversations(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	saved1, _ := repo.Save(entities.Message{ID: "m1", ConversationID: "conv-1", SenderID: "u1", Content: "Hola", CreatedAt: time.Now()})
	saved2, _ := repo.Save(entities.Message{ID: "m2", ConversationID: "conv-2", SenderID: "u1", Content: "Hola", CreatedAt: time.Now()})

	if saved1.SeqID != 1 {
		t.Errorf("conv-1: expected SeqID 1, got %d", saved1.SeqID)
	}
	if saved2.SeqID != 1 {
		t.Errorf("conv-2: expected SeqID 1, got %d", saved2.SeqID)
	}
}

func TestMsgRepo_Save_ConcurrentSeqIDs(t *testing.T) {
	repo := NewInMemoryMessageRepository()
	n := 100
	var wg sync.WaitGroup
	results := make([]entities.Message, n)

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			saved, _ := repo.Save(entities.Message{
				ID:             fmt.Sprintf("m%d", idx),
				ConversationID: "conv-1",
				SenderID:       "u1",
				Content:        fmt.Sprintf("msg-%d", idx),
				CreatedAt:      time.Now(),
			})
			results[idx] = saved
		}(i)
	}
	wg.Wait()

	seen := make(map[uint64]bool)
	for _, msg := range results {
		if msg.SeqID == 0 {
			t.Fatal("SeqID should not be 0")
		}
		if seen[msg.SeqID] {
			t.Fatalf("duplicate SeqID: %d", msg.SeqID)
		}
		seen[msg.SeqID] = true
	}
	for i := uint64(1); i <= uint64(n); i++ {
		if !seen[i] {
			t.Errorf("missing SeqID %d", i)
		}
	}
}

func TestMsgRepo_FindAfterSeq(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	for i := 1; i <= 5; i++ {
		repo.Save(entities.Message{ID: fmt.Sprintf("m%d", i), ConversationID: "conv-1", SenderID: "u1", Content: fmt.Sprintf("msg-%d", i), CreatedAt: time.Now()})
	}

	msgs, err := repo.FindByConversationIDAfterSeq("conv-1", 3, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].SeqID != 4 {
		t.Errorf("expected SeqID 4, got %d", msgs[0].SeqID)
	}
	if msgs[1].SeqID != 5 {
		t.Errorf("expected SeqID 5, got %d", msgs[1].SeqID)
	}
}

func TestMsgRepo_FindAfterSeq_Limit(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	for i := 1; i <= 5; i++ {
		repo.Save(entities.Message{ID: fmt.Sprintf("m%d", i), ConversationID: "conv-1", SenderID: "u1", Content: fmt.Sprintf("msg-%d", i), CreatedAt: time.Now()})
	}

	msgs, err := repo.FindByConversationIDAfterSeq("conv-1", 0, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].SeqID != 1 {
		t.Errorf("expected SeqID 1, got %d", msgs[0].SeqID)
	}
	if msgs[1].SeqID != 2 {
		t.Errorf("expected SeqID 2, got %d", msgs[1].SeqID)
	}
}

func TestMsgRepo_FindAfterSeq_Empty(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	repo.Save(entities.Message{ID: "m1", ConversationID: "conv-1", SenderID: "u1", Content: "Hola", CreatedAt: time.Now()})

	msgs, err := repo.FindByConversationIDAfterSeq("conv-1", 99, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(msgs) != 0 {
		t.Errorf("expected 0 messages, got %d", len(msgs))
	}
}

func TestMsgRepo_GetLastSeq(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	for i := 1; i <= 3; i++ {
		repo.Save(entities.Message{ID: fmt.Sprintf("m%d", i), ConversationID: "conv-1", SenderID: "u1", Content: "Hola", CreatedAt: time.Now()})
	}

	seq, err := repo.GetLastSeq("conv-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if seq != 3 {
		t.Errorf("expected last seq 3, got %d", seq)
	}
}

func TestMsgRepo_GetLastSeq_Empty(t *testing.T) {
	repo := NewInMemoryMessageRepository()

	seq, err := repo.GetLastSeq("conv-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if seq != 0 {
		t.Errorf("expected last seq 0, got %d", seq)
	}
}
