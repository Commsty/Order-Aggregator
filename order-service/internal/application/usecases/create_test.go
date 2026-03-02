package usecases

import (
	"context"
	"errors"
	"testing"

	"order-service/internal/application/domain"
	"order-service/internal/application/dto/requests"
	"order-service/internal/application/presenters"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type MockMenuService struct {
	mock.Mock
}

func (m *MockMenuService) OrderData(req *requests.OrderCreationRequest) (*domain.Order, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Order), args.Error(1)
}

type MockOrderService struct {
	mock.Mock
}

func (m *MockOrderService) CreateOrder(ctx context.Context, order *domain.Order) (uuid.UUID, error) {
	args := m.Called(ctx, order)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

type MockIdempotencyService struct {
	mock.Mock
}

func (m *MockIdempotencyService) CheckIdempotency(ctx context.Context, userID uuid.UUID, idempotencyKey string) (uuid.UUID, error) {
	args := m.Called(ctx, userID, idempotencyKey)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func (m *MockIdempotencyService) SetIdempotency(userID uuid.UUID, idempotencyKey string, orderID uuid.UUID) {
	m.Called(userID, idempotencyKey, orderID)
}

type CreateOrderTestSuite struct {
	suite.Suite
	useCase                *CreateOrder
	mockMenuService        *MockMenuService
	mockOrderService       *MockOrderService
	mockIdempotencyService *MockIdempotencyService
	userID                 uuid.UUID
	cafeID                 uuid.UUID
	idempotencyKey         string
	orderID                uuid.UUID
	ctx                    context.Context
}

func (suite *CreateOrderTestSuite) SetupTest() {
	suite.mockMenuService = new(MockMenuService)
	suite.mockOrderService = new(MockOrderService)
	suite.mockIdempotencyService = new(MockIdempotencyService)

	// Используем реальные validator и presenter
	validatorInstance := validator.New()
	presenter := presenters.NewValidationPresenter()

	suite.useCase = NewCreateOrderCmd(
		nil,
		validatorInstance,
		presenter,
		suite.mockMenuService,
		suite.mockOrderService,
		suite.mockIdempotencyService,
	)

	suite.userID = uuid.New()
	suite.cafeID = uuid.New()
	suite.idempotencyKey = "test-key-123"
	suite.orderID = uuid.New()
	suite.ctx = context.Background()
}

func (suite *CreateOrderTestSuite) TestCreateOrder_Success() {
	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: suite.idempotencyKey,
		Positions: []requests.Position{
			{
				MenuItemID: uuid.New(),
				SizeID:     uuid.New(),
				Quantity:   1,
			},
		},
	}

	mockOrder := &domain.Order{
		UserID:         suite.userID,
		IdempotencyKey: suite.idempotencyKey,
		CafeID:         suite.cafeID,
		TotalPrice:     decimal.NewFromInt(100),
		Positions:      []domain.Position{},
	}

	suite.mockIdempotencyService.On("CheckIdempotency", suite.ctx, suite.userID, suite.idempotencyKey).Return(uuid.Nil, nil)
	suite.mockMenuService.On("OrderData", req).Return(mockOrder, nil)
	suite.mockOrderService.On("CreateOrder", suite.ctx, mockOrder).Return(suite.orderID, nil)
	suite.mockIdempotencyService.On("SetIdempotency", suite.userID, suite.idempotencyKey, suite.orderID)

	result, err := suite.useCase.CreateOrder(suite.ctx, req)

	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.orderID, result.OrderID)

	suite.mockIdempotencyService.AssertExpectations(suite.T())
	suite.mockMenuService.AssertExpectations(suite.T())
	suite.mockOrderService.AssertExpectations(suite.T())
	suite.mockIdempotencyService.AssertExpectations(suite.T())
}

