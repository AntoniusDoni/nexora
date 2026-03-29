package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/delivery/http/request"
	"github.com/your-org/nexora/internal/delivery/http/response"
	"github.com/your-org/nexora/internal/usecase/product"
)

// ProductHandler handles product and category endpoints
type ProductHandler struct {
	productUseCase product.UseCase
}

// NewProductHandler creates a new ProductHandler
func NewProductHandler(productUseCase product.UseCase) *ProductHandler {
	return &ProductHandler{productUseCase: productUseCase}
}

// Categories

func (h *ProductHandler) ListCategories(c echo.Context) error {
	var req request.ListCategoriesRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := product.ListCategoryInput{
		Search:   req.Search,
		ParentID: req.ParentID,
		IsActive: req.IsActive,
		Page:     req.GetPage(),
		PerPage:  req.GetPerPage(),
	}

	categories, total, err := h.productUseCase.ListCategories(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.List(categories, input.Page, input.PerPage, total, ""))
}

func (h *ProductHandler) GetCategory(c echo.Context) error {
	id := c.Param("id")

	result, err := h.productUseCase.GetCategoryByID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, ""))
}

func (h *ProductHandler) CreateCategory(c echo.Context) error {
	var req request.CreateCategoryRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	input := product.CreateCategoryInput{
		ParentID:    req.ParentID,
		Name:        req.Name,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		SortOrder:   req.SortOrder,
	}

	result, err := h.productUseCase.CreateCategory(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, response.Created(result, "Category created successfully"))
}

func (h *ProductHandler) UpdateCategory(c echo.Context) error {
	id := c.Param("id")

	var req request.UpdateCategoryRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := product.UpdateCategoryInput{
		ParentID:    req.ParentID,
		Name:        req.Name,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		SortOrder:   req.SortOrder,
		IsActive:    req.IsActive,
	}

	result, err := h.productUseCase.UpdateCategory(c.Request().Context(), id, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, "Category updated successfully"))
}

func (h *ProductHandler) DeleteCategory(c echo.Context) error {
	id := c.Param("id")

	if err := h.productUseCase.DeleteCategory(c.Request().Context(), id); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Category deleted successfully"))
}

// Products

func (h *ProductHandler) List(c echo.Context) error {
	var req request.ListProductsRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := product.ListProductInput{
		Search:     req.Search,
		CategoryID: req.CategoryID,
		IsActive:   req.IsActive,
		MinPrice:   req.MinPrice,
		MaxPrice:   req.MaxPrice,
		Page:       req.GetPage(),
		PerPage:    req.GetPerPage(),
		SortBy:     req.SortBy,
		SortOrder:  req.GetSortOrder(),
	}

	products, total, err := h.productUseCase.List(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.List(products, input.Page, input.PerPage, total, ""))
}

func (h *ProductHandler) Get(c echo.Context) error {
	id := c.Param("id")

	result, err := h.productUseCase.GetByID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, ""))
}

func (h *ProductHandler) Create(c echo.Context) error {
	var req request.CreateProductRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	trackInventory := true
	if req.TrackInventory != nil {
		trackInventory = *req.TrackInventory
	}

	input := product.CreateProductInput{
		CategoryID:     req.CategoryID,
		SKU:            req.SKU,
		Barcode:        req.Barcode,
		Name:           req.Name,
		Description:    req.Description,
		BasePrice:      req.BasePrice,
		CostPrice:      req.CostPrice,
		Unit:           req.Unit,
		TrackInventory: trackInventory,
		Attributes:     req.Attributes,
	}

	result, err := h.productUseCase.Create(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, response.Created(result, "Product created successfully"))
}

func (h *ProductHandler) Update(c echo.Context) error {
	id := c.Param("id")

	var req request.UpdateProductRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := product.UpdateProductInput{
		CategoryID:     req.CategoryID,
		Name:           req.Name,
		Description:    req.Description,
		BasePrice:      req.BasePrice,
		CostPrice:      req.CostPrice,
		Unit:           req.Unit,
		TrackInventory: req.TrackInventory,
		IsActive:       req.IsActive,
		Attributes:     req.Attributes,
	}

	result, err := h.productUseCase.Update(c.Request().Context(), id, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, "Product updated successfully"))
}

func (h *ProductHandler) Delete(c echo.Context) error {
	id := c.Param("id")

	if err := h.productUseCase.Delete(c.Request().Context(), id); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Product deleted successfully"))
}

// Variants

func (h *ProductHandler) CreateVariant(c echo.Context) error {
	productID := c.Param("id")

	var req request.CreateProductVariantRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	input := product.CreateVariantInput{
		SKU:             req.SKU,
		VariantName:     req.VariantName,
		PriceAdjustment: req.PriceAdjustment,
		CostAdjustment:  req.CostAdjustment,
		Attributes:      req.Attributes,
	}

	result, err := h.productUseCase.CreateVariant(c.Request().Context(), productID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, response.Created(result, "Variant created successfully"))
}

func (h *ProductHandler) UpdateVariant(c echo.Context) error {
	productID := c.Param("id")

	variantID := c.Param("variantId")

	var req request.UpdateProductVariantRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := product.UpdateVariantInput{
		VariantName:     req.VariantName,
		PriceAdjustment: req.PriceAdjustment,
		CostAdjustment:  req.CostAdjustment,
		Attributes:      req.Attributes,
		IsActive:        req.IsActive,
	}

	result, err := h.productUseCase.UpdateVariant(c.Request().Context(), productID, variantID, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, "Variant updated successfully"))
}

func (h *ProductHandler) DeleteVariant(c echo.Context) error {
	productID := c.Param("id")

	variantID := c.Param("variantId")

	if err := h.productUseCase.DeleteVariant(c.Request().Context(), productID, variantID); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Variant deleted successfully"))
}
