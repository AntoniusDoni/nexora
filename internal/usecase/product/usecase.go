package product

import (
	"context"
	"strings"

	"github.com/your-org/nexora/internal/domain/entity"
	"github.com/your-org/nexora/internal/domain/repository"
	"github.com/your-org/nexora/internal/infrastructure/database"
	"github.com/your-org/nexora/internal/pkg/errs"
)

type UseCase interface {
	CreateCategory(ctx context.Context, input CreateCategoryInput) (*entity.Category, error)
	GetCategoryByID(ctx context.Context, id string) (*entity.Category, error)
	ListCategories(ctx context.Context, filter ListCategoryInput) ([]entity.Category, int64, error)
	UpdateCategory(ctx context.Context, id string, input UpdateCategoryInput) (*entity.Category, error)
	DeleteCategory(ctx context.Context, id string) error

	Create(ctx context.Context, input CreateProductInput) (*entity.Product, error)
	GetByID(ctx context.Context, id string) (*entity.Product, error)
	List(ctx context.Context, filter ListProductInput) ([]entity.Product, int64, error)
	Update(ctx context.Context, id string, input UpdateProductInput) (*entity.Product, error)
	Delete(ctx context.Context, id string) error

	CreateVariant(ctx context.Context, productID string, input CreateVariantInput) (*entity.ProductVariant, error)
	UpdateVariant(ctx context.Context, productID, variantID string, input UpdateVariantInput) (*entity.ProductVariant, error)
	DeleteVariant(ctx context.Context, productID, variantID string) error
}

type useCase struct {
	productRepo  repository.ProductRepository
	categoryRepo repository.CategoryRepository
	txMgr        *database.TransactionManager
}

func NewUseCase(
	productRepo repository.ProductRepository,
	categoryRepo repository.CategoryRepository,
	txMgr *database.TransactionManager,
) UseCase {
	return &useCase{productRepo: productRepo, categoryRepo: categoryRepo, txMgr: txMgr}
}

func (u *useCase) CreateCategory(ctx context.Context, input CreateCategoryInput) (*entity.Category, error) {
	category := &entity.Category{
		ParentID:    input.ParentID,
		Name:        input.Name,
		Slug:        generateSlug(input.Name),
		Description: input.Description,
		ImageURL:    input.ImageURL,
		SortOrder:   input.SortOrder,
		IsActive:    true,
	}

	if err := u.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

func (u *useCase) GetCategoryByID(ctx context.Context, id string) (*entity.Category, error) {
	category, err := u.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Category")
	}
	return category, nil
}

func (u *useCase) ListCategories(ctx context.Context, filter ListCategoryInput) ([]entity.Category, int64, error) {
	repoFilter := repository.CategoryFilter{
		Search:   filter.Search,
		ParentID: filter.ParentID,
		IsActive: filter.IsActive,
		Limit:    filter.PerPage,
		Offset:   (filter.Page - 1) * filter.PerPage,
	}
	return u.categoryRepo.List(ctx, repoFilter)
}

func (u *useCase) UpdateCategory(ctx context.Context, id string, input UpdateCategoryInput) (*entity.Category, error) {
	category, err := u.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Category")
	}

	if input.Name != "" {
		category.Name = input.Name
		category.Slug = generateSlug(input.Name)
	}
	if input.Description != "" {
		category.Description = input.Description
	}
	if input.ImageURL != "" {
		category.ImageURL = input.ImageURL
	}
	if input.SortOrder != nil {
		category.SortOrder = *input.SortOrder
	}
	if input.IsActive != nil {
		category.IsActive = *input.IsActive
	}

	if err := u.categoryRepo.Update(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

func (u *useCase) DeleteCategory(ctx context.Context, id string) error {
	_, err := u.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Category")
	}
	return u.categoryRepo.Delete(ctx, id)
}

