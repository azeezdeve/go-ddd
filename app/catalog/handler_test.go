package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/product"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockProductRepo struct {
	getAllFn        func(ctx context.Context, offset, limit int, filter product.Filter) ([]product.Product, int64, error)
	getByCategoryFn func(ctx context.Context, code string, offset, limit int, filter product.Filter) ([]product.Product, int64, error)
}

func (m *mockProductRepo) GetAllProducts(ctx context.Context, offset, limit int, filter product.Filter) ([]product.Product, int64, error) {
	return m.getAllFn(ctx, offset, limit, filter)
}

func (m *mockProductRepo) GetProductsByCategory(ctx context.Context, code string, offset, limit int, filter product.Filter) ([]product.Product, int64, error) {
	return m.getByCategoryFn(ctx, code, offset, limit, filter)
}

func TestCatalogHandler_HandleGet(t *testing.T) {
	repo := &mockProductRepo{
		getAllFn: func(ctx context.Context, offset, limit int, filter product.Filter) ([]product.Product, int64, error) {
			return []product.Product{
				product.NewProduct(0, "PROD001", "clothing", "clothing", 10.0),
				product.NewProduct(1, "PROD001", "shoes", "shoes", 20.0),
			}, 2, nil
		},
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/catalog", nil)
	rr := httptest.NewRecorder()

	handler.HandleGet(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp Response
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Products) != 2 {
		t.Fatalf("expected 2 products, got %d", len(resp.Products))
	}

	if resp.Products[0].Code != "PROD001" {
		t.Errorf("unexpected product code: %s", resp.Products[0].Code)
	}
}

func TestCatalogHandler_HandleGetByCode(t *testing.T) {
	repo := &mockProductRepo{
		getByCategoryFn: func(ctx context.Context, code string, offset, limit int, filter product.Filter) ([]product.Product, int64, error) {
			if code != "clothing" {
				return nil, 0, errors.New("invalid category")
			}
			prd := product.NewProduct(0, "PROD001", "clothing", "clothing", 10.0)
			prd.AddVarient(0, prd.ID(), "Small", "SKU1", 0)
			prd.AddVarient(0, prd.ID(), "Large", "SKU2", 12)
			return []product.Product{
				prd,
			}, 1, nil
		},
	}

	handler := NewCatalogHandler(repo)

	req := httptest.NewRequest(
		http.MethodGet,
		"/catalog?code=clothing",
		nil,
	)
	rr := httptest.NewRecorder()

	handler.HandleGetByCode(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var resp Response
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(resp.Products))
	}

	p := resp.Products[0]

	if len(p.Variant) != 2 {
		t.Fatalf("expected 2 variants, got %d", len(p.Variant))
	}

	if p.Variant[0].Price != 10.0 {
		t.Errorf("expected variant price to default to product price")
	}
}
