// Tests de la entidad Cursor.
// Verifica las invariantes de dominio: monotonicidad de ambos contadores,
// idempotencia con el mismo valor, bloqueo con valor menor, y la auto-corrección
// de LastDeliveredSeq cuando AdvanceRead avanza más allá del cursor de entrega.
package entities

import "testing"

func TestCursor_ZeroValue(t *testing.T) {
	var c Cursor
	if c.LastDeliveredSeq != 0 || c.LastReadSeq != 0 {
		t.Errorf("expected {0, 0}, got {%d, %d}", c.LastDeliveredSeq, c.LastReadSeq)
	}
}

func TestCursor_AdvanceDelivery(t *testing.T) {
	c := Cursor{}
	changed := c.AdvanceDelivery(5)
	if !changed {
		t.Error("expected true")
	}
	if c.LastDeliveredSeq != 5 {
		t.Errorf("expected 5, got %d", c.LastDeliveredSeq)
	}
}

func TestCursor_AdvanceDelivery_SameValue(t *testing.T) {
	c := Cursor{LastDeliveredSeq: 5}
	changed := c.AdvanceDelivery(5)
	if changed {
		t.Error("expected false")
	}
	if c.LastDeliveredSeq != 5 {
		t.Errorf("expected 5, got %d", c.LastDeliveredSeq)
	}
}

func TestCursor_AdvanceDelivery_LowerValue(t *testing.T) {
	c := Cursor{LastDeliveredSeq: 5}
	changed := c.AdvanceDelivery(3)
	if changed {
		t.Error("expected false")
	}
	if c.LastDeliveredSeq != 5 {
		t.Errorf("expected 5, got %d", c.LastDeliveredSeq)
	}
}

func TestCursor_AdvanceRead(t *testing.T) {
	c := Cursor{}
	changed := c.AdvanceRead(5)
	if !changed {
		t.Error("expected true")
	}
	if c.LastReadSeq != 5 {
		t.Errorf("expected 5, got %d", c.LastReadSeq)
	}
}

func TestCursor_AdvanceRead_SameValue(t *testing.T) {
	c := Cursor{LastReadSeq: 5, LastDeliveredSeq: 5}
	changed := c.AdvanceRead(5)
	if changed {
		t.Error("expected false")
	}
	if c.LastReadSeq != 5 {
		t.Errorf("expected 5, got %d", c.LastReadSeq)
	}
}

func TestCursor_AdvanceRead_LowerValue(t *testing.T) {
	c := Cursor{LastReadSeq: 5, LastDeliveredSeq: 5}
	changed := c.AdvanceRead(3)
	if changed {
		t.Error("expected false")
	}
	if c.LastReadSeq != 5 {
		t.Errorf("expected 5, got %d", c.LastReadSeq)
	}
}

func TestCursor_AdvanceRead_AutoCorrectsDelivery(t *testing.T) {
	c := Cursor{LastDeliveredSeq: 2, LastReadSeq: 1}
	c.AdvanceRead(5)
	if c.LastReadSeq != 5 {
		t.Errorf("expected read 5, got %d", c.LastReadSeq)
	}
	if c.LastDeliveredSeq != 5 {
		t.Errorf("expected delivered auto-corrected to 5, got %d", c.LastDeliveredSeq)
	}
}

func TestCursor_AdvanceRead_DoesNotLowerDelivery(t *testing.T) {
	c := Cursor{LastDeliveredSeq: 10, LastReadSeq: 3}
	c.AdvanceRead(5)
	if c.LastReadSeq != 5 {
		t.Errorf("expected read 5, got %d", c.LastReadSeq)
	}
	if c.LastDeliveredSeq != 10 {
		t.Errorf("expected delivered unchanged at 10, got %d", c.LastDeliveredSeq)
	}
}
