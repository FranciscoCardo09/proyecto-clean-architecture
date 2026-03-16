// Capa: domain/repository
//
// Define la interfaz UserRepository: el contrato que el dominio impone sobre
// cualquier mecanismo de persistencia de usuarios. Al ser una interfaz definida
// aquí, el dominio no depende de ninguna implementación concreta (memoria, SQL, etc.).
// Las implementaciones viven en client/repository/memory/ y deben satisfacer este contrato.
package repository

import "gitea.quantex.com.ar/Quantex/QChatV2/domain/entities"

type UserRepository interface {
	Save(user entities.User) error
	FindAll() ([]entities.User, error)
	FindByID(id string) (entities.User, error)
}
