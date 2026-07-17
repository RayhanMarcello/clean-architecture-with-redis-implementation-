package handler

import (
	"clean-architecture-cache-redis/internal/dto"
	"clean-architecture-cache-redis/internal/service"
	"clean-architecture-cache-redis/pkg"
	"errors"
	"net/http"
	"strconv"
)

type ProductHandler struct {
	service service.ProductServce
}

func NewHandlerProduct(service service.ProductServce) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateProductRequest
	// err := json.NewDecoder(r.Body).Decode(&req)
	err := pkg.BindJson(r, &req)
	if err != nil {
		pkg.JSON(w, 404, "invalid req!", nil)
		return
	}

	err = h.service.Create(r.Context(), req)
	if err != nil {
		pkg.JSON(w, 404, "cannot post product", nil)
		return
	}

	pkg.JSON(w, 200, "sucsess post product", nil)

}

func (h *ProductHandler) GetProductById(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	id, err := strconv.ParseUint(idString, 10, 64)
	if err != nil {
		pkg.JSON(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	product, err := h.service.FindByID(r.Context(), uint(id))
	if err != nil {
		pkg.JSON(w, http.StatusNotFound, err.Error(), nil)
		return
	}
	pkg.JSON(w, http.StatusAccepted, "sucsess", product)
}

func (h *ProductHandler) UpdateProductById(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	id64, err := strconv.ParseUint(idString, 10, 64)
	if err != nil {
		pkg.JSON(w, http.StatusBadRequest, "invalid id", nil)
		return
	}

	var prodReq dto.UpdateProductRequest
	// err = json.NewDecoder(r.Body).Decode(&prodReq)
	err = pkg.BindJson(r, &prodReq)
	if err != nil {
		pkg.JSON(w, http.StatusBadRequest, "invalid request", nil)
		return
	}
	err = h.service.Update(r.Context(), uint(id64), prodReq)
	if err != nil {
		if errors.Is(err, pkg.ErrProductNotFound) {
			pkg.JSON(w, http.StatusInternalServerError, err.Error(), nil)
			return
		}
	}
	pkg.JSON(w, 200, "updated sucsess", prodReq)

}