func (u *useCase) Create(ctx context.Context, input CreateProductInput) (*entity.Product, error) {
	exists, err := u.productRepo.ExistsBySKU(ctx, input.SKU)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errs.NewConflictError("SKU already exists")
	}

	product := &entity.Product{
		CategoryID:     input.CategoryID,
		SKU:            input.SKU,
		Barcode:        input.Barcode,
		Name:           input.Name,
		Description:    input.Description,
		BasePrice:      input.BasePrice,
		CostPrice:      input.CostPrice,
		Unit:           input.Unit,
		TrackInventory: input.TrackInventory,
		IsActive:       true,
		Attributes:     input.Attributes,
	}

	if err := u.productRepo.Create(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (u *useCase) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	product, err := u.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Product")
	}
	return product, nil
}

func (u *useCase) List(ctx context.Context, filter ListProductInput) ([]entity.Product, int64, error) {
	repoFilter := repository.ProductFilter{
		Search:     filter.Search,
		CategoryID: filter.CategoryID,
		IsActive:   filter.IsActive,
		MinPrice:   filter.MinPrice,
		MaxPrice:   filter.MaxPrice,
		Limit:      filter.PerPage,
		Offset:     (filter.Page - 1) * filter.PerPage,
		SortBy:     filter.SortBy,
		SortDir:    filter.SortOrder,
	}
	return u.productRepo.List(ctx, repoFilter)
}

func (u *useCase) Update(ctx context.Context, id string, input UpdateProductInput) (*entity.Product, error) {
	product, err := u.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Product")
	}

	if input.Name != "" {
		product.Name = input.Name
	}
	if input.Description != "" {
		product.Description = input.Description
	}
	if input.BasePrice != nil {
		product.BasePrice = *input.BasePrice
	}
	if input.CostPrice != nil {
		product.CostPrice = *input.CostPrice
	}
	if input.Unit != "" {
		product.Unit = input.Unit
	}
	if input.TrackInventory != nil {
		product.TrackInventory = *input.TrackInventory
	}
	if input.IsActive != nil {
		product.IsActive = *input.IsActive
	}
	if input.Attributes != nil {
		product.Attributes = input.Attributes
	}

	if err := u.productRepo.Update(ctx, product); err != nil {
		return nil, err
	}
	return product, nil
}

func (u *useCase) Delete(ctx context.Context, id string) error {
	_, err := u.productRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Product")
	}
	return u.productRepo.Delete(ctx, id)
}

func (u *useCase) CreateVariant(ctx context.Context, productID string, input CreateVariantInput) (*entity.ProductVariant, error) {
	_, err := u.productRepo.GetByID(ctx, productID)
	if err != nil {
		return nil, errs.NewNotFoundError("Product")
	}

	variant := &entity.ProductVariant{
		ProductID:       productID,
		SKU:             input.SKU,
		VariantName:     input.VariantName,
		PriceAdjustment: input.PriceAdjustment,
		CostAdjustment:  input.CostAdjustment,
		Attributes:      input.Attributes,
		IsActive:        true,
	}

	if err := u.productRepo.CreateVariant(ctx, variant); err != nil {
		return nil, err
	}
	return variant, nil
}

func (u *useCase) UpdateVariant(ctx context.Context, productID, variantID string, input UpdateVariantInput) (*entity.ProductVariant, error) {
	variant, err := u.productRepo.GetVariantByID(ctx, variantID)
	if err != nil {
		return nil, errs.NewNotFoundError("Variant")
	}

	if variant.ProductID != productID {
		return nil, errs.NewNotFoundError("Variant")
	}

	if input.VariantName != "" {
		variant.VariantName = input.VariantName
	}
	if input.PriceAdjustment != nil {
		variant.PriceAdjustment = *input.PriceAdjustment
	}
	if input.CostAdjustment != nil {
		variant.CostAdjustment = *input.CostAdjustment
	}
	if input.IsActive != nil {
		variant.IsActive = *input.IsActive
	}

	if err := u.productRepo.UpdateVariant(ctx, variant); err != nil {
		return nil, err
	}
	return variant, nil
}

func (u *useCase) DeleteVariant(ctx context.Context, productID, variantID string) error {
	variant, err := u.productRepo.GetVariantByID(ctx, variantID)
	if err != nil {
		return errs.NewNotFoundError("Variant")
	}

	if variant.ProductID != productID {
		return errs.NewNotFoundError("Variant")
	}
	return u.productRepo.DeleteVariant(ctx, variantID)
}

func generateSlug(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, " ", "-"))
}
