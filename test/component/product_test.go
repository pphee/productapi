package component_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	testcontainers "github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/pphee/productapi/dto"
	"github.com/pphee/productapi/handler"
	"github.com/pphee/productapi/model"
	"github.com/pphee/productapi/repository"
	"github.com/pphee/productapi/usecase"
)

func TestMain(m *testing.M) {
	if runtime.GOOS == "windows" {
		if os.Getenv("DOCKER_HOST") == "" {
			os.Setenv("DOCKER_HOST", "npipe:////./pipe/docker_engine")
		}
		if os.Getenv("TESTCONTAINERS_RYUK_DISABLED") == "" {
			os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
		}
	}
	os.Exit(m.Run())
}

func setupServer(t *testing.T) (*httptest.Server, *gorm.DB) {
	t.Helper()
	ctx := context.Background()
	gin.SetMode(gin.TestMode)

	container, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() { _ = container.Terminate(ctx) })

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	db, err := gorm.Open(gormpostgres.Open(connStr), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.Product{}))

	repo := repository.NewProductRepository(db)
	uc := usecase.NewProductUsecase(repo)
	h := handler.NewProductHandler(uc)

	r := gin.New()
	r.POST("/product", h.CreateProduct)
	r.PATCH("/product/:id", h.UpdateProduct)

	return httptest.NewServer(r), db
}

func TestComponent_CreateProduct(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		check      func(*testing.T, *http.Response)
	}{
		{
			name:       "success",
			body:       `{"name":"Widget","price":99.9}`,
			wantStatus: http.StatusOK,
			check: func(t *testing.T, resp *http.Response) {
				var result dto.DataResponse
				require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
				assert.Equal(t, true, result.Successful)
				assert.Equal(t, "", result.ErrorCode)
				data, ok := result.Data.(map[string]any)
				assert.Equal(t, true, ok)
				data1, _ := data["data1"].(string)
				assert.NotEqual(t, "", data1)
				assert.Equal(t, "Widget", data["data2"])
			},
		},
		{
			name:       "invalid input — missing name",
			body:       `{"price":10}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ts, _ := setupServer(t)
			defer ts.Close()

			resp, err := http.Post(ts.URL+"/product", "application/json", strings.NewReader(tc.body))
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tc.wantStatus, resp.StatusCode)
			if tc.check != nil {
				tc.check(t, resp)
			}
		})
	}
}

func TestComponent_PatchProduct(t *testing.T) {
	tests := []struct {
		name       string
		seed       func(*testing.T, *gorm.DB) uint
		idOverride uint
		body       string
		wantStatus int
		checkDB    func(*testing.T, *gorm.DB, uint)
		checkResp  func(*testing.T, *http.Response)
	}{
		{
			name: "success — partial update preserves description",
			seed: func(t *testing.T, db *gorm.DB) uint {
				desc := "old desc"
				p := &model.Product{Name: "Original", Description: &desc, Price: 50.0}
				require.NoError(t, db.Create(p).Error)
				return p.ID
			},
			body:       `{"name":"Updated"}`,
			wantStatus: http.StatusOK,
			checkDB: func(t *testing.T, db *gorm.DB, id uint) {
				var p model.Product
				require.NoError(t, db.First(&p, id).Error)
				assert.Equal(t, "Updated", p.Name)
				assert.Equal(t, "old desc", *p.Description)
			},
		},
		{
			name: "success — null description",
			seed: func(t *testing.T, db *gorm.DB) uint {
				desc := "will be nulled"
				p := &model.Product{Name: "NullTest", Description: &desc, Price: 1.0}
				require.NoError(t, db.Create(p).Error)
				return p.ID
			},
			body:       `{"description":null}`,
			wantStatus: http.StatusOK,
			checkDB: func(t *testing.T, db *gorm.DB, id uint) {
				var p model.Product
				require.NoError(t, db.First(&p, id).Error)
				assert.Nil(t, p.Description)
			},
		},
		{
			name: "success — undefined description stays",
			seed: func(t *testing.T, db *gorm.DB) uint {
				desc := "stays"
				p := &model.Product{Name: "UndefinedTest", Description: &desc, Price: 1.0}
				require.NoError(t, db.Create(p).Error)
				return p.ID
			},
			body:       `{"name":"Changed"}`,
			wantStatus: http.StatusOK,
			checkDB: func(t *testing.T, db *gorm.DB, id uint) {
				var p model.Product
				require.NoError(t, db.First(&p, id).Error)
				assert.Equal(t, "Changed", p.Name)
				assert.Equal(t, "stays", *p.Description)
			},
		},
		{
			name: "success — null to null",
			seed: func(t *testing.T, db *gorm.DB) uint {
				p := &model.Product{Name: "NoDesc", Price: 1.0}
				require.NoError(t, db.Create(p).Error)
				return p.ID
			},
			body:       `{"description":null}`,
			wantStatus: http.StatusOK,
			checkResp: func(t *testing.T, resp *http.Response) {
				var result dto.Response
				require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
				assert.Equal(t, true, result.Successful)
			},
		},
		{
			name:       "not found",
			idOverride: 999999,
			body:       `{"name":"X"}`,
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ts, db := setupServer(t)
			defer ts.Close()

			id := tc.idOverride
			if tc.seed != nil {
				id = tc.seed(t, db)
			}

			req, _ := http.NewRequest(http.MethodPatch, ts.URL+fmt.Sprintf("/product/%d", id), strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := http.DefaultClient.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tc.wantStatus, resp.StatusCode)
			if tc.checkDB != nil {
				tc.checkDB(t, db, id)
			}
			if tc.checkResp != nil {
				tc.checkResp(t, resp)
			}
		})
	}
}
