package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/pphee/productapi/dto"
	mockrepo "github.com/pphee/productapi/mock/mockrepository"
	"github.com/pphee/productapi/model"
	"github.com/pphee/productapi/repository"
	"github.com/pphee/productapi/usecase"
)

func TestCreateProduct(t *testing.T) {
	desc := "nice"
	sale := 8.5

	tests := []struct {
		name      string
		req       *dto.CreateProductRequest
		setupMock func(*mockrepo.MockProductRepository)
		wantErr   bool
		check     func(*testing.T, *model.Product)
	}{
		{
			name: "success",
			req:  &dto.CreateProductRequest{Name: "Widget", Price: 10.0},
			setupMock: func(r *mockrepo.MockProductRepository) {
				r.On("Create", mock.Anything, mock.AnythingOfType("*model.Product")).Return(nil)
			},
			check: func(t *testing.T, p *model.Product) {
				assert.Equal(t, "Widget", p.Name)
				assert.Equal(t, 10.0, p.Price)
			},
		},
		{
			name: "success — optional fields mapped",
			req:  &dto.CreateProductRequest{Name: "X", Description: &desc, SalePrice: &sale, Price: 10.0},
			setupMock: func(r *mockrepo.MockProductRepository) {
				r.On("Create", mock.Anything, mock.MatchedBy(func(p *model.Product) bool {
					return p.Name == "X" && *p.Description == "nice" && *p.SalePrice == 8.5 && p.Price == 10.0
				})).Return(nil)
			},
			check: func(t *testing.T, p *model.Product) {
				assert.Equal(t, "X", p.Name)
			},
		},
		{
			name: "internal error — repo fails",
			req:  &dto.CreateProductRequest{Name: "X", Price: 1.0},
			setupMock: func(r *mockrepo.MockProductRepository) {
				r.On("Create", mock.Anything, mock.AnythingOfType("*model.Product")).Return(errors.New("db error"))
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mockrepo.NewMockProductRepository(t)
			tc.setupMock(repo)

			uc := usecase.NewProductUsecase(repo)
			p, err := uc.CreateProduct(context.Background(), tc.req)

			if tc.wantErr {
				assert.Error(t, err)
				assert.Nil(t, p)
				return
			}
			require.NoError(t, err)
			if tc.check != nil {
				tc.check(t, p)
			}
		})
	}
}

func TestUpdateProduct(t *testing.T) {
	tests := []struct {
		name      string
		id        uint
		updates   map[string]any
		setupMock func(*mockrepo.MockProductRepository)
		wantErr   bool
		wantErrIs error
	}{
		{
			name:    "success",
			id:      1,
			updates: map[string]any{"name": "New"},
			setupMock: func(r *mockrepo.MockProductRepository) {
				r.On("Update", mock.Anything, uint(1), map[string]any{"name": "New"}).Return(nil)
			},
		},
		{
			name:      "success — empty updates skips repo",
			id:        1,
			updates:   map[string]any{},
			setupMock: func(r *mockrepo.MockProductRepository) {},
		},
		{
			name:    "success — null field",
			id:      5,
			updates: map[string]any{"description": nil},
			setupMock: func(r *mockrepo.MockProductRepository) {
				r.On("Update", mock.Anything, uint(5), map[string]any{"description": nil}).Return(nil)
			},
		},
		{
			name:    "not found",
			id:      99,
			updates: map[string]any{"name": "X"},
			setupMock: func(r *mockrepo.MockProductRepository) {
				r.On("Update", mock.Anything, uint(99), mock.Anything).Return(repository.ErrNotFound)
			},
			wantErr:   true,
			wantErrIs: repository.ErrNotFound,
		},
		{
			name:    "internal error — repo fails",
			id:      1,
			updates: map[string]any{"name": "X"},
			setupMock: func(r *mockrepo.MockProductRepository) {
				r.On("Update", mock.Anything, uint(1), mock.Anything).Return(errors.New("db error"))
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mockrepo.NewMockProductRepository(t)
			tc.setupMock(repo)

			uc := usecase.NewProductUsecase(repo)
			err := uc.UpdateProduct(context.Background(), tc.id, tc.updates)

			if tc.wantErr {
				assert.Error(t, err)
				if tc.wantErrIs != nil {
					assert.ErrorIs(t, err, tc.wantErrIs)
				}
				return
			}
			assert.NoError(t, err)
		})
	}
}
