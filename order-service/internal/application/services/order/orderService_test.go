package ordersrv

import (
	"context"
	"errors"
	"testing"

	"order-service/internal/application/domain"
	apperr "order-service/internal/application/errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type MockOrderRepository struct {
	mock.Mock
}

func (m *MockOrderRepository) CreateOrder(ctx context.Context, order *domain.Order) (uuid.UUID, error) {
	args := m.Called(ctx, order)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *MockOrderRepository) GetByIdempotencyKey(ctx context.Context, userID uuid.UUID, idempotencyKey string) (uuid.UUID, error) {
	args := m.Called(ctx, userID, idempotencyKey)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

type OrderServiceTestSuite struct {
	suite.Suite
	service        *orderService
	mockDB         *MockOrderRepository
	userID         uuid.UUID
	idempotencyKey string
	orderID        uuid.UUID
	ctx            context.Context
	order          *domain.Order
}

func (suite *OrderServiceTestSuite) SetupTest() {
	suite.mockDB = new(MockOrderRepository)
	suite.service = NewOrderService(nil, suite.mockDB)

	suite.userID = uuid.New()
	suite.idempotencyKey = "test-key-123"
	suite.orderID = uuid.New()
	suite.ctx = context.Background()

	suite.order = &domain.Order{
		UserID:         suite.userID,
		IdempotencyKey: suite.idempotencyKey,
		CafeID:         uuid.New(),
		TotalPrice:     decimal.NewFromInt(1000),
		Positions:      []domain.Position{},
	}
}

// order created
func (suite *OrderServiceTestSuite) TestCreateOrder_Success() {
	// Arrange
	suite.mockDB.On("CreateOrder", suite.ctx, suite.order).
		Return(suite.orderID, nil)

	// Act
	result, err := suite.service.CreateOrder(suite.ctx, suite.order)

	// Assert
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.orderID, result)
	suite.mockDB.AssertExpectations(suite.T())
	suite.mockDB.AssertNotCalled(suite.T(), "GetByIdempotencyKey")
}

// unique constraint - get fallback
func (suite *OrderServiceTestSuite) TestCreateOrder_UniqueConstraintFallback() {
	// Arrange
	suite.mockDB.On("CreateOrder", suite.ctx, suite.order).
		Return(uuid.Nil, &apperr.AppError{
			InternalError: apperr.ErrUniqueValue,
		})

	suite.mockDB.On("GetByIdempotencyKey", suite.ctx, suite.userID, suite.idempotencyKey).
		Return(suite.orderID, nil)

	// Act
	result, err := suite.service.CreateOrder(suite.ctx, suite.order)

	// Assert
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.orderID, result)
	suite.mockDB.AssertExpectations(suite.T())
}

// fallback error
func (suite *OrderServiceTestSuite) TestCreateOrder_FallbackError() {
	// Arrange
	suite.mockDB.On("CreateOrder", suite.ctx, suite.order).
		Return(uuid.Nil, &apperr.AppError{
			InternalError: apperr.ErrUniqueValue,
		})

	suite.mockDB.On("GetByIdempotencyKey", suite.ctx, suite.userID, suite.idempotencyKey).
		Return(uuid.Nil, errors.New("database connection failed"))

	// Act
	result, err := suite.service.CreateOrder(suite.ctx, suite.order)

	// Assert
	require.Error(suite.T(), err)
	assert.Equal(suite.T(), uuid.Nil, result)
	assert.Contains(suite.T(), err.Error(), "database connection failed")
	suite.mockDB.AssertExpectations(suite.T())
}

// db insertion internal error
func (suite *OrderServiceTestSuite) TestCreateOrder_InternalError() {
	// Arrange
	expectedError := errors.New("database connection failed")
	suite.mockDB.On("CreateOrder", suite.ctx, suite.order).
		Return(uuid.Nil, expectedError)

	// Act
	result, err := suite.service.CreateOrder(suite.ctx, suite.order)

	// Assert
	require.Error(suite.T(), err)
	assert.Equal(suite.T(), uuid.Nil, result)
	assert.Equal(suite.T(), expectedError, err)
	suite.mockDB.AssertExpectations(suite.T())
	suite.mockDB.AssertNotCalled(suite.T(), "GetByIdempotencyKey")
}

func TestOrderServiceSuite(t *testing.T) {
	suite.Run(t, new(OrderServiceTestSuite))
}