func (suite *CreateOrderTestSuite) TestCreateOrder_ValidationError() {
	req := &requests.OrderCreationRequest{
		UserID:         uuid.Nil, // Невалидный UUID
		CafeID:         suite.cafeID,
		IdempotencyKey: suite.idempotencyKey,
		Positions:      []requests.Position{},
	}

	result, err := suite.useCase.CreateOrder(suite.ctx, req)

	require.Error(suite.T(), err)
	assert.Nil(suite.T(), result)

	suite.mockIdempotencyService.AssertNotCalled(suite.T(), "CheckIdempotency")
	suite.mockMenuService.AssertNotCalled(suite.T(), "OrderData")
	suite.mockOrderService.AssertNotCalled(suite.T(), "CreateOrder")
}

func (suite *CreateOrderTestSuite) TestCreateOrder_IdempotencyKeyExists() {
	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: suite.idempotencyKey,
		Positions: []requests.Position{
			{
				MenuItemID: uuid.New(),
				SizeID:     uuid.New(),
				Quantity:   1,
			},
		},
	}

	suite.mockIdempotencyService.On("CheckIdempotency", suite.ctx, suite.userID, suite.idempotencyKey).Return(suite.orderID, nil)

	result, err := suite.useCase.CreateOrder(suite.ctx, req)

	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.orderID, result.OrderID)

	suite.mockIdempotencyService.AssertExpectations(suite.T())
	suite.mockMenuService.AssertNotCalled(suite.T(), "OrderData")
	suite.mockOrderService.AssertNotCalled(suite.T(), "CreateOrder")
	suite.mockIdempotencyService.AssertNotCalled(suite.T(), "SetIdempotency")
}

func (suite *CreateOrderTestSuite) TestCreateOrder_MenuServiceError() {
	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: suite.idempotencyKey,
		Positions: []requests.Position{
			{
				MenuItemID: uuid.New(),
				SizeID:     uuid.New(),
				Quantity:   1,
			},
		},
	}

	menuError := errors.New("menu service error")

	suite.mockIdempotencyService.On("CheckIdempotency", suite.ctx, suite.userID, suite.idempotencyKey).Return(uuid.Nil, nil)
	suite.mockMenuService.On("OrderData", req).Return(nil, menuError)

	result, err := suite.useCase.CreateOrder(suite.ctx, req)

	require.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), menuError, err)

	suite.mockIdempotencyService.AssertExpectations(suite.T())
	suite.mockMenuService.AssertExpectations(suite.T())
	suite.mockOrderService.AssertNotCalled(suite.T(), "CreateOrder")
	suite.mockIdempotencyService.AssertNotCalled(suite.T(), "SetIdempotency")
}

func (suite *CreateOrderTestSuite) TestCreateOrder_OrderServiceError() {
	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: suite.idempotencyKey,
		Positions: []requests.Position{
			{
				MenuItemID: uuid.New(),
				SizeID:     uuid.New(),
				Quantity:   1,
			},
		},
	}

	orderError := errors.New("order service error")
	mockOrder := &domain.Order{
		UserID:     suite.userID,
		TotalPrice: decimal.NewFromInt(100),
	}

	suite.mockIdempotencyService.On("CheckIdempotency", suite.ctx, suite.userID, suite.idempotencyKey).Return(uuid.Nil, nil)
	suite.mockMenuService.On("OrderData", req).Return(mockOrder, nil)
	suite.mockOrderService.On("CreateOrder", suite.ctx, mockOrder).Return(uuid.Nil, orderError)

	result, err := suite.useCase.CreateOrder(suite.ctx, req)

	require.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.Equal(suite.T(), orderError, err)

	suite.mockIdempotencyService.AssertExpectations(suite.T())
	suite.mockMenuService.AssertExpectations(suite.T())
	suite.mockOrderService.AssertExpectations(suite.T())
	suite.mockIdempotencyService.AssertNotCalled(suite.T(), "SetIdempotency")
}

func TestCreateOrderSuite(t *testing.T) {
	suite.Run(t, new(CreateOrderTestSuite))
}
