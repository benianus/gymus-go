package store

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/benianus/gymus-go/internal/dtos"
	"github.com/benianus/gymus-go/internal/helpers"
	"github.com/go-playground/validator/v10"
)

type StoreHandler struct {
	service  *StoreService
	validate *validator.Validate
}

func NewStoreHandler(s *StoreService, v *validator.Validate) *StoreHandler {
	return &StoreHandler{
		service:  s,
		validate: v,
	}
}

func (h *StoreHandler) GetAllProducts(w http.ResponseWriter, r *http.Request) {
	/*
	 * parse request
	 */
	page, limit, offset, err := helpers.PageRequest(r.URL.Query())
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	/*
	 * call sevrvice layer
	 */
	products, err := h.service.GetAllProducts(r.Context(), limit, offset)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusInternalServerError,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	/*
	 * map to response dto
	 */
	var productsDto []ProductResponseDto
	for _, product := range products {
		productsDto = append(productsDto, ToProductResponseDto(product))
	}

	/*
	 * map to paged response
	 */
	totalItems := helpers.GetTotalItems(products)
	pagedResponse := helpers.ToPagedResponse(productsDto, totalItems, page, limit)

	slog.Info("get all products request succeeed!")
	helpers.ResponseWithJson(w, http.StatusOK, pagedResponse)
}

func (h *StoreHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	// parse request
	productId, err := strconv.Atoi(r.PathValue("productId"))
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadGateway,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// call service layer
	product, err := h.service.GetProductById(r.Context(), productId)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadGateway,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// map to response dto
	productDto := ProductResponseDto{
		Id:                 int(product.ID),
		ProductName:        product.ProductName,
		ProductImage:       product.ProductImage,
		ProductDescription: product.ProductDescription,
		Quantity:           int(product.Quantity),
		Price:              product.Price.Int.Int64(),
		AddedBy:            int(product.AddedBy),
		CreatedAt:          product.CreatedAt.Time,
		UpdatedAt:          product.UpdatedAt.Time,
	}

	slog.Info("get product by id request succeed!", "user id", h.service.cfg.UserId)
	helpers.ResponseWithJson(w, http.StatusOK, productDto)
}

func (h *StoreHandler) CreateNewProduct(w http.ResponseWriter, r *http.Request) {
	files, values, err := helpers.ParseMultiPartFormRequest(w, r)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// validate request
	quantity, err := strconv.Atoi(values["quantity"][0])
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	price, err := strconv.ParseInt(values["price"][0], 0, 64)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}
	reqDto := CreateProductRequestDto{
		ProductName:        values["product_name"][0],
		ProductImage:       *files["product_image"][0],
		ProductDescription: values["product_description"][0],
		Quantity:           quantity,
		Price:              price,
	}

	if err := h.validate.Struct(reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// call service layer
	if err := h.service.CreateProduct(r, reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusInternalServerError,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// return response
	slog.Info("create product request succeed!", "user id", h.service.cfg.UserId)
	helpers.ResponseWithJson(w, http.StatusCreated, "product created successfully!")
}

func (h *StoreHandler) CreateNewSale(w http.ResponseWriter, r *http.Request) {
	// parse the request
	var reqDto RegisterSaleRequestDto
	if err := json.UnmarshalRead(r.Body, &reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	productId, err := strconv.Atoi(r.PathValue("productId"))
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// validate the request
	if err := h.validate.Struct(reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// call service layer
	if err := h.service.CreateSale(r.Context(), reqDto, productId); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusInternalServerError, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// return response
	slog.Info("sale registration request succeed!", "user id", h.service.cfg.UserId)
	helpers.ResponseWithJson(w, http.StatusOK, "sale created successfully!")
}

func (h *StoreHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	// parse multipart form data request
	files, values, err := helpers.ParseMultiPartFormRequest(w, r)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	productId, err := strconv.Atoi(r.PathValue("productId"))
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// validate request
	quantity, err := strconv.Atoi(values["quantity"][0])
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	price, err := strconv.ParseInt(values["price"][0], 0, 64)
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}
	reqDto := UpdateProductRequestDto{
		ProductName:        values["product_name"][0],
		ProductImage:       *files["product_image"][0],
		ProductDescription: values["product_description"][0],
		Quantity:           quantity,
		Price:              price,
	}

	if err := h.validate.Struct(reqDto); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusBadRequest,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// call service layer
	if err := h.service.UpdateProduct(r, reqDto, productId); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(
			w,
			http.StatusInternalServerError,
			dtos.ErrorResponseDto[string]{
				Message: err.Error(),
			},
		)
		return
	}

	// retrun response
	slog.Info("update product request succeed!", "user id", h.service.cfg.UserId)
	helpers.ResponseWithJson(w, http.StatusOK, "update product succeed!")
}

func (h *StoreHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	// parse request
	productId, err := strconv.Atoi(r.PathValue("productId"))
	if err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// cal service layer
	if err := h.service.DeleteProduct(r.Context(), productId); err != nil {
		slog.Error(err.Error())
		helpers.ResponseWithError(w, http.StatusBadRequest, dtos.ErrorResponseDto[string]{
			Message: err.Error(),
		})
		return
	}

	// return response
	slog.Info("delete product request succeed!", "user id", h.service.cfg.UserId)
	helpers.ResponseWithJson(w, http.StatusOK, "product deleted successfully")
}
