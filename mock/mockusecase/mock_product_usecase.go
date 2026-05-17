package mockusecase

import (
	"context"

	mock "github.com/stretchr/testify/mock"

	dto "github.com/pphee/productapi/dto"
	model "github.com/pphee/productapi/model"
)

type MockProductUsecase struct {
	mock.Mock
}

func (_m *MockProductUsecase) CreateProduct(ctx context.Context, req *dto.CreateProductRequest) (*model.Product, error) {
	ret := _m.Called(ctx, req)
	if p, ok := ret.Get(0).(*model.Product); ok {
		return p, ret.Error(1)
	}
	return nil, ret.Error(1)
}

func (_m *MockProductUsecase) UpdateProduct(ctx context.Context, id uint, updates map[string]any) error {
	ret := _m.Called(ctx, id, updates)
	return ret.Error(0)
}

func NewMockProductUsecase(t interface {
	mock.TestingT
	Cleanup(func())
}) *MockProductUsecase {
	m := &MockProductUsecase{}
	m.Mock.Test(t)
	t.Cleanup(func() { m.AssertExpectations(t) })
	return m
}
