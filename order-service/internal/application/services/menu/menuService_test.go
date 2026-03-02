package menusrv

import (
	"testing"

	"order-service/internal/application/domain"
	"order-service/internal/application/dto/requests"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

type MockMenuClient struct {
	mock.Mock
}

func (m *MockMenuClient) ItemByID(id uuid.UUID) (*domain.Item, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Item), args.Error(1)
}

func (m *MockMenuClient) SizeByID(id uuid.UUID) (*domain.Size, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Size), args.Error(1)
}

func (m *MockMenuClient) ToppingByID(id uuid.UUID) (*domain.Topping, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Topping), args.Error(1)
}

type MenuServiceTestSuite struct {
	suite.Suite
	service    *menuService
	mockClient *MockMenuClient
	userID     uuid.UUID
	cafeID     uuid.UUID
	itemID     uuid.UUID
	sizeID     uuid.UUID
	toppingID  uuid.UUID
}

func (suite *MenuServiceTestSuite) SetupTest() {
	suite.mockClient = new(MockMenuClient)
	suite.service = NewMenuService(nil, suite.mockClient)

	suite.userID = uuid.New()
	suite.cafeID = uuid.New()
	suite.itemID = uuid.New()
	suite.sizeID = uuid.New()
	suite.toppingID = uuid.New()
}

func (suite *MenuServiceTestSuite) TestOrderData_Success() {
	testItem := &domain.Item{
		Name:  "Coffee",
		Price: decimal.NewFromInt(100),
	}

	testSize := &domain.Size{
		Name:            "Large",
		PriceDifference: decimal.NewFromInt(20),
	}

	testTopping := &domain.Topping{
		Name:  "Sugar",
		Price: decimal.NewFromInt(10),
	}

	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: "test-key",
		Positions: []requests.Position{
			{
				MenuItemID: suite.itemID,
				SizeID:     suite.sizeID,
				Quantity:   2,
				Toppings: []requests.Topping{
					{ToppingID: suite.toppingID, Portion: 1},
				},
			},
		},
	}

	suite.mockClient.On("ItemByID", suite.itemID).Return(testItem, nil)
	suite.mockClient.On("SizeByID", suite.sizeID).Return(testSize, nil)
	suite.mockClient.On("ToppingByID", suite.toppingID).Return(testTopping, nil)

	result, err := suite.service.OrderData(req)

	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.userID, result.UserID)
	assert.Equal(suite.T(), suite.cafeID, result.CafeID)
	assert.Equal(suite.T(), "Coffee", result.Positions[0].Item.Name)
	assert.Equal(suite.T(), "Large", result.Positions[0].Size.Name)
	assert.Equal(suite.T(), 1, len(result.Positions[0].Toppings))

	expectedPrice := decimal.NewFromInt(260)
	assert.True(suite.T(), expectedPrice.Equal(result.TotalPrice),
		"Expected %s, got %s", expectedPrice.String(), result.TotalPrice.String())

	suite.mockClient.AssertExpectations(suite.T())
}

func (suite *MenuServiceTestSuite) TestOrderData_ItemError() {
	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: "test-key",
		Positions: []requests.Position{
			{
				MenuItemID: suite.itemID,
				SizeID:     suite.sizeID,
				Quantity:   1,
			},
		},
	}

	suite.mockClient.On("ItemByID", suite.itemID).Return(nil, assert.AnError)

	result, err := suite.service.OrderData(req)

	require.Error(suite.T(), err)
	assert.Nil(suite.T(), result)

	suite.mockClient.AssertExpectations(suite.T())
	suite.mockClient.AssertNotCalled(suite.T(), "SizeByID")
	suite.mockClient.AssertNotCalled(suite.T(), "ToppingByID")
}

func (suite *MenuServiceTestSuite) TestOrderData_SizeError() {
	testItem := &domain.Item{
		Name:  "Coffee",
		Price: decimal.NewFromInt(100),
	}

	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: "test-key",
		Positions: []requests.Position{
			{
				MenuItemID: suite.itemID,
				SizeID:     suite.sizeID,
				Quantity:   1,
			},
		},
	}

	suite.mockClient.On("ItemByID", suite.itemID).Return(testItem, nil)
	suite.mockClient.On("SizeByID", suite.sizeID).Return(nil, assert.AnError)

	result, err := suite.service.OrderData(req)

	require.Error(suite.T(), err)
	assert.Nil(suite.T(), result)

	suite.mockClient.AssertExpectations(suite.T())
	suite.mockClient.AssertNotCalled(suite.T(), "ToppingByID")
}

func (suite *MenuServiceTestSuite) TestOrderData_ToppingError() {
	testItem := &domain.Item{
		Name:  "Coffee",
		Price: decimal.NewFromInt(100),
	}

	testSize := &domain.Size{
		Name:            "Large",
		PriceDifference: decimal.NewFromInt(20),
	}

	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: "test-key",
		Positions: []requests.Position{
			{
				MenuItemID: suite.itemID,
				SizeID:     suite.sizeID,
				Quantity:   1,
				Toppings: []requests.Topping{
					{ToppingID: suite.toppingID, Portion: 1},
				},
			},
		},
	}

	suite.mockClient.On("ItemByID", suite.itemID).Return(testItem, nil)
	suite.mockClient.On("SizeByID", suite.sizeID).Return(testSize, nil)
	suite.mockClient.On("ToppingByID", suite.toppingID).Return(nil, assert.AnError)

	result, err := suite.service.OrderData(req)

	require.Error(suite.T(), err)
	assert.Nil(suite.T(), result)

	suite.mockClient.AssertExpectations(suite.T())
}

func (suite *MenuServiceTestSuite) TestOrderData_EmptyPositions() {
	req := &requests.OrderCreationRequest{
		UserID:         suite.userID,
		CafeID:         suite.cafeID,
		IdempotencyKey: "test-key",
		Positions:      []requests.Position{},
	}

	result, err := suite.service.OrderData(req)

	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), suite.userID, result.UserID)
	assert.Equal(suite.T(), suite.cafeID, result.CafeID)
	assert.Empty(suite.T(), result.Positions)
	assert.True(suite.T(), decimal.Zero.Equal(result.TotalPrice))

	suite.mockClient.AssertNotCalled(suite.T(), "ItemByID")
	suite.mockClient.AssertNotCalled(suite.T(), "SizeByID")
	suite.mockClient.AssertNotCalled(suite.T(), "ToppingByID")
}

func TestMenuServiceSuite(t *testing.T) {
	suite.Run(t, new(MenuServiceTestSuite))
}
