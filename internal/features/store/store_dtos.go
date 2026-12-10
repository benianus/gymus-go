package store

import (
	"mime/multipart"
	"time"
)

type CreateProductRequestDto struct {
	ProductName        string         `json:"product_name"`
	ProductImage       multipart.File `json:"product_image"`
	ProductDescription string         `json:"product_description"`
	Quantity           int            `json:"quantity"`
	Price              int64          `json:"price"`
}

type RegisterSaleRequestDto struct {
	Quantity   int   `json:"quantity"`
	TotalPrice int64 `json:"total_price"`
}

type UpdateProductRequestDto struct {
	ProductName        string         `json:"product_name"`
	ProductImage       multipart.File `json:"product_image"`
	ProductDescription string         `json:"product_description"`
	Quantity           int            `json:"quantity"`
	Price              int64          `json:"price"`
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
