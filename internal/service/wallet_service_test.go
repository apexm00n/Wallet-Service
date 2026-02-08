package service

import (
	"context"
	"testing"

	"wallet-service/internal/domain"
	"wallet-service/internal/repository"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// мок репозитория для unit-тестов
type MockWalletRepository struct {
	mock.Mock
}

func (m *MockWalletRepository) Deposit(ctx context.Context, walletID uuid.UUID, amount int64) error {
	args := m.Called(ctx, walletID, amount)
	return args.Error(0)
}

func (m *MockWalletRepository) Withdraw(ctx context.Context, walletID uuid.UUID, amount int64) error {
	args := m.Called(ctx, walletID, amount)
	return args.Error(0)
}

func (m *MockWalletRepository) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	args := m.Called(ctx, walletID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockWalletRepository) GetWallet(ctx context.Context, walletID uuid.UUID) (*domain.Wallet, error) {
	args := m.Called(ctx, walletID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Wallet), args.Error(1)
}

func (m *MockWalletRepository) Exists(ctx context.Context, walletID uuid.UUID) (bool, error) {
	args := m.Called(ctx, walletID)
	return args.Bool(0), args.Error(1)
}

func (m *MockWalletRepository) Create(ctx context.Context, walletID uuid.UUID) error {
	args := m.Called(ctx, walletID)
	return args.Error(0)
}

func TestWalletService_Create(t *testing.T) {
	tests := []struct {
		name          string
		walletID      uuid.UUID
		mockSetup     func(*MockWalletRepository)
		expectedError error
	}{
		{
			name:     "success",
			walletID: uuid.New(),
			mockSetup: func(m *MockWalletRepository) {
				m.On("Create", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:     "wallet already exists",
			walletID: uuid.New(),
			mockSetup: func(m *MockWalletRepository) {
				m.On("Create", mock.Anything, mock.Anything).Return(repository.ErrWalletAlreadyExists)
			},
			expectedError: repository.ErrWalletAlreadyExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockWalletRepository)
			tt.mockSetup(mockRepo)

			svc := New(mockRepo, zerolog.Nop())
			err := svc.Create(context.Background(), tt.walletID)

			assert.Equal(t, tt.expectedError, err)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestWalletService_ProcessOperation_Deposit(t *testing.T) {
	walletID := uuid.New()
	amount := int64(100)

	tests := []struct {
		name          string
		amount        int64
		mockSetup     func(*MockWalletRepository)
		expectedError error
	}{
		{
			name:   "success",
			amount: amount,
			mockSetup: func(m *MockWalletRepository) {
				m.On("Deposit", mock.Anything, walletID, amount).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:   "wallet not found",
			amount: amount,
			mockSetup: func(m *MockWalletRepository) {
				m.On("Deposit", mock.Anything, walletID, amount).Return(repository.ErrWalletNotFound)
			},
			expectedError: repository.ErrWalletNotFound,
		},
		{
			name:          "invalid amount (zero)",
			amount:        0,
			mockSetup:     func(m *MockWalletRepository) {},
			expectedError: ErrInvalidAmount,
		},
		{
			name:          "invalid amount (negative)",
			amount:        -100,
			mockSetup:     func(m *MockWalletRepository) {},
			expectedError: ErrInvalidAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockWalletRepository)
			tt.mockSetup(mockRepo)

			svc := New(mockRepo, zerolog.Nop())
			err := svc.ProcessOperation(context.Background(), walletID, domain.OperationDeposit, tt.amount)

			assert.Equal(t, tt.expectedError, err)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestWalletService_ProcessOperation_Withdraw(t *testing.T) {
	walletID := uuid.New()
	amount := int64(50)

	tests := []struct {
		name          string
		amount        int64
		mockSetup     func(*MockWalletRepository)
		expectedError error
	}{
		{
			name:   "success",
			amount: amount,
			mockSetup: func(m *MockWalletRepository) {
				m.On("Withdraw", mock.Anything, walletID, amount).Return(nil)
			},
			expectedError: nil,
		},
		{
			name:   "insufficient funds",
			amount: amount,
			mockSetup: func(m *MockWalletRepository) {
				m.On("Withdraw", mock.Anything, walletID, amount).Return(repository.ErrInsufficientFunds)
			},
			expectedError: repository.ErrInsufficientFunds,
		},
		{
			name:   "wallet not found",
			amount: amount,
			mockSetup: func(m *MockWalletRepository) {
				m.On("Withdraw", mock.Anything, walletID, amount).Return(repository.ErrWalletNotFound)
			},
			expectedError: repository.ErrWalletNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockWalletRepository)
			tt.mockSetup(mockRepo)

			svc := New(mockRepo, zerolog.Nop())
			err := svc.ProcessOperation(context.Background(), walletID, domain.OperationWithdraw, tt.amount)

			assert.Equal(t, tt.expectedError, err)
			mockRepo.AssertExpectations(t)
		})
	}
}

func TestWalletService_ProcessOperation_InvalidOperationType(t *testing.T) {
	mockRepo := new(MockWalletRepository)
	svc := New(mockRepo, zerolog.Nop())

	err := svc.ProcessOperation(context.Background(), uuid.New(), domain.OperationType("INVALID"), 100)

	assert.Equal(t, ErrInvalidOperationType, err)
}

func TestWalletService_GetBalance(t *testing.T) {
	walletID := uuid.New()
	expectedBalance := int64(1000)

	mockRepo := new(MockWalletRepository)
	mockRepo.On("GetBalance", mock.Anything, walletID).Return(expectedBalance, nil)

	svc := New(mockRepo, zerolog.Nop())
	balance, err := svc.GetBalance(context.Background(), walletID)

	assert.NoError(t, err)
	assert.Equal(t, expectedBalance, balance)
	mockRepo.AssertExpectations(t)
}
