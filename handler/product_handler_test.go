package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/pphee/productapi/dto"
	"github.com/pphee/productapi/handler"
	mockuc "github.com/pphee/productapi/mock/mockusecase"
	"github.com/pphee/productapi/model"
	"github.com/pphee/productapi/repository"
)

func newRouter(uc *mockuc.MockProductUsecase) *gin.Engine {
	gin.SetMode(gin.TestMode)
	h := handler.NewProductHandler(uc)
	r := gin.New()
	r.POST("/product", h.CreateProduct)
	r.PATCH("/product/:id", h.UpdateProduct)
	return r
}

func TestHandler_CreateProduct(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		setupMock  func(*mockuc.MockProductUsecase)
		wantStatus int
		check      func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "success",
			body: `{"name":"Gadget","price":99.0}`,
			setupMock: func(uc *mockuc.MockProductUsecase) {
				uc.On("CreateProduct", mock.Anything, mock.AnythingOfType("*dto.CreateProductRequest")).
					Return(&model.Product{ID: 7, Name: "Gadget", Price: 99.0}, nil)
			},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp dto.DataResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, true, resp.Successful)
				assert.Equal(t, "", resp.ErrorCode)
				data, ok := resp.Data.(map[string]any)
				assert.Equal(t, true, ok)
				assert.Equal(t, "7", data["data1"])
				assert.Equal(t, "Gadget", data["data2"])
				_, hasData := data["data"]
				assert.Equal(t, false, hasData)
			},
		},
		{
			name:       "invalid input — missing name",
			body:       `{"price":10.0}`,
			setupMock:  func(uc *mockuc.MockProductUsecase) {},
			wantStatus: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp dto.DataResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, false, resp.Successful)
				assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
				assert.Nil(t, resp.Data)
			},
		},
		{
			name:       "invalid input — missing price",
			body:       `{"name":"X"}`,
			setupMock:  func(uc *mockuc.MockProductUsecase) {},
			wantStatus: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp dto.DataResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, false, resp.Successful)
				assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
			},
		},
		{
			name: "internal error — usecase fails",
			body: `{"name":"X","price":5.0}`,
			setupMock: func(uc *mockuc.MockProductUsecase) {
				uc.On("CreateProduct", mock.Anything, mock.AnythingOfType("*dto.CreateProductRequest")).
					Return(nil, errors.New("db error"))
			},
			wantStatus: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp dto.DataResponse
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, false, resp.Successful)
				assert.Nil(t, resp.Data)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc := mockuc.NewMockProductUsecase(t)
			tc.setupMock(uc)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/product", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			newRouter(uc).ServeHTTP(w, req)

			assert.Equal(t, tc.wantStatus, w.Code)
			if tc.check != nil {
				tc.check(t, w)
			}
		})
	}
}

func TestHandler_UpdateProduct(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		setupMock  func(*mockuc.MockProductUsecase)
		wantStatus int
		check      func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "success",
			path: "/product/1",
			body: `{"name":"New"}`,
			setupMock: func(uc *mockuc.MockProductUsecase) {
				uc.On("UpdateProduct", mock.Anything, uint(1), mock.Anything).Return(nil)
			},
			wantStatus: http.StatusOK,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var raw map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &raw))
				assert.Equal(t, true, raw["successful"])
				assert.Equal(t, "", raw["error_code"])
				_, hasData := raw["data"]
				assert.Equal(t, false, hasData)
			},
		},
		{
			name:       "invalid input — non-numeric ID",
			path:       "/product/abc",
			body:       `{"name":"X"}`,
			setupMock:  func(uc *mockuc.MockProductUsecase) {},
			wantStatus: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp dto.Response
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, false, resp.Successful)
				assert.Equal(t, "INVALID_ID", resp.ErrorCode)
			},
		},
		{
			name:       "invalid input — malformed JSON body",
			path:       "/product/1",
			body:       `not json`,
			setupMock:  func(uc *mockuc.MockProductUsecase) {},
			wantStatus: http.StatusBadRequest,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp dto.Response
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, false, resp.Successful)
				assert.Equal(t, "INVALID_REQUEST", resp.ErrorCode)
			},
		},
		{
			name: "not found",
			path: "/product/99",
			body: `{"name":"X"}`,
			setupMock: func(uc *mockuc.MockProductUsecase) {
				uc.On("UpdateProduct", mock.Anything, uint(99), mock.Anything).Return(repository.ErrNotFound)
			},
			wantStatus: http.StatusNotFound,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp dto.Response
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, false, resp.Successful)
				assert.Equal(t, "NOT_FOUND", resp.ErrorCode)
			},
		},
		{
			name: "internal error — usecase fails",
			path: "/product/1",
			body: `{"name":"X"}`,
			setupMock: func(uc *mockuc.MockProductUsecase) {
				uc.On("UpdateProduct", mock.Anything, uint(1), mock.Anything).Return(errors.New("db error"))
			},
			wantStatus: http.StatusInternalServerError,
			check: func(t *testing.T, w *httptest.ResponseRecorder) {
				var resp dto.Response
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
				assert.Equal(t, false, resp.Successful)
				assert.Equal(t, "INTERNAL_ERROR", resp.ErrorCode)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			uc := mockuc.NewMockProductUsecase(t)
			tc.setupMock(uc)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPatch, tc.path, bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			newRouter(uc).ServeHTTP(w, req)

			assert.Equal(t, tc.wantStatus, w.Code)
			if tc.check != nil {
				tc.check(t, w)
			}
		})
	}
}
