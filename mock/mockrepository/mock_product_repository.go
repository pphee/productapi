package mockrepository

import (
	"context"

	mock "github.com/stretchr/testify/mock"

	model "github.com/pphee/productapi/model"
)

type MockProductRepository struct {
	mock.Mock
}

func (_m *MockProductRepository) Create(ctx context.Context, product *model.Product) error {
	ret := _m.Called(ctx, product)
	return ret.Error(0)
}

func (_m *MockProductRepository) Update(ctx context.Context, id uint, updates map[string]any) error {
	ret := _m.Called(ctx, id, updates)
	return ret.Error(0)
}

func (_m *MockProductRepository) FindByID(ctx context.Context, id uint) (*model.Product, error) {
	ret := _m.Called(ctx, id)
	if p, ok := ret.Get(0).(*model.Product); ok {
		return p, ret.Error(1)
	}
	return nil, ret.Error(1)
}

func NewMockProductRepository(t interface {
	mock.TestingT
	Cleanup(func())
}) *MockProductRepository {
	m := &MockProductRepository{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}
