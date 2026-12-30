package store

import (
	"github.com/benianus/gymus-go/internal/database"
)

type Product interface {
	database.GetAllProductsRow | database.GetProductByIdRow
}

func ToProductResponseDto(product database.GetAllProductsRow) ProductResponseDto {
	return ProductResponseDto{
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
}


