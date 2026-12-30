package store

import (
	"mime/multipart"
	"time"
)

type CreateProductRequestDto struct {
	ProductName        string               `form:"product_name" validate:"required,min=3,max=255"`
	ProductImage       multipart.FileHeader `form:"product_image" validate:"required"`
	ProductDescription string               `form:"product_description" validate:"required,min=10"`
	Quantity           int                  `form:"quantity" validate:"required"`
	Price              int64                `form:"price" validate:"required"`
}

type RegisterSaleRequestDto struct {
	Quantity   int   `json:"quantity"`
	TotalPrice int64 `json:"total_price"`
}

type UpdateProductRequestDto struct {
	ProductName        string               `form:"product_name"`
	ProductImage       multipart.FileHeader `form:"product_image"`
	ProductDescription string               `form:"product_description"`
	Quantity           int                  `form:"quantity"`
	Price              int64                `form:"price"`
}

type ProductResponseDto struct {
	Id                 int       `json:"id"`
	ProductName        string    `json:"product_name"`
	ProductImage       string    `json:"product_image"`
	ProductDescription string    `json:"product_description"`
	Quantity           int       `json:"quantity"`
	Price              int64     `json:"price"`
	AddedBy            int       `json:"added_by"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
