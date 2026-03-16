// Capa: domain/entities
//
// Define la entidad Cursor: el registro de posición de lectura y entrega de un usuario
// en una conversación concreta. Cada cursor pertenece a un par (usuario, conversación)
// y guarda dos punteros: hasta qué seq_id se entregaron los mensajes (LastDeliveredSeq)
// y hasta qué seq_id los leyó el usuario (LastReadSeq).
//
// Invariantes del dominio:
//   - Ambos contadores son monotónicamente crecientes: nunca retroceden.
//   - LastDeliveredSeq >= LastReadSeq siempre. AdvanceRead auto-corrige delivery si
//     el usuario lee mensajes que aún no estaban marcados como entregados.
//   - El valor cero {0, 0} es válido y representa "nunca visto"; no hace falta constructor.
package entities

type Cursor struct {
	UserID           string `json:"user_id"`
	ConversationID   string `json:"conversation_id"`
	LastDeliveredSeq uint64 `json:"last_delivered_seq"`
	LastReadSeq      uint64 `json:"last_read_seq"`
}

func (c *Cursor) AdvanceDelivery(seq uint64) bool {
	if seq <= c.LastDeliveredSeq {
		return false
	}
	c.LastDeliveredSeq = seq
	return true
}

func (c *Cursor) AdvanceRead(seq uint64) bool {
	if seq <= c.LastReadSeq {
		return false
	}
	c.LastReadSeq = seq
	if c.LastReadSeq > c.LastDeliveredSeq {
		c.LastDeliveredSeq = c.LastReadSeq
	}
	return true
}
