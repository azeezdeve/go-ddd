package categories

import (
	"encoding/json"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	"net/http"

	"github.com/mytheresa/go-hiring-challenge/internal/domain/category"
)

var ErrUnableToProcess = errors.New("unable to process request")

type Category struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type Response struct {
	Categories Category `json:"categories"`
}

type CategoryHandler struct {
	repo category.Repository
}

func NewCategoryHandler(r category.Repository) *CategoryHandler {
	return &CategoryHandler{
		repo: r,
	}
}

func (h *CategoryHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	res, err := h.repo.GetAll(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Map response
	cat := make([]Category, len(res))
	for i, p := range res {
		cat[i] = Category{
			Code: p.Code(),
			Name: p.Name(),
		}
	}

	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := struct {
		Categories []Category `json:"categories"`
	}{Categories: cat}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func (h *CategoryHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Err(err).Msg("unable to decode request")
		http.Error(w, errorResponse(ErrUnableToProcess.Error()), http.StatusBadRequest)
		return
	}

	existing, err := h.repo.GetByCode(r.Context(), req.Code)
	if err != nil {
		log.Err(err).Msg("unable to create category")
		http.Error(w, errorResponse(ErrUnableToProcess.Error()), http.StatusBadRequest)
		return
	}

	if existing != nil {
		http.Error(w, errorResponse("category with this code already exists"), http.StatusBadRequest)
		return
	}

	c, err := category.New(req.Name, req.Code)
	if err != nil {
		log.Err(err).Msg("unable to create category")
		http.Error(w, errorResponse(ErrUnableToProcess.Error()), http.StatusBadRequest)
		return
	}

	res, err := h.repo.Create(r.Context(), c)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// Return the products as a JSON response
	w.Header().Set("Content-Type", "application/json")

	response := Response{
		Categories: Category{Code: res.Code(), Name: res.Name()},
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Err(err).Msg("unable to write response")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
}

func errorResponse(err string) string {
	res := map[string]string{
		"error": err,
	}

	response, _ := json.Marshal(res)
	return string(response)
}
