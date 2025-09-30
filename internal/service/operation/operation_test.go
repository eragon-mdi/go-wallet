package serviceoperation

import (
	"context"
	"testing"
	"time"

	"github.com/eragon-mdi/wallet/internal/common/configs"
	"github.com/eragon-mdi/wallet/internal/domain"
	obq "github.com/eragon-mdi/wallet/internal/service/operation/mocks/obq"
	op "github.com/eragon-mdi/wallet/internal/service/operation/mocks/op"
	ws "github.com/eragon-mdi/wallet/internal/service/operation/mocks/ws"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// Вспомогательные конструкторы для моков
func newMockWalletService(t *testing.T) *ws.WalletService {
	return ws.NewWalletService(t)
}

func newMockRepo(t *testing.T) *op.OperationsRepo {
	return op.NewOperationsRepo(t)
}

func newMockQueue(t *testing.T) *obq.OperationBackupQueue {
	return obq.NewOperationBackupQueue(t)
}

func newLogger(t *testing.T) *zap.SugaredLogger {
	logger, _ := zap.NewDevelopment()
	return logger.Sugar()
}

func newTestOperationService(t *testing.T) *OperationService {
	return &OperationService{
		repo:       newMockRepo(t),
		walservice: newMockWalletService(t),
		queue:      newMockQueue(t),
		l:          newLogger(t),
		cfg: &configs.BussinesLogic{
			FastPathQueueLimit:       2,
			RemainingTimeout:         50 * time.Millisecond,
			RemainingSafetyMargin:    5 * time.Millisecond,
			TransactOperationRetries: 1,
			RetriesInterval:          10 * time.Millisecond,
		},
	}
}

func TestOperationService_SubmitBalanceChange_cases(t *testing.T) {
	ctx := context.Background()
	opService := newTestOperationService(t)

	walletID := domain.WalletID(uuid.NewString())
	opCompleted := domain.BuildOperation().
		Id("op-id").
		CreatedAt(time.Now()).
		FromWallet(domain.ChangeBalanceOper{
			WalletId:      walletID,
			OperationType: domain.OperationType_Increase,
			Amount:        100,
		}).
		Build()

	tests := []struct {
		name       string
		mockSetup  func()
		changeOper domain.ChangeBalanceOper
		wantOpID   string
		wantErr    bool
	}{
		{
			name: "успешная быстрая обработка",
			mockSetup: func() {
				opService.queue.(*obq.OperationBackupQueue).
					On("Push", mock.AnythingOfType("domain.WalletID"), mock.Anything).
					Return(1)
				opService.queue.(*obq.OperationBackupQueue).
					On("ListenResult", mock.Anything, mock.AnythingOfType("domain.WalletID"), mock.AnythingOfType("int")).
					Return(opCompleted, nil)
				opService.repo.(*op.OperationsRepo).
					On("SaveOperation", mock.Anything).
					Return(nil)
			},
			changeOper: domain.ChangeBalanceOper{
				WalletId:      walletID,
				OperationType: domain.OperationType_Increase,
				Amount:        100,
			},
			wantOpID: "op-id",
			wantErr:  false,
		},
		{
			name: "очередь длинная, операция принята без ожидания",
			mockSetup: func() {
				opService.queue.(*obq.OperationBackupQueue).
					On("Push", mock.AnythingOfType("domain.WalletID"), mock.Anything).
					Return(10)
				opService.repo.(*op.OperationsRepo).
					On("SaveOperation", mock.Anything).
					Return(nil)
			},
			changeOper: domain.ChangeBalanceOper{
				WalletId:      walletID,
				OperationType: domain.OperationType_Increase,
				Amount:        50,
			},
			wantOpID: "",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mockSetup()
			got, err := opService.SubmitBalanceChange(ctx, tt.changeOper)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantOpID != "" && got.IdF.String() != tt.wantOpID {
				t.Errorf("got IdF = %v, want %v", got.IdF, tt.wantOpID)
			}
		})
	}
}
