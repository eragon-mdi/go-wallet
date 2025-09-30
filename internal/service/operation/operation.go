package serviceoperation

import (
	"context"
	"time"

	"github.com/eragon-mdi/wallet/internal/domain"
	"github.com/go-faster/errors"
	"github.com/google/uuid"
)

//go:generate mockery --name=WalletService --with-expecter --output=./mocks/ws --exported
type WalletService interface {
	ApplyOperation(context.Context, domain.WalletID, domain.OperationType, domain.Money) (domain.Wallet, error)
}

//go:generate mockery --name=OperationsRepo --with-expecter --output=./mocks/op --exported
type OperationsRepo interface {
	SaveOperation(domain.Operation) error
	UpsertOperation(domain.OperationID, domain.Operation) error
}

//go:generate mockery --name=OperationBackupQueue --with-expecter --output=./mocks/obq --exported
type OperationBackupQueue interface {
	Push(domain.WalletID, domain.Operation) int
	ListenResult(context.Context, domain.WalletID, int) (domain.Operation, error)
}

// TODO: os.operationRepoQueue.Push(op.IdF, op)
// type OperationRepoQueue interface {
// 	Push(string, domain.Operation) int
// }

func (os *OperationService) SubmitBalanceChange(
	ctx context.Context,
	changeOper domain.ChangeBalanceOper,
) (domain.Operation, error) {
	op := domain.BuildOperation().
		FromWallet(changeOper).
		Id(uuid.NewString()).
		CreatedAt(time.Now()).
		Build()

	if err := os.repo.SaveOperation(op); err != nil {
		os.l.Error("service-operation.SubmitBalanceChange failed save operation in repo. Will be trying to save on update", op)
	}

	processingIdx := os.queue.Push(op.WalletIdF, op)

	if processingIdx <= os.cfg.FastPathQueueLimit {
		ctx, cancel := os.ctxWithEarlyTimeout(ctx)
		defer cancel()

		opCompleted, err := os.queue.ListenResult(ctx, op.WalletIdF, processingIdx)
		if err != nil {
			os.l.Error("service-operation.SubmitBalanceChange failed listen result", err)
			return opCompleted, err
		}
		return opCompleted, nil
	}

	return op, domain.OperationAccepted
}

func (os *OperationService) ctxWithEarlyTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	remainging := os.cfg.RemainingTimeout
	if deadline, ok := ctx.Deadline(); ok {
		remainging = time.Until(deadline) - os.cfg.RemainingSafetyMargin
		if remainging <= 0 {
			remainging = 1 * time.Millisecond
		}
	}

	return context.WithTimeout(ctx, remainging)
}

func (os *OperationService) TransactOperation(ctx context.Context, op domain.Operation) (opRes domain.Operation, err error) {
	var (
		wal domain.Wallet
	)

	opRes = op

	defer func() {
		if err != nil {
			opRes.Failed(time.Now())
		} else {
			opRes.Complete(wal.LastUpdate, wal.Balance)
		}

		if err := os.repo.UpsertOperation(op.IdF, op); err != nil {
			os.l.Errorf("service-operation.TransactOperation failed save operation in repo", op)
			// чтобы точно не потерять операцию
			// TODO: os.operationQueue.Push(op.IdF, op)
		}
	}()

	for attempt := range os.cfg.TransactOperationRetries {

		wal, err = os.walservice.ApplyOperation(ctx, op.WalletIdF, op.TypeF, op.AmountF)
		if err == nil {
			return opRes, nil
		}

		// бизнес ошибка прокидывается обратно для обработки
		var ew *domain.ErrWallet
		if errors.As(err, &ew) {
			return opRes, err
		}

		select {
		case <-ctx.Done():
			os.l.Errorf("service-operation.TransactOperation failed transact operation, cause: ctx:", context.Cause(ctx), op)
			return domain.Operation{}, err
		case <-time.After(os.cfg.RetriesInterval):
			os.l.Info("service-operation.TransactOperation retrie №%d transact operation", attempt, op)
		}
	}

	return domain.Operation{}, err
}
