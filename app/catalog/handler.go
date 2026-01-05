package catalog

import (
	"encoding/json"
	"errors"
	"github.com/rs/zerolog/log"
	"net/http"
	"strconv"

	"github.com/mytheresa/go-hiring-challenge/internal/domain/product"
)

var ErrUnableToProcess = errors.New("unable to process request")

type Response struct {
	Total    int64     `json:"total"`
	Offset   int       `json:"offset"`
	Limit    int       `json:"limit"`
	Products []Product `json:"products"`
}

type Product struct {
	Code     string    `json:"code"`
	Price    float64   `json:"price"`
	Category string    `json:"category"`
	Variant  []Varient `json:"variant"`
}

type Varient struct {
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

type CatalogHandler struct {
	repo product.Repository
}

func NewCatalogHandler(r product.Repository) *CatalogHandler {
	return &CatalogHandler{
		repo: r,
	}
}

func (h *CatalogHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	offset, limit := parsePagination(r)

	var maxPrice *float64
	if p := r.URL.Query().Get("price_lt"); p != "" {
		if v, err := strconv.ParseFloat(p, 64); err == nil {
			maxPrice = &v
		}
	}

	res, total, err := h.repo.GetAllProducts(r.Context(), offset, limit, product.Filter{MaxPrice: maxPrice})
	if err != nil {
		log.Err(err).Msg("failed to get products")
		http.Error(w, ErrUnableToProcess.Error(), http.StatusBadRequest)
		return
	}

	// Map response
	products := make([]Product, len(res))
	for i, p := range res {
		prd := Product{
			Code:     p.Code(),
			Price:    p.Price(),
			Category: p.CategoryCode(),
		}

		for _, varient := range p.Variants() {
			vrnt := Varient{
				Name:  varient.Name,
				SKU:   varient.Sku,
				Price: varient.Price,
			}
			if vrnt.Price == 0 {
				vrnt.Price = p.Price()
			}
			prd.Variant = append(prd.Variant, vrnt)
		}

		products[i] = prd
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Total:    total,
		Offset:   offset,
		Limit:    limit,
		Products: products,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Err(err).Msg("failed to get products")
		http.Error(w, ErrUnableToProcess.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *CatalogHandler) HandleGetByCode(w http.ResponseWriter, r *http.Request) {
	offset, limit := parsePagination(r)

	code := r.PathValue("code")
	var maxPrice *float64
	if p := r.URL.Query().Get("price_lt"); p != "" {
		if v, err := strconv.ParseFloat(p, 64); err == nil {
			maxPrice = &v
		}
	}

	res, total, err := h.repo.GetProductsByCategory(r.Context(), code, offset, limit, product.Filter{MaxPrice: maxPrice})
	if err != nil {
		log.Err(err).Msg("failed to get products")
		http.Error(w, ErrUnableToProcess.Error(), http.StatusBadRequest)
		return
	}

	// Map response
	products := make([]Product, len(res))
	for i, p := range res {
		prd := Product{
			Code:     p.Code(),
			Price:    p.Price(),
			Category: p.CategoryCode(),
		}
		for _, varient := range p.Variants() {
			vrnt := Varient{
				Name:  varient.Name,
				SKU:   varient.Sku,
				Price: varient.Price,
			}
			if vrnt.Price == 0 {
				vrnt.Price = p.Price()
			}
			prd.Variant = append(prd.Variant, vrnt)
		}

		products[i] = prd
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Total:    total,
		Offset:   offset,
		Limit:    limit,
		Products: products,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Err(err).Msg("failed to get products")
		http.Error(w, ErrUnableToProcess.Error(), http.StatusInternalServerError)
		return
	}
}

func parsePagination(r *http.Request) (offset int, limit int) {
	q := r.URL.Query()

	offset = 0
	limit = 10

	if v := q.Get("offset"); v != "" {
		if o, err := strconv.Atoi(v); err == nil && o >= 0 {
			offset = o
		}
	}

	if v := q.Get("limit"); v != "" {
		if l, err := strconv.Atoi(v); err == nil {
			switch {
			case l < 1:
				limit = 1
			case l > 100:
				limit = 100
			default:
				limit = l
			}
		}
	}

	return
}
