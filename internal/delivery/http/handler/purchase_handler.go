package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/delivery/http/response"
	"github.com/your-org/nexora/internal/usecase/purchase"
)

// PurchaseHandler handles purchase related endpoints (PR, PO, GR, Suppliers)
type PurchaseHandler struct {
	purchaseUseCase purchase.UseCase
}

// NewPurchaseHandler creates a new PurchaseHandler
func NewPurchaseHandler(purchaseUseCase purchase.UseCase) *PurchaseHandler {
	return &PurchaseHandler{purchaseUseCase: purchaseUseCase}
}

// Suppliers

func (h *PurchaseHandler) ListSuppliers(c echo.Context) error {
	input := purchase.ListSupplierInput{
		Search:    c.QueryParam("search"),
		Page:      getIntParam(c, "page", 1),
		PerPage:   getIntParam(c, "per_page", 20),
		SortBy:    c.QueryParam("sort_by"),
		SortOrder: c.QueryParam("sort_order"),
	}

	suppliers, total, err := h.purchaseUseCase.ListSuppliers(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.List(suppliers, input.Page, input.PerPage, total, ""))
}

func (h *PurchaseHandler) GetSupplier(c echo.Context) error {
	id := c.Param("id")
	result, err := h.purchaseUseCase.GetSupplierByID(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(result, ""))
}

func (h *PurchaseHandler) CreateSupplier(c echo.Context) error {
	var input purchase.CreateSupplierInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	result, err := h.purchaseUseCase.CreateSupplier(c.Request().Context(), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, response.Created(result, "Supplier created"))
}

func (h *PurchaseHandler) UpdateSupplier(c echo.Context) error {
	id := c.Param("id")
	var input purchase.UpdateSupplierInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	result, err := h.purchaseUseCase.UpdateSupplier(c.Request().Context(), id, input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(result, "Supplier updated"))
}

func (h *PurchaseHandler) DeleteSupplier(c echo.Context) error {
	id := c.Param("id")
	if err := h.purchaseUseCase.DeleteSupplier(c.Request().Context(), id); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(nil, "Supplier deleted"))
}

// Purchase Requests

func (h *PurchaseHandler) ListPurchaseRequests(c echo.Context) error {
	input := purchase.ListPRInput{
		OutletID: c.QueryParam("outlet_id"),
		Status:   c.QueryParam("status"),
		Priority: c.QueryParam("priority"),
		Search:   c.QueryParam("search"),
		Page:     getIntParam(c, "page", 1),
		PerPage:  getIntParam(c, "per_page", 20),
	}

	prs, total, err := h.purchaseUseCase.ListPurchaseRequests(c.Request().Context(), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.List(prs, input.Page, input.PerPage, total, ""))
}

func (h *PurchaseHandler) GetPurchaseRequest(c echo.Context) error {
	id := c.Param("id")
	result, err := h.purchaseUseCase.GetPurchaseRequestByID(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(result, ""))
}

func (h *PurchaseHandler) CreatePurchaseRequest(c echo.Context) error {
	var input purchase.CreatePRInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	input.RequestedBy = getUserID(c)
	result, err := h.purchaseUseCase.CreatePurchaseRequest(c.Request().Context(), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, response.Created(result, "Purchase request created"))
}

func (h *PurchaseHandler) UpdatePurchaseRequest(c echo.Context) error {
	id := c.Param("id")
	var input purchase.UpdatePRInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	result, err := h.purchaseUseCase.UpdatePurchaseRequest(c.Request().Context(), id, input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(result, "Purchase request updated"))
}

func (h *PurchaseHandler) SubmitPurchaseRequest(c echo.Context) error {
	id := c.Param("id")
	if err := h.purchaseUseCase.SubmitPurchaseRequest(c.Request().Context(), id); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(nil, "Purchase request submitted"))
}

func (h *PurchaseHandler) ApprovePurchaseRequest(c echo.Context) error {
	id := c.Param("id")
	approverID := getUserID(c)
	if err := h.purchaseUseCase.ApprovePurchaseRequest(c.Request().Context(), id, approverID); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(nil, "Purchase request approved"))
}

func (h *PurchaseHandler) RejectPurchaseRequest(c echo.Context) error {
	id := c.Param("id")
	rejecterID := getUserID(c)
	var body struct {
		Reason string `json:"reason"`
	}
	if err := c.Bind(&body); err != nil {
		return err
	}
	if err := h.purchaseUseCase.RejectPurchaseRequest(c.Request().Context(), id, rejecterID, body.Reason); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(nil, "Purchase request rejected"))
}

func (h *PurchaseHandler) ConvertPRtoPO(c echo.Context) error {
	id := c.Param("id")
	var input purchase.ConvertPRtoPOInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	input.CreatedBy = getUserID(c)
	result, err := h.purchaseUseCase.ConvertPRtoPO(c.Request().Context(), id, input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, response.Created(result, "Purchase order created from PR"))
}

