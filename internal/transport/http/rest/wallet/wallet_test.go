package wallettransport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/eragon-mdi/wallet/internal/domain"
	"github.com/eragon-mdi/wallet/internal/transport/http/rest/wallet/mocks"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func Test_walletTransport_ChangeWalletBalance(t *testing.T) {
	type fields struct {
		s WalletService
		l *zap.SugaredLogger
	}
	type args struct {
		c echo.Context
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "успешное изменение баланса",
			fields: fields{
				s: func() WalletService {
					m := mocks.NewWalletService(t)
					m.EXPECT().
						ChangeBalance(mock.Anything, mock.Anything).
						Return(domain.Operation{IdF: domain.OperationID(uuid.NewString())}, nil)
					return m
				}(),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithValidRequest()},
			wantErr: false,
		},
		{
			name: "ошибка биндинга запроса",
			fields: fields{
				s: mocks.NewWalletService(t),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithInvalidJSON()},
			wantErr: true,
		},
		{
			name: "ошибка валидации",
			fields: fields{
				s: mocks.NewWalletService(t),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithInvalidBody()},
			wantErr: true,
		},
		{
			name: "операция принята, но не выполнена",
			fields: fields{
				s: func() WalletService {
					m := mocks.NewWalletService(t)
					m.EXPECT().
						ChangeBalance(mock.Anything, mock.Anything).
						Return(domain.Operation{IdF: domain.OperationID(uuid.NewString())}, domain.OperationAccepted)
					return m
				}(),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithValidRequest()},
			wantErr: false,
		},
		{
			name: "ошибка сервиса ChangeBalance",
			fields: fields{
				s: func() WalletService {
					m := mocks.NewWalletService(t)
					m.On("ChangeBalance", mock.Anything, mock.Anything).
						Return(domain.Operation{}, errors.New("some error"))
					return m
				}(),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithValidRequest()},
			wantErr: true,
		},
		{
			name: "операция завершена, CompletedAt не nil",
			fields: fields{
				s: func() WalletService {
					m := mocks.NewWalletService(t)

					op := domain.Operation{
						IdF:           domain.OperationID(uuid.NewString()),
						TypeF:         domain.OperationType_Increase,
						AmountF:       domain.MoneyFromInt(100),
						StatusF:       domain.OperationStatusType_Completed,
						BalanceAfterF: domain.MoneyFromInt(200),
						CreatedAtF:    time.Now(),
						CompletedAtF:  time.Now(),
					}

					m.On("ChangeBalance", mock.Anything, mock.Anything).Return(op, nil)
					return m
				}(),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithValidRequest()},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wt := &walletTransport{
				s: tt.fields.s,
				l: tt.fields.l,
			}
			if err := wt.ChangeWalletBalance(tt.args.c); (err != nil) != tt.wantErr {
				t.Errorf("walletTransport.ChangeWalletBalance() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_walletTransport_GetWalletBalance(t *testing.T) {
	type fields struct {
		s WalletService
		l *zap.SugaredLogger
	}
	type args struct {
		c echo.Context
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{
			name: "успешное получение баланса",
			fields: fields{
				s: func() WalletService {
					m := mocks.NewWalletService(t)
					m.EXPECT().
						GetBalance(mock.Anything, mock.Anything).
						Return(domain.Wallet{Id: domain.WalletID(uuid.NewString()), Balance: 100}, nil)
					return m
				}(),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithValidId()},
			wantErr: false,
		},
		{
			name: "невалидный id",
			fields: fields{
				s: mocks.NewWalletService(t),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithInvalidId()},
			wantErr: true,
		},
		{
			name: "ошибка сервиса",
			fields: fields{
				s: func() WalletService {
					m := mocks.NewWalletService(t)
					m.EXPECT().
						GetBalance(mock.Anything, mock.Anything).
						Return(domain.Wallet{}, errors.New("some error"))
					return m
				}(),
				l: zap.NewNop().Sugar(),
			},
			args:    args{c: mockContextWithValidId()},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wt := &walletTransport{
				s: tt.fields.s,
				l: tt.fields.l,
			}
			if err := wt.GetWalletBalance(tt.args.c); (err != nil) != tt.wantErr {
				t.Errorf("walletTransport.GetWalletBalance() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_validate(t *testing.T) {
	type args struct {
		c         echo.Context
		structure any
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "успешная валидация",
			args: args{
				c:         mockContext(),
				structure: &ChangeWalletRequest{WalletId: uuid.NewString(), Amount: 10, OperationType: "DEPOSIT"},
			},
			wantErr: false,
		},
		{
			name: "ошибка валидации",
			args: args{
				c:         mockContext(),
				structure: &ChangeWalletRequest{WalletId: uuid.NewString(), Amount: -1, OperationType: "DEPOSIT"},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validate(tt.args.c, tt.args.structure); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_idValidate(t *testing.T) {
	type args struct {
		id string
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{name: "валидный uuid", args: args{id: uuid.New().String()}, wantErr: false},
		{name: "невалидный uuid", args: args{id: "not-uuid"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := idValidate(tt.args.id); (err != nil) != tt.wantErr {
				t.Errorf("idValidate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test_ctx(t *testing.T) {
	type args struct {
		c echo.Context
	}
	tests := []struct {
		name string
		args args
		want context.Context
	}{
		{name: "возврат контекста из echo.Context", args: args{c: mockContext()}, want: mockContext().Request().Context()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ctx(tt.args.c); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ctx() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChangeWalletRequest_ToDomain(t *testing.T) {
	validUUID := uuid.NewString()
	tests := []struct {
		name     string
		req      ChangeWalletRequest
		wantType domain.OperationType
		wantAmt  int
	}{
		{
			name: "DEPOSIT -> Increase",
			req: ChangeWalletRequest{
				WalletId:      validUUID,
				OperationType: "DEPOSIT",
				Amount:        100,
			},
			wantType: domain.OperationType_Increase,
			wantAmt:  100,
		},
		{
			name: "WITHDRAW -> Decrease",
			req: ChangeWalletRequest{
				WalletId:      validUUID,
				OperationType: "WITHDRAW",
				Amount:        50,
			},
			wantType: domain.OperationType_Decrease, // <- эта ветка покрывается
			wantAmt:  50,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.req.ToDomain()
			if got.OperationType != tt.wantType {
				t.Errorf("ToDomain() OperationType = %v, want %v", got.OperationType, tt.wantType)
			}
			if got.Amount.Int() != tt.wantAmt {
				t.Errorf("ToDomain() Amount = %v, want %v", got.Amount.Int(), tt.wantAmt)
			}
			if got.WalletId.String() != tt.req.WalletId {
				t.Errorf("ToDomain() WalletId = %v, want %v", got.WalletId, tt.req.WalletId)
			}
		})
	}
}

// --- Контекст с корректным запросом для ChangeWalletBalance ---
func mockContextWithValidRequest() echo.Context {
	e := echo.New()
	reqBody := ChangeWalletRequest{
		WalletId:      uuid.New().String(),
		OperationType: "DEPOSIT",
		Amount:        100,
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(bodyBytes))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec)
}

// --- Контекст с некорректным JSON (ошибка биндинга) ---
func mockContextWithInvalidJSON() echo.Context {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader([]byte("{invalid json}")))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec)
}

// --- Контекст с некорректными данными (ошибка валидации) ---
func mockContextWithInvalidBody() echo.Context {
	e := echo.New()
	reqBody := ChangeWalletRequest{
		WalletId:      "not-a-uuid",
		OperationType: "INVALID_OP",
		Amount:        -10,
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(bodyBytes))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec)
}

// --- Контекст с валидным UUID для GetWalletBalance ---
func mockContextWithValidId() echo.Context {
	e := echo.New()
	id := uuid.New().String()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+id, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(id)
	return c
}

// --- Контекст с невалидным UUID для GetWalletBalance ---
func mockContextWithInvalidId() echo.Context {
	e := echo.New()
	id := "not-a-uuid"
	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/"+id, nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues(id)
	return c
}

// --- Простой мок для validate и ctx тестов ---
func mockContext() echo.Context {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	return e.NewContext(req, rec)
}
