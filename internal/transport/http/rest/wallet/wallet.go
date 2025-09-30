package wallettransport

import (
	"context"
	"errors"
	"net/http"

	"github.com/eragon-mdi/wallet/internal/domain"
	"github.com/eragon-mdi/wallet/pkg/validator"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

//go:generate mockery --name=WalletService --with-expecter --output=./mocks --exported
type WalletService interface {
	GetBalance(context.Context, domain.WalletID) (domain.Wallet, error)
	ChangeBalance(context.Context, domain.ChangeBalanceOper) (domain.Operation, error)
}

var (
	ErrBadReqBody = errors.New("bad request body")
	ErrBadId      = errors.New("bad id")
)

// ChangeWalletBalance godoc
// @Summary     Изменить баланс кошелька
// @Description Создаёт операцию изменения баланса (DEPOSIT или WITHDRAW) для указанного кошелька
// @Tags        /api/v1/wallet
// @Accept      json
// @Produce     json
// @Param       request body _ChangeWalletRequest true "Данные операции изменения баланса"
// @Success     200 {object} _ChangeWalletResponse "Баланс успешно изменён"
// @Success     202 {object} _ChangeWalletAcceptedResponse "Операция не выполнена, но принята к обработке"
// @Failure     400 {object} _ErrorBadReqBody "Некорректный JSON или поля запроса"
// @Failure     404 {object} _ErrorNotFound "Кошелёк не найден"
// @Failure     422 {object} _ErrorValidationErr "Ошибка валидации полей запроса (например, неверный WalletId или Amount)"
// @Router      /api/v1/wallet [post]
func (wt *walletTransport) ChangeWalletBalance(c echo.Context) error {
	var walletReq = &ChangeWalletRequest{}

	wt.l.Infof("ChangeWalletBalance called")

	if err := c.Bind(walletReq); err != nil {
		wt.l.Errorf("failed to bind request: %v", err)
		return echo.NewHTTPError(http.StatusBadRequest, ErrBadReqBody)
	}

	if err := validate(c, walletReq); err != nil {
		wt.l.Errorf("failed validate: %v", err)
		return echo.NewHTTPError(http.StatusUnprocessableEntity, ErrBadReqBody)
	}

	op, err := wt.s.ChangeBalance(ctx(c), walletReq.ToDomain())
	if err != nil {
		if errors.Is(err, domain.OperationAccepted) {
			l := wt.l.With("id", op.IdF.String())
			l.Infof("balance accepted to be changed")
			return c.JSON(http.StatusAccepted, changeWalletResponse(op, nil))
		}

		wt.l.Errorf("failed to change balance: %v", err)
		return err
	}

	l := wt.l.With("id", op.IdF.String())
	l.Infof("balance changed successfully")

	return c.JSON(http.StatusOK, changeWalletResponse(op, operationInfo(op)))
}

// GetWalletBalance godoc
// @Summary     Получить баланс кошелька
// @Description Возвращает текущий баланс кошелька и последние операции по нему
// @Tags        /api/v1/wallet
// @Produce     json
// @Param       id path string true "ID кошелька" Format(uuid)
// @Success     200 {object} _GetWalletResponse "Баланс кошелька и история операций"
// @Failure     404 {object} _ErrorNotFound "Кошелёк не найден"
// @Failure     422 {object} _ErrorBadReqBody "Некорректный ID"
// @Router      /api/v1/wallets/{id} [get]
func (wt *walletTransport) GetWalletBalance(c echo.Context) error {
	id := c.Param("id")

	l := wt.l.With("id", id)
	l.Infof("GetWalletBalance called")

	if err := idValidate(id); err != nil {
		l.Errorf("invalid id, err: %v", err)
		return echo.NewHTTPError(http.StatusUnprocessableEntity, ErrBadId)
	}

	wBalance, err := wt.s.GetBalance(ctx(c), domain.WalletIdFromString(id))
	if err != nil {
		l.Errorf("failed to get balance, err: %v", err)
		return err
	}

	l.Infof("wallet balance retrieved successfully")

	return c.JSON(http.StatusOK, getWalletResponse(wBalance))
}

func validate(c echo.Context, structure any) error {
	return validator.Validate(c.Request().Context(), structure)
}

func idValidate(id string) error {
	_, err := uuid.Parse(id)
	return err
}

func ctx(c echo.Context) context.Context {
	return c.Request().Context()
}
