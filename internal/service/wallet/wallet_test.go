package servicewallet

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/eragon-mdi/wallet/internal/domain"
	"go.uber.org/zap"

	cw "github.com/eragon-mdi/wallet/internal/service/wallet/mocks/cw"
	os "github.com/eragon-mdi/wallet/internal/service/wallet/mocks/os"
	wr "github.com/eragon-mdi/wallet/internal/service/wallet/mocks/wr"
	"github.com/stretchr/testify/mock"
)

func Test_walletService_ChangeBalance(t *testing.T) {
	type fields struct {
		repo         Repository
		operService  OperationService
		singleFlight SingleFlight
		cached       CachedWallets
		l            *zap.SugaredLogger
	}
	type args struct {
		ctx            context.Context
		changedBalance domain.ChangeBalanceOper
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    domain.Operation
		wantErr bool
	}{
		{
			name: "успешное изменение баланса",
			fields: fields{
				repo:         mockRepoWithCheck(true),
				operService:  mockOperServiceWithSubmit(newOperation("op1", "w1", domain.OperationType_Increase, 100, 200, domain.OperationStatusType_Completed)),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWallets(),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx:            context.Background(),
				changedBalance: newChangeBalanceOper("w1", domain.OperationType_Increase, 100),
			},
			want:    newOperation("op1", "w1", domain.OperationType_Increase, 100, 200, domain.OperationStatusType_Completed),
			wantErr: false,
		},
		{
			name: "кошелёк не найден",
			fields: fields{
				repo:         mockRepoWithCheck(false),
				operService:  mockOperServiceWithSubmit(domain.Operation{}),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWallets(),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx:            context.Background(),
				changedBalance: newChangeBalanceOper("w999", domain.OperationType_Increase, 100),
			},
			want:    domain.Operation{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ws := &walletService{
				repo:         tt.fields.repo,
				operService:  tt.fields.operService,
				singleFlight: tt.fields.singleFlight,
				cached:       tt.fields.cached,
				l:            tt.fields.l,
			}
			got, err := ws.ChangeBalance(tt.args.ctx, tt.args.changedBalance)
			if (err != nil) != tt.wantErr {
				t.Errorf("walletService.ChangeBalance() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("walletService.ChangeBalance() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_walletService_GetBalance(t *testing.T) {
	type fields struct {
		repo         Repository
		operService  OperationService
		singleFlight SingleFlight
		cached       CachedWallets
		l            *zap.SugaredLogger
	}
	type args struct {
		ctx context.Context
		id  domain.WalletID
	}
	tests := []struct {
		name       string
		fields     fields
		args       args
		wantWallet domain.Wallet
		wantErr    bool
	}{
		{
			name: "баланс из кэша",
			fields: fields{
				repo:         mockRepo(),
				operService:  mockOperService(),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWalletsWithWallet(newWallet("w1", 100)),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx: context.Background(),
				id:  domain.WalletIdFromString("w1"),
			},
			wantWallet: newWallet("w1", 100),
			wantErr:    false,
		},
		{
			name: "баланс из репозитория",
			fields: fields{
				repo:         mockRepoWithGetBalance(newWallet("w2", 150)),
				operService:  mockOperService(),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWallets(),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx: context.Background(),
				id:  domain.WalletIdFromString("w2"),
			},
			wantWallet: newWallet("w2", 150),
			wantErr:    false,
		},
		{
			name: "кошелёк не найден",
			fields: fields{
				repo:         mockRepoWithGetBalanceError(domain.ErrNotFound),
				operService:  mockOperService(),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWallets(),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx: context.Background(),
				id:  domain.WalletIdFromString("w999"),
			},
			wantWallet: domain.Wallet{},
			wantErr:    true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ws := &walletService{
				repo:         tt.fields.repo,
				operService:  tt.fields.operService,
				singleFlight: tt.fields.singleFlight,
				cached:       tt.fields.cached,
				l:            tt.fields.l,
			}
			gotWallet, err := ws.GetBalance(tt.args.ctx, tt.args.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("walletService.GetBalance() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotWallet, tt.wantWallet) {
				t.Errorf("walletService.GetBalance() = %v, want %v", gotWallet, tt.wantWallet)
			}
		})
	}
}

func Test_walletService_ApplyOperation(t *testing.T) {
	type fields struct {
		repo         Repository
		operService  OperationService
		singleFlight SingleFlight
		cached       CachedWallets
		l            *zap.SugaredLogger
	}
	type args struct {
		ctx    context.Context
		id     domain.WalletID
		opType domain.OperationType
		amount domain.Money
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantWal domain.Wallet
		wantErr bool
	}{
		{
			name: "успешное увеличение баланса",
			fields: fields{
				repo:         mockRepoWithIncrease(newWallet("w1", 200)),
				operService:  mockOperService(),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWallets(),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx:    context.Background(),
				id:     domain.WalletIdFromString("w1"),
				opType: domain.OperationType_Increase,
				amount: domain.MoneyFromInt(100),
			},
			wantWal: newWallet("w1", 200),
			wantErr: false,
		},
		{
			name: "успешное уменьшение баланса",
			fields: fields{
				repo:         mockRepoWithDecrease(newWallet("w1", 50)),
				operService:  mockOperService(),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWallets(),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx:    context.Background(),
				id:     domain.WalletIdFromString("w1"),
				opType: domain.OperationType_Decrease,
				amount: domain.MoneyFromInt(50),
			},
			wantWal: newWallet("w1", 50),
			wantErr: false,
		},
		{
			name: "недостаточно средств",
			fields: fields{
				repo:         mockRepoWithDecreaseError(domain.ErrCantDecrease),
				operService:  mockOperService(),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWallets(),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx:    context.Background(),
				id:     domain.WalletIdFromString("w1"),
				opType: domain.OperationType_Decrease,
				amount: domain.MoneyFromInt(1000),
			},
			wantWal: domain.Wallet{},
			wantErr: true,
		},
		{
			name: "кошелёк не найден",
			fields: fields{
				repo:         mockRepoWithDecreaseError(domain.ErrNotFound),
				operService:  mockOperService(),
				singleFlight: &simpleSingleFlight{},
				cached:       mockCachedWallets(),
				l:            zap.NewNop().Sugar(),
			},
			args: args{
				ctx:    context.Background(),
				id:     domain.WalletIdFromString("w999"),
				opType: domain.OperationType_Decrease,
				amount: domain.MoneyFromInt(100),
			},
			wantWal: domain.Wallet{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ws := &walletService{
				repo:         tt.fields.repo,
				operService:  tt.fields.operService,
				singleFlight: tt.fields.singleFlight,
				cached:       tt.fields.cached,
				l:            tt.fields.l,
			}
			gotWal, err := ws.ApplyOperation(tt.args.ctx, tt.args.id, tt.args.opType, tt.args.amount)
			if (err != nil) != tt.wantErr {
				t.Errorf("walletService.ApplyOperation() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotWal, tt.wantWal) {
				t.Errorf("walletService.ApplyOperation() = %v, want %v", gotWal, tt.wantWal)
			}
		})
	}
}

func Test_walletService_GetBalance_timeout(t *testing.T) {
	repo := &wr.WalletRepo{}
	repo.On("GetBalance", mock.Anything).Return(func(_ domain.WalletID) domain.Wallet {
		return domain.Wallet{}
	}, func(_ domain.WalletID) error {
		return errors.New("internal")
	})

	ws := &walletService{
		repo:         repo,
		cached:       mockCachedWallets(),
		singleFlight: &simpleSingleFlight{},
		l:            zap.NewNop().Sugar(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
	defer cancel()

	_, err := ws.GetBalance(ctx, domain.WalletIdFromString("w1"))
	if !errors.Is(err, domain.ErrTimeout) {
		t.Fatalf("expected timeout error, got %v", err)
	}
}

func Test_walletService_ApplyOperation_defaultError(t *testing.T) {
	repo := &wr.WalletRepo{}
	repo.On("IncreaseBalance", mock.Anything, mock.Anything, mock.Anything).
		Return(domain.Wallet{}, errors.New("internal"))
	repo.On("DecreaseBalance", mock.Anything, mock.Anything, mock.Anything).
		Return(domain.Wallet{}, errors.New("internal"))

	ws := &walletService{
		repo:   repo,
		cached: mockCachedWallets(),
		l:      zap.NewNop().Sugar(),
	}

	_, err := ws.ApplyOperation(context.Background(), domain.WalletIdFromString("w1"), domain.OperationType_Increase, domain.MoneyFromInt(100))
	if err == nil || !errors.Is(err, errors.New("internal")) {
		t.Fatalf("expected wrapped internal error, got %v", err)
	}

	_, err = ws.ApplyOperation(context.Background(), domain.WalletIdFromString("w1"), domain.OperationType_Decrease, domain.MoneyFromInt(100))
	if err == nil || !errors.Is(err, errors.New("internal")) {
		t.Fatalf("expected wrapped internal error, got %v", err)
	}
}

func newWallet(id string, balance int) domain.Wallet {
	return domain.Wallet{
		Id:      domain.WalletIdFromString(id),
		Balance: domain.MoneyFromInt(balance),
	}
}

func newChangeBalanceOper(id string, opType domain.OperationType, amount int) domain.ChangeBalanceOper {
	return domain.ChangeBalanceOper{
		WalletId:      domain.WalletIdFromString(id),
		OperationType: opType,
		Amount:        domain.MoneyFromInt(amount),
	}
}

func newOperation(id string, walletID string, opType domain.OperationType, amount int, balanceAfter int, status domain.OperationStatus) domain.Operation {
	return domain.Operation{
		IdF:           domain.OperationID(id),
		WalletIdF:     domain.WalletIdFromString(walletID),
		TypeF:         opType,
		AmountF:       domain.MoneyFromInt(amount),
		BalanceAfterF: domain.MoneyFromInt(balanceAfter),
		StatusF:       status,
	}
}

// ======== Конструкторы моков ========

// мок репозитория с успешной проверкой кошелька
func mockRepoWithCheck(exists bool) *wr.WalletRepo {
	m := &wr.WalletRepo{}
	if exists {
		m.On("CheckWallet", mock.Anything).Return(nil)
	} else {
		m.On("CheckWallet", mock.Anything).Return(domain.ErrNotFound)
	}
	return m
}

// мок OperationService для SubmitBalanceChange
func mockOperServiceWithSubmit(op domain.Operation) *os.OperationService {
	m := &os.OperationService{}
	m.On("SubmitBalanceChange", mock.Anything, mock.Anything).Return(op, nil)
	return m
}

// мок кэша с заранее заданным кошельком
func mockCachedWalletsWithWallet(wallet domain.Wallet) *cw.CachedWallets {
	m := &cw.CachedWallets{}
	m.On("Get", wallet.Id).Return(wallet, nil)
	m.On("Update", mock.Anything, mock.Anything).Return()
	return m
}

// пустой мок кэша
func mockCachedWallets() *cw.CachedWallets {
	m := &cw.CachedWallets{}
	m.On("Get", mock.Anything).Return(domain.Wallet{}, domain.ErrNotFound)
	m.On("Update", mock.Anything, mock.Anything).Return()
	return m
}

// мок репозитория с GetBalance
func mockRepoWithGetBalance(wallet domain.Wallet) *wr.WalletRepo {
	m := &wr.WalletRepo{}
	m.On("GetBalance", wallet.Id).Return(wallet, nil)
	return m
}

// мок репозитория с ошибкой GetBalance
func mockRepoWithGetBalanceError(err error) *wr.WalletRepo {
	m := &wr.WalletRepo{}
	m.On("GetBalance", mock.Anything).Return(domain.Wallet{}, err)
	return m
}

// мок репозитория с IncreaseBalance
func mockRepoWithIncrease(wallet domain.Wallet) *wr.WalletRepo {
	m := &wr.WalletRepo{}
	m.On("IncreaseBalance", mock.Anything, wallet.Id, mock.Anything).Return(wallet, nil)
	return m
}

// мок репозитория с DecreaseBalance
func mockRepoWithDecrease(wallet domain.Wallet) *wr.WalletRepo {
	m := &wr.WalletRepo{}
	m.On("DecreaseBalance", mock.Anything, wallet.Id, mock.Anything).Return(wallet, nil)
	return m
}

// мок репозитория с DecreaseBalance, который возвращает ошибку
func mockRepoWithDecreaseError(err error) *wr.WalletRepo {
	m := &wr.WalletRepo{}
	m.On("DecreaseBalance", mock.Anything, mock.Anything, mock.Anything).Return(domain.Wallet{}, err)
	return m
}

// универсальный мок репозитория (пустой, по умолчанию возвращает ноль/ошибку not found)
func mockRepo() *wr.WalletRepo {
	m := &wr.WalletRepo{}
	m.On("CheckWallet", mock.Anything).Return(nil)
	m.On("GetBalance", mock.Anything).Return(domain.Wallet{}, domain.ErrNotFound)
	m.On("IncreaseBalance", mock.Anything, mock.Anything, mock.Anything).Return(domain.Wallet{}, nil)
	m.On("DecreaseBalance", mock.Anything, mock.Anything, mock.Anything).Return(domain.Wallet{}, nil)
	return m
}

// универсальный мок OperationService (по умолчанию возвращает пустую операцию)
func mockOperService() *os.OperationService {
	m := &os.OperationService{}
	m.On("SubmitBalanceChange", mock.Anything, mock.Anything).Return(domain.Operation{}, nil)
	return m
}

type simpleSingleFlight struct{}

func (s *simpleSingleFlight) Do(_ context.Context, _ domain.WalletID, fn func() error) error {
	return fn()
}

func (s *simpleSingleFlight) DoWithWallet(_ context.Context, _ domain.WalletID, fn func() (domain.Wallet, error)) (domain.Wallet, error) {
	return fn()
}
