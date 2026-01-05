package categories

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/mytheresa/go-hiring-challenge/internal/domain/category"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeCategoryRepo struct {
	getAllFn    func(ctx context.Context) ([]*category.Category, error)
	getByCodeFn func(ctx context.Context, code string) (*category.Category, error)
	createFn    func(ctx context.Context, c category.Category) (*category.Category, error)
}

func (f *fakeCategoryRepo) GetAll(ctx context.Context) ([]*category.Category, error) {
	return f.getAllFn(ctx)
}

func (f *fakeCategoryRepo) GetByCode(ctx context.Context, code string) (*category.Category, error) {
	return f.getByCodeFn(ctx, code)
}

func (f *fakeCategoryRepo) Create(ctx context.Context, c category.Category) (*category.Category, error) {
	return f.createFn(ctx, c)
}

func TestCategoryHandler_HandleGet_Success(t *testing.T) {
	// Arrange
	repo := &fakeCategoryRepo{
		getAllFn: func(ctx context.Context) ([]*category.Category, error) {
			c1, _ := category.New("Clothing", "clothing")
			c2, _ := category.New("Shoes", "shoes")
			return []*category.Category{&c1, &c2}, nil
		},
	}

	handler := NewCategoryHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	rec := httptest.NewRecorder()

	// Act
	handler.HandleGet(rec, req)

	// Assert
	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.StatusCode)
	}

	var body struct {
		Categories []Category `json:"categories"`
	}

	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(body.Categories) != 2 {
		t.Fatalf("expected 2 categories, got %d", len(body.Categories))
	}

	if body.Categories[0].Code != "clothing" {
		t.Errorf("unexpected category code")
	}
}

func TestCategoryHandler_HandleGet_Error(t *testing.T) {
	repo := &fakeCategoryRepo{
		getAllFn: func(ctx context.Context) ([]*category.Category, error) {
			return nil, errors.New("db error")
		},
	}

	handler := NewCategoryHandler(repo)

	req := httptest.NewRequest(http.MethodGet, "/categories", nil)
	rec := httptest.NewRecorder()

	handler.HandleGet(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestCategoryHandler_HandleCreate_Success(t *testing.T) {
	repo := &fakeCategoryRepo{
		getByCodeFn: func(ctx context.Context, code string) (*category.Category, error) {
			return nil, nil // does not exist
		},
		createFn: func(ctx context.Context, c category.Category) (*category.Category, error) {
			return &c, nil
		},
	}

	handler := NewCategoryHandler(repo)

	body := `{"code":"accessories","name":"Accessories"}`
	req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}

	var resp Response
	if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}

	if resp.Categories.Code != "accessories" {
		t.Errorf("unexpected category code")
	}
}

func TestCategoryHandler_HandleCreate_DuplicateCode(t *testing.T) {
	existing, _ := category.New("Clothing", "clothing")

	repo := &fakeCategoryRepo{
		getByCodeFn: func(ctx context.Context, code string) (*category.Category, error) {
			return &existing, nil
		},
	}

	handler := NewCategoryHandler(repo)

	body := `{"code":"clothing","name":"Clothing"}`
	req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader(body))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestCategoryHandler_HandleCreate_InvalidJSON(t *testing.T) {
	repo := &fakeCategoryRepo{}
	handler := NewCategoryHandler(repo)

	req := httptest.NewRequest(http.MethodPost, "/categories", strings.NewReader("{invalid"))
	rec := httptest.NewRecorder()

	handler.HandleCreate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}
