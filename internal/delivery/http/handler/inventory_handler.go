package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/delivery/http/response"
	"github.com/your-org/nexora/internal/usecase/inventory"
)

// InventoryHandler handles inventory management endpoints
type InventoryHandler struct {
	inventoryUseCase inventory.UseCase
}

// NewInventoryHandler creates a new InventoryHandler
func NewInventoryHandler(inventoryUseCase inventory.UseCase) *InventoryHandler {
	return &InventoryHandler{inventoryUseCase: inventoryUseCase}
}

func (h *InventoryHandler) List(c echo.Context) error {
	input := inventory.ListInventoryInput{
		OutletID:    getStringQueryParam(c, "outlet_id"),
		WarehouseID: getStringQueryParam(c, "warehouse_id"),
		ProductID:   getStringQueryParam(c, "product_id"),
		CategoryID:  getStringQueryParam(c, "category_id"),
		Search:      c.QueryParam("search"),
		LowStock:    c.QueryParam("low_stock") == "true",
		OutOfStock:  c.QueryParam("out_of_stock") == "true",
		Page:        getIntQueryParam(c, "page", 1),
		PerPage:     getIntQueryParam(c, "per_page", 20),
		SortBy:      c.QueryParam("sort_by"),
		SortOrder:   c.QueryParam("sort_order"),
	}

	inventories, total, err := h.inventoryUseCase.List(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.List(inventories, input.Page, input.PerPage, total, ""))
}

func (h *InventoryHandler) GetSummary(c echo.Context) error {
	outletID := getStringQueryParam(c, "outlet_id")
	if outletID == "" {
		outletID = getOutletID(c)
	}

	summary, err := h.inventoryUseCase.GetSummary(c.Request().Context(), outletID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(summary, ""))
}

func (h *InventoryHandler) GetLowStock(c echo.Context) error {
	outletID := getStringQueryParam(c, "outlet_id")
	if outletID == "" {
		outletID = getOutletID(c)
	}

	inventories, err := h.inventoryUseCase.GetLowStock(c.Request().Context(), outletID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(inventories, ""))
}

func (h *InventoryHandler) Adjust(c echo.Context) error {
	var input inventory.AdjustInventoryInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	if err := c.Validate(&input); err != nil {
		return err
	}
	input.UserID = getHandlerUserID(c)

	if err := h.inventoryUseCase.Adjust(c.Request().Context(), input); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Inventory adjusted successfully"))
}

func (h *InventoryHandler) Transfer(c echo.Context) error {
	var input inventory.TransferStockInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	if err := c.Validate(&input); err != nil {
		return err
	}
	input.UserID = getHandlerUserID(c)

	if err := h.inventoryUseCase.Transfer(c.Request().Context(), input); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Stock transferred successfully"))
}

func (h *InventoryHandler) StockCount(c echo.Context) error {
	var input inventory.StockCountInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	if err := c.Validate(&input); err != nil {
		return err
	}
	input.UserID = getHandlerUserID(c)

	if err := h.inventoryUseCase.StockCount(c.Request().Context(), input); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Stock count completed successfully"))
}

func (h *InventoryHandler) ListMovements(c echo.Context) error {
	input := inventory.ListMovementsInput{
		OutletID:      getStringQueryParam(c, "outlet_id"),
		WarehouseID:   getStringQueryParam(c, "warehouse_id"),
		ProductID:     getStringQueryParam(c, "product_id"),
		MovementType:  c.QueryParam("movement_type"),
		ReferenceType: c.QueryParam("reference_type"),
		Page:          getIntQueryParam(c, "page", 1),
		PerPage:       getIntQueryParam(c, "per_page", 20),
		SortBy:        c.QueryParam("sort_by"),
		SortOrder:     c.QueryParam("sort_order"),
	}

	movements, total, err := h.inventoryUseCase.ListMovements(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.List(movements, input.Page, input.PerPage, total, ""))
}

func (h *InventoryHandler) GetMovement(c echo.Context) error {
	id := c.Param("id")

	movement, err := h.inventoryUseCase.GetMovement(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(movement, ""))
}

// Helper functions

func getHandlerUserID(c echo.Context) string {
	if id, ok := c.Get("user_id").(string); ok {
		return id
	}
	return ""
}

func getOutletID(c echo.Context) string {
	if id, ok := c.Get("outlet_id").(string); ok {
		return id
	}
	return ""
}

func getIntQueryParam(c echo.Context, name string, defaultVal int) int {
	val, err := strconv.Atoi(c.QueryParam(name))
	if err != nil || val < 1 {
		return defaultVal
	}
	return val
}

func getStringQueryParam(c echo.Context, name string) string {
	return c.QueryParam(name)
}
