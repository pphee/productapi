package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/pphee/productapi/dto"
	"github.com/pphee/productapi/repository"
	"github.com/pphee/productapi/usecase"
)

func postErr(c *gin.Context, status int, code string) {
	c.JSON(status, dto.DataResponse{Successful: false, ErrorCode: code, Data: nil})
}

type ProductHandler struct {
	uc usecase.ProductUsecase
}

func NewProductHandler(uc usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{uc: uc}
}

// CreateProduct godoc
// @Summary      Create a product
// @Description  Create a new product record
// @Tags         product
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateProductRequest  true  "Product payload"
// @Success      200      {object}  dto.CreateProductResponse
// @Failure      400      {object}  dto.DataResponse
// @Failure      500      {object}  dto.DataResponse
// @Router       /product [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		postErr(c, http.StatusBadRequest, "INVALID_REQUEST")
		return
	}

	product, err := h.uc.CreateProduct(c.Request.Context(), &req)
	if err != nil {
		postErr(c, http.StatusInternalServerError, "INTERNAL_ERROR")
		return
	}

	c.JSON(http.StatusOK, dto.DataResponse{
		Successful: true,
		ErrorCode:  "",
		Data: dto.CreateProductData{
			Data1: strconv.FormatUint(uint64(product.ID), 10),
			Data2: product.Name,
		},
	})
}

// UpdateProduct godoc
// @Summary      Update a product
// @Description  Partial update — only provided fields are written. Send null to clear a nullable field.
// @Tags         product
// @Accept       json
// @Produce      json
// @Param        id       path      int                       true  "Product ID"
// @Param        request  body      dto.UpdateProductRequest  true  "Fields to update"
// @Success      200      {object}  dto.Response
// @Failure      400      {object}  dto.Response
// @Failure      404      {object}  dto.Response
// @Failure      500      {object}  dto.Response
// @Router       /product/{id} [patch]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{Successful: false, ErrorCode: "INVALID_ID"})
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{Successful: false, ErrorCode: "INVALID_REQUEST"})
		return
	}

	parsed, err := dto.ParseUpdateBody(body)
	if err != nil {
		c.JSON(http.StatusBadRequest, dto.Response{Successful: false, ErrorCode: "INVALID_REQUEST"})
		return
	}

	if err := h.uc.UpdateProduct(c.Request.Context(), uint(id), parsed.Updates); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, dto.Response{Successful: false, ErrorCode: "NOT_FOUND"})
			return
		}
		c.JSON(http.StatusInternalServerError, dto.Response{Successful: false, ErrorCode: "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, dto.Response{Successful: true, ErrorCode: ""})
}
