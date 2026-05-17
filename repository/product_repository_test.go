package repository_test

import (
	"context"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	testcontainers "github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/pphee/productapi/model"
	"github.com/pphee/productapi/repository"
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

func setupDB(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()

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

	return db
}

func TestProductRepository_Create(t *testing.T) {
	tests := []struct {
		name    string
		product *model.Product
		wantErr bool
	}{
		{
			name:    "success",
			product: &model.Product{Name: "Widget", Price: 10.0},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := repository.NewProductRepository(setupDB(t))
			err := repo.Create(context.Background(), tc.product)
			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
			assert.NotEqual(t, uint(0), tc.product.ID)
		})
	}
}

func TestProductRepository_FindByID(t *testing.T) {
	tests := []struct {
		name      string
		seed      func(*testing.T, *gorm.DB) uint
		wantErr   bool
		wantErrIs error
		check     func(*testing.T, *model.Product)
	}{
		{
			name: "found",
			seed: func(t *testing.T, db *gorm.DB) uint {
				p := &model.Product{Name: "FindMe", Price: 5.0}
				require.NoError(t, db.Create(p).Error)
				return p.ID
			},
			check: func(t *testing.T, p *model.Product) {
				assert.Equal(t, "FindMe", p.Name)
			},
		},
		{
			name: "not found",
			seed: func(t *testing.T, db *gorm.DB) uint { return 999999 },
			wantErr:   true,
			wantErrIs: repository.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupDB(t)
			repo := repository.NewProductRepository(db)
			id := tc.seed(t, db)

			p, err := repo.FindByID(context.Background(), id)

			if tc.wantErr {
				assert.Error(t, err)
				assert.ErrorIs(t, err, tc.wantErrIs)
				assert.Nil(t, p)
				return
			}
			assert.NoError(t, err)
			if tc.check != nil {
				tc.check(t, p)
			}
		})
	}
}

func TestProductRepository_Update(t *testing.T) {
	tests := []struct {
		name      string
		seed      func(*testing.T, *gorm.DB) uint
		updates   map[string]any
		wantErr   bool
		wantErrIs error
		check     func(*testing.T, *gorm.DB, uint)
	}{
		{
			name: "success — partial update preserves other fields",
			seed: func(t *testing.T, db *gorm.DB) uint {
				desc := "original"
				p := &model.Product{Name: "Before", Description: &desc, Price: 1.0}
				require.NoError(t, db.Create(p).Error)
				return p.ID
			},
			updates: map[string]any{"name": "After"},
			check: func(t *testing.T, db *gorm.DB, id uint) {
				var p model.Product
				require.NoError(t, db.First(&p, id).Error)
				assert.Equal(t, "After", p.Name)
				assert.Equal(t, "original", *p.Description)
			},
		},
		{
			name: "success — null description",
			seed: func(t *testing.T, db *gorm.DB) uint {
				desc := "will be cleared"
				p := &model.Product{Name: "Nullable", Description: &desc, Price: 1.0}
				require.NoError(t, db.Create(p).Error)
				return p.ID
			},
			updates: map[string]any{"description": nil},
			check: func(t *testing.T, db *gorm.DB, id uint) {
				var p model.Product
				require.NoError(t, db.First(&p, id).Error)
				assert.Nil(t, p.Description)
			},
		},
		{
			name: "success — null to null no-op",
			seed: func(t *testing.T, db *gorm.DB) uint {
				p := &model.Product{Name: "NoDesc", Price: 1.0}
				require.NoError(t, db.Create(p).Error)
				return p.ID
			},
			updates: map[string]any{"description": nil},
			check: func(t *testing.T, db *gorm.DB, id uint) {
				var p model.Product
				require.NoError(t, db.First(&p, id).Error)
				assert.Nil(t, p.Description)
			},
		},
		{
			name:      "not found",
			seed:      func(t *testing.T, db *gorm.DB) uint { return 999999 },
			updates:   map[string]any{"name": "X"},
			wantErr:   true,
			wantErrIs: repository.ErrNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := setupDB(t)
			repo := repository.NewProductRepository(db)
			id := tc.seed(t, db)

			err := repo.Update(context.Background(), id, tc.updates)

			if tc.wantErr {
				assert.Error(t, err)
				assert.ErrorIs(t, err, tc.wantErrIs)
				return
			}
			assert.NoError(t, err)
			if tc.check != nil {
				tc.check(t, db, id)
			}
		})
	}
}
