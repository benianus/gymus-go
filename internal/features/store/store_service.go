package store

import (
	"context"
	"math/big"
	"net/http"
	"time"

	"github.com/benianus/gymus-go/internal/config"
	"github.com/benianus/gymus-go/internal/database"
	"github.com/benianus/gymus-go/internal/helpers"
	"github.com/jackc/pgx/v5/pgtype"
)

type StoreService struct {
	cfg *config.ApiConfig
}

func NewStoreService(cfg *config.ApiConfig) *StoreService {
	return &StoreService{
		cfg: cfg,
	}
}

func (s *StoreService) GetAllProducts(
	ctx context.Context,
	limit, offset int,
) ([]database.GetAllProductsRow, error) {
	return s.cfg.Queries.GetAllProducts(ctx, database.GetAllProductsParams{
		AddedBy: int32(s.cfg.UserId),
		Limit:   int32(limit),
		Offset:  int32(offset),
	})
}

func (s *StoreService) GetProductById(
	ctx context.Context,
	productId int,
) (database.GetProductByIdRow, error) {
	return s.cfg.Queries.GetProductById(ctx, database.GetProductByIdParams{
		ID:     int32(productId),
		UserId: int32(s.cfg.UserId),
	})
}

func (s *StoreService) CreateProduct(r *http.Request, reqDto CreateProductRequestDto) error {
	ctx := r.Context()
	productImage, err := helpers.UploadFile(r, "product_image")
	if err != nil {
		return err
	}
	if err := s.cfg.Queries.CreateProduct(ctx, database.CreateProductParams{
		ProductName: reqDto.ProductName,
		Quantity:    int32(reqDto.Quantity),
		Price: pgtype.Numeric{
			Int:   big.NewInt(reqDto.Price),
			Valid: true,
		},
		AddedBy:            int32(s.cfg.UserId),
		ProductImage:       *productImage,
		ProductDescription: reqDto.ProductDescription,
		CreatedAt: pgtype.Timestamp{
			Time:  time.Now(),
			Valid: true,
		},
		UpdatedAt: pgtype.Timestamp{
			Time:  time.Now(),
			Valid: true,
		},
	}); err != nil {
		/*
		 * if product creation failed delete file from disk
		 */
		helpers.DeleteFile(productImage)
		return err
	}

	return nil
}

func (s *StoreService) CreateSale(
	ctx context.Context,
	reqDto RegisterSaleRequestDto,
	productId int,
) error {
	return s.cfg.Queries.CreateSale(ctx, database.CreateSaleParams{
		ProductID: int32(productId),
		Quantity:  int32(reqDto.Quantity),
		TotalPrice: pgtype.Numeric{
			Int:   big.NewInt(reqDto.TotalPrice),
			Valid: true,
		},
		MadeBy: int32(s.cfg.UserId),
		CreatedAt: pgtype.Timestamp{
			Time:  time.Now(),
			Valid: true,
		},
		UpdatedAt: pgtype.Timestamp{
			Time:  time.Now(),
			Valid: true,
		},
	})
}

func (s *StoreService) UpdateProduct(
	r *http.Request,
	reqDto UpdateProductRequestDto,
	productId int,
) error {
	/*
		 * get old product image before saving the new one in the database
			* in case the operation succeed, it will be deleted
	*/
	ctx := r.Context()
	oldProductImage, err := s.cfg.Queries.GetProductImage(
		ctx,
		database.GetProductImageParams{
			ID:      int32(productId),
			AddedBy: int32(s.cfg.UserId),
		},
	)
	if err != nil {
		return err
	}

	/*
		 * upload the new file to the disk then save metadata in the database
			* delete it from disk in case upate product failed
	*/
	newProductImage, err := helpers.UploadFile(r, "product_image")
	if err != nil {
		return err
	}
	if err := s.cfg.Queries.UpdateProduct(
		ctx,
		database.UpdateProductParams{
			ProductName:        reqDto.ProductName,
			ProductDescription: reqDto.ProductDescription,
			Quantity:           int32(reqDto.Quantity),
			Price: pgtype.Numeric{
				Int:   big.NewInt(reqDto.Price),
				Valid: true,
			},
			ProductImage: *newProductImage,
			ID:           int32(productId),
			AddedBy:      int32(s.cfg.UserId),
		},
	); err != nil {
		/*
		 * in case update product failed delete new product image from disk
		 */
		helpers.DeleteFile(newProductImage)
		return err
	}

	/*
	 * if succeed, delete the old product image
	 */
	helpers.DeleteFile(&oldProductImage)
	return nil
}

func (s *StoreService) DeleteProduct(ctx context.Context, productId int) error {
	oldProductImage, err := s.cfg.Queries.GetProductImage(ctx, database.GetProductImageParams{
		ID:      int32(productId),
		AddedBy: int32(s.cfg.UserId),
	})
	if err != nil {
		return err
	}

	if err := s.cfg.Queries.DeleteProduct(ctx, database.DeleteProductParams{
		ID:      int32(productId),
		AddedBy: int32(s.cfg.UserId),
	}); err != nil {
		return err
	}

	if err := helpers.DeleteFile(&oldProductImage); err != nil {
		return err
	}

	return nil
}
