package servicewallet

import (
	serviceoperation "github.com/eragon-mdi/wallet/internal/service/operation"
	wallettransport "github.com/eragon-mdi/wallet/internal/transport/http/rest/wallet"
	"go.uber.org/zap"
)

type WalletService interface {
	wallettransport.WalletService
	serviceoperation.WalletService
}

type walletService struct {
	repo         Repository
	operService  OperationService
	singleFlight SingleFlight
	cached       CachedWallets
	l            *zap.SugaredLogger
}

func New(
	r Repository,
	os OperationService,
	sf SingleFlight,
	c CachedWallets,
	l *zap.SugaredLogger,
) WalletService {
	return &walletService{
		repo:         r,
		operService:  os,
		singleFlight: sf,
		cached:       c,
		l:            l,
	}
}

type Repository interface {
	WalletRepo
}
