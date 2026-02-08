package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"wallet-service/internal/domain"
	"wallet-service/internal/handler/dto"
	"wallet-service/internal/repository"
	"wallet-service/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockWalletService — мок сервисного слоя для handler-тестов.
type MockWalletService struct {
	mock.Mock
}

func (m *MockWalletService) Create(ctx context.Context, walletID uuid.UUID) error {
	args := m.Called(ctx, walletID)
	return args.Error(0)
}

func (m *MockWalletService) ProcessOperation(ctx context.Context, walletID uuid.UUID, opType domain.OperationType, amount int64) error {
	args := m.Called(ctx, walletID, opType, amount)
	return args.Error(0)
}

func (m *MockWalletService) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	args := m.Called(ctx, walletID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockWalletService) GetWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	args := m.Called(ctx, walletID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Wallet), args.Error(1)
}

// setupApp создаёт Fiber-приложение с роутами для тестирования.
func setupApp(svc service.WalletService) *fiber.App {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})
	h := New(svc)

	api := app.Group("/api/v1")
	api.Post("/wallet", h.PostWallet)
	api.Get("/wallets/:id", h.GetWallet)
	api.Post("/wallets", h.CreateWallet)

	return app
}

// ---------- POST /api/v1/wallet ----------

func TestPostWallet_DepositSuccess(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("ProcessOperation", mock.Anything, walletID, domain.OperationDeposit, int64(1000)).
		Return(nil)

	app := setupApp(mockSvc)

	body, _ := json.Marshal(dto.WalletRequest{
		WalletID:      walletID,
		OperationType: "DEPOSIT",
		Amount:        1000,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPostWallet_WithdrawSuccess(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("ProcessOperation", mock.Anything, walletID, domain.OperationWithdraw, int64(500)).
		Return(nil)

	app := setupApp(mockSvc)

	body, _ := json.Marshal(dto.WalletRequest{
		WalletID:      walletID,
		OperationType: "WITHDRAW",
		Amount:        500,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestPostWallet_InvalidJSON(t *testing.T) {
	mockSvc := new(MockWalletService)
	app := setupApp(mockSvc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader([]byte("not-json")))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "invalid json", errResp.Error)
}

func TestPostWallet_InvalidAmount(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("ProcessOperation", mock.Anything, walletID, domain.OperationDeposit, int64(-100)).
		Return(service.ErrInvalidAmount)

	app := setupApp(mockSvc)

	body, _ := json.Marshal(dto.WalletRequest{
		WalletID:      walletID,
		OperationType: "DEPOSIT",
		Amount:        -100,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "amount must be positive", errResp.Error)
	mockSvc.AssertExpectations(t)
}

func TestPostWallet_InvalidOperationType(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("ProcessOperation", mock.Anything, walletID, domain.OperationType("TRANSFER"), int64(100)).
		Return(service.ErrInvalidOperationType)

	app := setupApp(mockSvc)

	body, _ := json.Marshal(dto.WalletRequest{
		WalletID:      walletID,
		OperationType: "TRANSFER",
		Amount:        100,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "invalid operation type", errResp.Error)
	mockSvc.AssertExpectations(t)
}

func TestPostWallet_WalletNotFound(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("ProcessOperation", mock.Anything, walletID, domain.OperationDeposit, int64(100)).
		Return(repository.ErrWalletNotFound)

	app := setupApp(mockSvc)

	body, _ := json.Marshal(dto.WalletRequest{
		WalletID:      walletID,
		OperationType: "DEPOSIT",
		Amount:        100,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "wallet not found", errResp.Error)
	mockSvc.AssertExpectations(t)
}

func TestPostWallet_InsufficientFunds(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("ProcessOperation", mock.Anything, walletID, domain.OperationWithdraw, int64(9999)).
		Return(repository.ErrInsufficientFunds)

	app := setupApp(mockSvc)

	body, _ := json.Marshal(dto.WalletRequest{
		WalletID:      walletID,
		OperationType: "WITHDRAW",
		Amount:        9999,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "insufficient funds", errResp.Error)
	mockSvc.AssertExpectations(t)
}

func TestPostWallet_InternalError(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("ProcessOperation", mock.Anything, walletID, domain.OperationDeposit, int64(100)).
		Return(errors.New("db connection lost"))

	app := setupApp(mockSvc)

	body, _ := json.Marshal(dto.WalletRequest{
		WalletID:      walletID,
		OperationType: "DEPOSIT",
		Amount:        100,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "internal error", errResp.Error)
	mockSvc.AssertExpectations(t)
}

// ---------- GET /api/v1/wallets/:id ----------

func TestGetWallet_Success(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("GetBalance", mock.Anything, walletID).
		Return(int64(5000), nil)

	app := setupApp(mockSvc)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/wallets/%s", walletID), nil)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var balResp dto.BalanceResponse
	decodeBody(t, resp, &balResp)
	assert.Equal(t, walletID, balResp.WalletID)
	assert.Equal(t, int64(5000), balResp.Balance)
	mockSvc.AssertExpectations(t)
}

func TestGetWallet_InvalidUUID(t *testing.T) {
	mockSvc := new(MockWalletService)
	app := setupApp(mockSvc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/not-a-uuid", nil)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "invalid uuid", errResp.Error)
}

func TestGetWallet_WalletNotFound(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("GetBalance", mock.Anything, walletID).
		Return(int64(0), repository.ErrWalletNotFound)

	app := setupApp(mockSvc)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/wallets/%s", walletID), nil)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "wallet not found", errResp.Error)
	mockSvc.AssertExpectations(t)
}

func TestGetWallet_InternalError(t *testing.T) {
	mockSvc := new(MockWalletService)
	walletID := uuid.New()

	mockSvc.On("GetBalance", mock.Anything, walletID).
		Return(int64(0), errors.New("db timeout"))

	app := setupApp(mockSvc)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/wallets/%s", walletID), nil)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "internal error", errResp.Error)
	mockSvc.AssertExpectations(t)
}

// ---------- POST /api/v1/wallets ----------

func TestCreateWallet_Success(t *testing.T) {
	mockSvc := new(MockWalletService)

	mockSvc.On("Create", mock.Anything, mock.AnythingOfType("uuid.UUID")).
		Return(nil)

	app := setupApp(mockSvc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallets", nil)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var createResp dto.CreateWalletResponse
	decodeBody(t, resp, &createResp)
	assert.NotEqual(t, uuid.Nil, createResp.WalletID)
	mockSvc.AssertExpectations(t)
}

func TestCreateWallet_InternalError(t *testing.T) {
	mockSvc := new(MockWalletService)

	mockSvc.On("Create", mock.Anything, mock.AnythingOfType("uuid.UUID")).
		Return(errors.New("db error"))

	app := setupApp(mockSvc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/wallets", nil)

	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	var errResp dto.ErrorResponse
	decodeBody(t, resp, &errResp)
	assert.Equal(t, "internal error", errResp.Error)
	mockSvc.AssertExpectations(t)
}

// ---------- helpers ----------

func decodeBody(t *testing.T, resp *http.Response, dest interface{}) {
	t.Helper()
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, dest))
}