// Purchase Orders

func (h *PurchaseHandler) ListPurchaseOrders(c echo.Context) error {
	input := purchase.ListPOInput{
		SupplierID:  c.QueryParam("supplier_id"),
		OutletID:    c.QueryParam("outlet_id"),
		WarehouseID: c.QueryParam("warehouse_id"),
		Status:      c.QueryParam("status"),
		Search:      c.QueryParam("search"),
		Page:        getIntParam(c, "page", 1),
		PerPage:     getIntParam(c, "per_page", 20),
	}

	pos, total, err := h.purchaseUseCase.ListPurchaseOrders(c.Request().Context(), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.List(pos, input.Page, input.PerPage, total, ""))
}

func (h *PurchaseHandler) GetPurchaseOrder(c echo.Context) error {
	id := c.Param("id")
	result, err := h.purchaseUseCase.GetPurchaseOrderByID(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(result, ""))
}

func (h *PurchaseHandler) CreatePurchaseOrder(c echo.Context) error {
	var input purchase.CreatePOInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	input.CreatedBy = getUserID(c)
	result, err := h.purchaseUseCase.CreatePurchaseOrder(c.Request().Context(), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, response.Created(result, "Purchase order created"))
}

func (h *PurchaseHandler) UpdatePurchaseOrder(c echo.Context) error {
	id := c.Param("id")
	var input purchase.UpdatePOInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	result, err := h.purchaseUseCase.UpdatePurchaseOrder(c.Request().Context(), id, input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(result, "Purchase order updated"))
}

func (h *PurchaseHandler) ApprovePurchaseOrder(c echo.Context) error {
	id := c.Param("id")
	approverID := getUserID(c)
	if err := h.purchaseUseCase.ApprovePurchaseOrder(c.Request().Context(), id, approverID); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(nil, "Purchase order approved"))
}

func (h *PurchaseHandler) SendPurchaseOrder(c echo.Context) error {
	id := c.Param("id")
	if err := h.purchaseUseCase.SendPurchaseOrder(c.Request().Context(), id); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(nil, "Purchase order sent"))
}

func (h *PurchaseHandler) CancelPurchaseOrder(c echo.Context) error {
	id := c.Param("id")
	if err := h.purchaseUseCase.CancelPurchaseOrder(c.Request().Context(), id); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(nil, "Purchase order canceled"))
}

// Goods Receipts

func (h *PurchaseHandler) ListGoodsReceipts(c echo.Context) error {
	input := purchase.ListGRInput{
		PurchaseOrderID: c.QueryParam("purchase_order_id"),
		WarehouseID:     c.QueryParam("warehouse_id"),
		Status:          c.QueryParam("status"),
		Search:          c.QueryParam("search"),
		Page:            getIntParam(c, "page", 1),
		PerPage:         getIntParam(c, "per_page", 20),
	}

	grs, total, err := h.purchaseUseCase.ListGoodsReceipts(c.Request().Context(), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.List(grs, input.Page, input.PerPage, total, ""))
}

func (h *PurchaseHandler) GetGoodsReceipt(c echo.Context) error {
	id := c.Param("id")
	result, err := h.purchaseUseCase.GetGoodsReceiptByID(c.Request().Context(), id)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(result, ""))
}

func (h *PurchaseHandler) CreateGoodsReceipt(c echo.Context) error {
	var input purchase.CreateGRInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	input.ReceivedBy = getUserID(c)
	result, err := h.purchaseUseCase.CreateGoodsReceipt(c.Request().Context(), input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusCreated, response.Created(result, "Goods receipt created"))
}

func (h *PurchaseHandler) UpdateGoodsReceipt(c echo.Context) error {
	id := c.Param("id")
	var input purchase.UpdateGRInput
	if err := c.Bind(&input); err != nil {
		return err
	}
	result, err := h.purchaseUseCase.UpdateGoodsReceipt(c.Request().Context(), id, input)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(result, "Goods receipt updated"))
}

func (h *PurchaseHandler) CompleteGoodsReceipt(c echo.Context) error {
	id := c.Param("id")
	userID := getUserID(c)
	if err := h.purchaseUseCase.CompleteGoodsReceipt(c.Request().Context(), id, userID); err != nil {
		return err
	}
	return c.JSON(http.StatusOK, response.Success(nil, "Goods receipt completed"))
}

// Helper functions

func getUserID(c echo.Context) string {
	if id, ok := c.Get("user_id").(string); ok {
		return id
	}
	return ""
}

func getIntParam(c echo.Context, name string, defaultVal int) int {
	val, err := strconv.Atoi(c.QueryParam(name))
	if err != nil || val < 1 {
		return defaultVal
	}
	return val
}
