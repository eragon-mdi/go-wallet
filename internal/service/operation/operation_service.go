package serviceoperation

import (
	"github.com/eragon-mdi/wallet/internal/common/configs"
	"go.uber.org/zap"
)

type OperationService struct {
	repo       Repository
	cfg        *configs.BussinesLogic
	walservice WalletService
	queue      OperationBackupQueue
	l          *zap.SugaredLogger
}

func New(
	r Repository,
	cfg *configs.BussinesLogic,
	ws WalletService,
	l *zap.SugaredLogger,
) *OperationService {
	return &OperationService{
		repo:       r,
		cfg:        cfg,
		walservice: ws,
		l:          l,
	}
}

type Repository interface {
	OperationsRepo
}

func (os *OperationService) SetQueue(q OperationBackupQueue) {
	os.queue = q
}
