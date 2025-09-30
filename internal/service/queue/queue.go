package queueinternal

import (
	"context"
	"errors"

	"github.com/eragon-mdi/wallet/internal/domain"
	serviceoperation "github.com/eragon-mdi/wallet/internal/service/operation"
	"github.com/eragon-mdi/wallet/pkg/queue"
)

type OperationsQueue interface {
	serviceoperation.OperationBackupQueue
}

type operationServiceExecuter struct {
	os *serviceoperation.OperationService
}

func (a *operationServiceExecuter) Execute(ctx context.Context, op domain.Operation) (domain.Operation, error) {
	return a.os.TransactOperation(ctx, op)
}

type opQueue struct {
	queue.OperationsQueue[domain.WalletID, domain.Operation]
}

func New(ctx context.Context, os *serviceoperation.OperationService) OperationsQueue {
	exe := &operationServiceExecuter{os: os}
	return &opQueue{
		OperationsQueue: queue.New[domain.WalletID, domain.Operation](ctx, exe, 1005),
	}
}

func (oq opQueue) Push(id domain.WalletID, op domain.Operation) int {
	return oq.OperationsQueue.Push(id, op)
}

func (oq opQueue) ListenResult(ctx context.Context, id domain.WalletID, idx int) (domain.Operation, error) {
	lis, err := oq.OperationsQueue.RegisterListener(id, idx)
	if err != nil {
		return domain.Operation{}, err
	}

	select {
	case <-ctx.Done():
		return domain.Operation{}, ctx.Err()
	case opCompleted, ok := <-lis:
		if !ok {
			return domain.Operation{}, errors.New("someone read result")
		}
		if opCompleted.Err != nil {
			return domain.Operation{}, opCompleted.Err
		}
		return *opCompleted.Op, nil
	}
}
