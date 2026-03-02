package dual

import (
	"github.com/francisco/proyecto-clean-architecture/client/server/rest"
	"github.com/francisco/proyecto-clean-architecture/domain"
)

type Dual struct {
	rest *rest.Handler
}

func New(svc *domain.MessageService) *Dual {
	return &Dual{
		rest: rest.NewHandler(svc),
	}
}
