package products

import (
	"log"
	"net/http"
	"strconv"

	"github.com/KimAdrian/ecom/internal/json"
	"github.com/go-chi/chi/v5"
)

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, products)

}

func (h *handler) FindProductByID(w http.ResponseWriter, r *http.Request)  {
	productIDStr := chi.URLParamFromCtx(r.Context(), "productID")

	//convert to int64
	productID, err := strconv.Atoi(productIDStr)
	if err != nil {
        http.Error(w, "Invalid product ID", http.StatusBadRequest)
        return
    }

	product, err := h.service.FindProductByID(r.Context(), int64(productID))
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.Write(w, http.StatusOK, product)
}
