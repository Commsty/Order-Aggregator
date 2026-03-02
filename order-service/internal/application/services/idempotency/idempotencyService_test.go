package idempsrv

import (
	"context"
	"errors"
	"testing"
	"time"

	"order-service/internal/application/domain"
	apperr "order-service/internal/application/errors"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type MockKVRepository struct {
	mock.Mock
}

func (m *MockKVRepository) GetIdempotencyOrder(ctx context.Context, userID uuid.UUID, idempotencyKey string) (uuid.UUID, error) {
	args := m.Called(ctx, userID, idempotencyKey)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *MockKVRepository) SetIdempotencyOrder(ctx context.Context, userID uuid.UUID, idempotencyKey string, orderID uuid.UUID) (uuid.UUID, error) {
	args := m.Called(ctx, userID, idempotencyKey, orderID)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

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

type IdempotencyServiceTestSuite struct {
	suite.Suite
	service        *idempotencyService
	mockKV         *MockKVRepository
	mockDB         *MockOrderRepository
	userID         uuid.UUID
	idempotencyKey string
	orderID        uuid.UUID
	ctx            context.Context
}

func (suite *IdempotencyServiceTestSuite) SetupTest() {
	suite.mockKV = new(MockKVRepository)
	suite.mockDB = new(MockOrderRepository)
	suite.service = NewIdempotencyService(nil, suite.mockKV, suite.mockDB)

	suite.userID = uuid.New()
	suite.idempotencyKey = "test-key-123"
	suite.orderID = uuid.New()
	suite.ctx = context.Background()
}

// order found in cache
func (suite *IdempotencyServiceTestSuite) TestCheckIdempotency_FoundInCache() {
	// Arrange
	suite.mockKV.On("GetIdempotencyOrder", suite.ctx, suite.userID, suite.idempotencyKey).
		Return(suite.orderID, nil)

	// Act
	result, err := suite.service.CheckIdempotency(suite.ctx, suite.userID, suite.idempotencyKey)

	// Assert
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.orderID, result)
	suite.mockKV.AssertExpectations(suite.T())
	suite.mockDB.AssertNotCalled(suite.T(), "GetByIdempotencyKey")
}

// order not found in cache, found in db
func (suite *IdempotencyServiceTestSuite) TestCheckIdempotency_FoundInDB() {
	// Arrange - Redis возвращает ОШИБКУ (не "не найдено")
	suite.mockKV.On("GetIdempotencyOrder", suite.ctx, suite.userID, suite.idempotencyKey).
		Return(uuid.Nil, errors.New("redis connection failed"))
	suite.mockDB.On("GetByIdempotencyKey", suite.ctx, suite.userID, suite.idempotencyKey).
		Return(suite.orderID, nil)

	// Act
	result, err := suite.service.CheckIdempotency(suite.ctx, suite.userID, suite.idempotencyKey)

	// Assert
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.orderID, result)
	suite.mockKV.AssertExpectations(suite.T())
	suite.mockDB.AssertExpectations(suite.T())
}

// order not found
func (suite *IdempotencyServiceTestSuite) TestCheckIdempotency_NotFoundAnywhere() {
	// Arrange
	suite.mockKV.On("GetIdempotencyOrder", suite.ctx, suite.userID, suite.idempotencyKey).
		Return(uuid.Nil, errors.New("redis connection failed"))
	suite.mockDB.On("GetByIdempotencyKey", suite.ctx, suite.userID, suite.idempotencyKey).
		Return(uuid.Nil, apperr.ErrIdempotencyKeyNotFound)

	// Act
	result, err := suite.service.CheckIdempotency(suite.ctx, suite.userID, suite.idempotencyKey)

	// Assert
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), uuid.Nil, result)
	suite.mockKV.AssertExpectations(suite.T())
	suite.mockDB.AssertExpectations(suite.T())
}

// set idempotency
func (suite *IdempotencyServiceTestSuite) TestSetIdempotency_Success() {
	// Arrange
	suite.mockKV.On("SetIdempotencyOrder", mock.AnythingOfType("*context.timerCtx"),
		suite.userID, suite.idempotencyKey, suite.orderID).
		Return(suite.orderID, nil)

	// Act - вызываем SetIdempotency
	suite.service.SetIdempotency(suite.userID, suite.idempotencyKey, suite.orderID)

	// Assert - даем время на выполнение горутины
	time.Sleep(100 * time.Millisecond)
	suite.mockKV.AssertExpectations(suite.T())
}

func TestIdempotencyServiceSuite(t *testing.T) {
	suite.Run(t, new(IdempotencyServiceTestSuite))
}
