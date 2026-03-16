// Capa: domain/repository
//
// Define la interfaz CursorRepository: contrato de persistencia para cursores de
// lectura y entrega. Los métodos Advance encapsulan el ciclo get-modify-save como
// operación atómica; la implementación debe garantizar exclusión mutua internamente.
//
// Get retorna el cursor zero-value {0,0} si el par (userID, conversationID) no existe;
// esto es comportamiento correcto, no un error. La ausencia de cursor equivale a
// "nunca visto" y no requiere manejo especial en las capas superiores.
package repository

import "gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"

type CursorRepository interface {
	Get(userID, conversationID string) (entities.Cursor, error)
	AdvanceDelivery(userID, conversationID string, seq uint64) (entities.Cursor, error)
	AdvanceRead(userID, conversationID string, seq uint64) (entities.Cursor, error)
}
