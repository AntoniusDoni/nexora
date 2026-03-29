package purchase

import (
	"context"
	"fmt"
	"time"

	"github.com/your-org/nexora/internal/domain/entity"
	"github.com/your-org/nexora/internal/domain/repository"
	"github.com/your-org/nexora/internal/infrastructure/database"
	"github.com/your-org/nexora/internal/pkg/errs"
)

// UseCase defines the purchase use case interface
type UseCase interface {
	// Supplier operations
	CreateSupplier(ctx context.Context, input CreateSupplierInput) (*entity.Supplier, error)
	GetSupplierByID(ctx context.Context, id string) (*entity.Supplier, error)
	ListSuppliers(ctx context.Context, filter ListSupplierInput) ([]entity.Supplier, int64, error)
	UpdateSupplier(ctx context.Context, id string, input UpdateSupplierInput) (*entity.Supplier, error)
	DeleteSupplier(ctx context.Context, id string) error

	// Purchase Request operations
	CreatePurchaseRequest(ctx context.Context, input CreatePRInput) (*entity.PurchaseRequest, error)
	GetPurchaseRequestByID(ctx context.Context, id string) (*entity.PurchaseRequest, error)
	ListPurchaseRequests(ctx context.Context, filter ListPRInput) ([]entity.PurchaseRequest, int64, error)
	UpdatePurchaseRequest(ctx context.Context, id string, input UpdatePRInput) (*entity.PurchaseRequest, error)
	SubmitPurchaseRequest(ctx context.Context, id string) error
	ApprovePurchaseRequest(ctx context.Context, id string, approverID string) error
	RejectPurchaseRequest(ctx context.Context, id string, rejecterID string, reason string) error
	ConvertPRtoPO(ctx context.Context, prID string, input ConvertPRtoPOInput) (*entity.PurchaseOrder, error)

	// Purchase Order operations
	CreatePurchaseOrder(ctx context.Context, input CreatePOInput) (*entity.PurchaseOrder, error)
	GetPurchaseOrderByID(ctx context.Context, id string) (*entity.PurchaseOrder, error)
	ListPurchaseOrders(ctx context.Context, filter ListPOInput) ([]entity.PurchaseOrder, int64, error)
	UpdatePurchaseOrder(ctx context.Context, id string, input UpdatePOInput) (*entity.PurchaseOrder, error)
	ApprovePurchaseOrder(ctx context.Context, id string, approverID string) error
	SendPurchaseOrder(ctx context.Context, id string) error
	CancelPurchaseOrder(ctx context.Context, id string) error

	// Goods Receipt operations
	CreateGoodsReceipt(ctx context.Context, input CreateGRInput) (*entity.GoodsReceipt, error)
	GetGoodsReceiptByID(ctx context.Context, id string) (*entity.GoodsReceipt, error)
	ListGoodsReceipts(ctx context.Context, filter ListGRInput) ([]entity.GoodsReceipt, int64, error)
	UpdateGoodsReceipt(ctx context.Context, id string, input UpdateGRInput) (*entity.GoodsReceipt, error)
	CompleteGoodsReceipt(ctx context.Context, id string, userID string) error
}

type purchaseUseCase struct {
	supplierRepo repository.SupplierRepository
	prRepo       repository.PurchaseRequestRepository
	poRepo       repository.PurchaseOrderRepository
	grRepo       repository.GoodsReceiptRepository
	invRepo      repository.InventoryRepository
	productRepo  repository.ProductRepository
	txMgr        *database.TransactionManager
}

// NewUseCase creates a new purchase use case
func NewUseCase(
	supplierRepo repository.SupplierRepository,
	prRepo repository.PurchaseRequestRepository,
	poRepo repository.PurchaseOrderRepository,
	grRepo repository.GoodsReceiptRepository,
	invRepo repository.InventoryRepository,
	productRepo repository.ProductRepository,
	txMgr *database.TransactionManager,
) UseCase {
	return &purchaseUseCase{
		supplierRepo: supplierRepo,
		prRepo:       prRepo,
		poRepo:       poRepo,
		grRepo:       grRepo,
		invRepo:      invRepo,
		productRepo:  productRepo,
		txMgr:        txMgr,
	}
}

// Supplier operations

func (u *purchaseUseCase) CreateSupplier(ctx context.Context, input CreateSupplierInput) (*entity.Supplier, error) {
	exists, err := u.supplierRepo.ExistsByCode(ctx, input.Code)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errs.NewConflictError("Supplier code already exists")
	}

	supplier := &entity.Supplier{
		Code:          input.Code,
		Name:          input.Name,
		Phone:         input.Phone,
		Email:         input.Email,
		Address:       input.Address,
		ContactPerson: input.ContactPerson,
		PaymentTerms:  input.PaymentTerms,
		PaymentDays:   input.PaymentDays,
		CreditLimit:   input.CreditLimit,
		IsActive:      true,
	}

	if err := u.supplierRepo.Create(ctx, supplier); err != nil {
		return nil, err
	}

	return supplier, nil
}

func (u *purchaseUseCase) GetSupplierByID(ctx context.Context, id string) (*entity.Supplier, error) {
	supplier, err := u.supplierRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Supplier")
	}
	return supplier, nil
}

func (u *purchaseUseCase) ListSuppliers(ctx context.Context, filter ListSupplierInput) ([]entity.Supplier, int64, error) {
	repoFilter := repository.SupplierFilter{
		Search:   filter.Search,
		IsActive: filter.IsActive,
		Limit:    filter.PerPage,
		Offset:   (filter.Page - 1) * filter.PerPage,
		SortBy:   filter.SortBy,
		SortDir:  filter.SortOrder,
	}
	return u.supplierRepo.List(ctx, repoFilter)
}

func (u *purchaseUseCase) UpdateSupplier(ctx context.Context, id string, input UpdateSupplierInput) (*entity.Supplier, error) {
	supplier, err := u.supplierRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Supplier")
	}

	if input.Name != "" {
		supplier.Name = input.Name
	}
	if input.Phone != "" {
		supplier.Phone = input.Phone
	}
	if input.Email != "" {
		supplier.Email = input.Email
	}
	if input.Address != "" {
		supplier.Address = input.Address
	}
	if input.ContactPerson != "" {
		supplier.ContactPerson = input.ContactPerson
	}
	if input.IsActive != nil {
		supplier.IsActive = *input.IsActive
	}

	if err := u.supplierRepo.Update(ctx, supplier); err != nil {
		return nil, err
	}

	return supplier, nil
}

func (u *purchaseUseCase) DeleteSupplier(ctx context.Context, id string) error {
	_, err := u.supplierRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Supplier")
	}
	return u.supplierRepo.Delete(ctx, id)
}

// Purchase Request operations

func (u *purchaseUseCase) CreatePurchaseRequest(ctx context.Context, input CreatePRInput) (*entity.PurchaseRequest, error) {
	prNo, err := u.prRepo.GeneratePRNo(ctx, input.OutletID)
	if err != nil {
		return nil, err
	}

	var totalEstimate float64
	items := make([]entity.PurchaseRequestItem, 0, len(input.Items))

	for _, item := range input.Items {
		lineTotal := item.QtyRequested * item.EstimatedCost
		totalEstimate += lineTotal

		items = append(items, entity.PurchaseRequestItem{
			ProductID:     item.ProductID,
			VariantID:     item.VariantID,
			QtyRequested:  item.QtyRequested,
			EstimatedCost: item.EstimatedCost,
			LineTotal:     lineTotal,
			Notes:         item.Notes,
		})
	}

	pr := &entity.PurchaseRequest{
		OutletID:      input.OutletID,
		RequestedBy:   input.RequestedBy,
		PRNo:          prNo,
		Status:        entity.PRStatusDraft,
		Priority:      input.Priority,
		RequestDate:   time.Now(),
		RequiredDate:  input.RequiredDate,
		Reason:        input.Reason,
		Notes:         input.Notes,
		TotalEstimate: totalEstimate,
		Items:         items,
	}

	if err := u.prRepo.Create(ctx, pr); err != nil {
		return nil, err
	}

	return pr, nil
}

func (u *purchaseUseCase) GetPurchaseRequestByID(ctx context.Context, id string) (*entity.PurchaseRequest, error) {
	pr, err := u.prRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Purchase Request")
	}
	return pr, nil
}

func (u *purchaseUseCase) ListPurchaseRequests(ctx context.Context, filter ListPRInput) ([]entity.PurchaseRequest, int64, error) {
	repoFilter := repository.PurchaseRequestFilter{
		OutletID: filter.OutletID,
		Status:   filter.Status,
		Priority: filter.Priority,
		Search:   filter.Search,
		Limit:    filter.PerPage,
		Offset:   (filter.Page - 1) * filter.PerPage,
		SortBy:   filter.SortBy,
		SortDir:  filter.SortOrder,
	}
	return u.prRepo.List(ctx, repoFilter)
}

func (u *purchaseUseCase) UpdatePurchaseRequest(ctx context.Context, id string, input UpdatePRInput) (*entity.PurchaseRequest, error) {
	pr, err := u.prRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Purchase Request")
	}

	if !pr.CanEdit() {
		return nil, errs.NewBadRequestError("Purchase request cannot be edited in current status")
	}

	if input.Priority != "" {
		pr.Priority = input.Priority
	}
	if input.Reason != "" {
		pr.Reason = input.Reason
	}
	if input.Notes != "" {
		pr.Notes = input.Notes
	}

	if err := u.prRepo.Update(ctx, pr); err != nil {
		return nil, err
	}

	return pr, nil
}

func (u *purchaseUseCase) SubmitPurchaseRequest(ctx context.Context, id string) error {
	pr, err := u.prRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Purchase Request")
	}

	if pr.Status != entity.PRStatusDraft {
		return errs.NewBadRequestError("Only draft purchase requests can be submitted")
	}

	return u.prRepo.UpdateStatus(ctx, id, entity.PRStatusPending)
}

func (u *purchaseUseCase) ApprovePurchaseRequest(ctx context.Context, id, approverID string) error {
	pr, err := u.prRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Purchase Request")
	}

	if !pr.CanApprove() {
		return errs.NewBadRequestError("Purchase request cannot be approved in current status")
	}

	pr.Status = entity.PRStatusApproved
	pr.ApprovedBy = &approverID
	now := time.Now()
	pr.ApprovedAt = &now

	return u.prRepo.Update(ctx, pr)
}

func (u *purchaseUseCase) RejectPurchaseRequest(ctx context.Context, id, rejecterID, reason string) error {
	pr, err := u.prRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Purchase Request")
	}

	if !pr.CanReject() {
		return errs.NewBadRequestError("Purchase request cannot be rejected in current status")
	}

	pr.Status = entity.PRStatusRejected
	pr.RejectedBy = &rejecterID
	now := time.Now()
	pr.RejectedAt = &now
	pr.RejectionNotes = reason

	return u.prRepo.Update(ctx, pr)
}

func (u *purchaseUseCase) ConvertPRtoPO(ctx context.Context, prID string, input ConvertPRtoPOInput) (*entity.PurchaseOrder, error) {
	pr, err := u.prRepo.GetByID(ctx, prID)
	if err != nil {
		return nil, errs.NewNotFoundError("Purchase Request")
	}

	if !pr.CanConvertToPO() {
		return nil, errs.NewBadRequestError("Purchase request cannot be converted in current status")
	}

	// Create PO from PR
	poInput := CreatePOInput{
		SupplierID:   input.SupplierID,
		OutletID:     pr.OutletID,
		WarehouseID:  input.WarehouseID,
		PReferenceID: &prID,
		ExpectedDate: input.ExpectedDate,
		PaymentTerms: input.PaymentTerms,
		ShippingCost: input.ShippingCost,
		Notes:        input.Notes,
		CreatedBy:    input.CreatedBy,
	}

	// Convert PR items to PO items
	for _, prItem := range pr.Items {
		poInput.Items = append(poInput.Items, POItemInput{
			ProductID:  prItem.ProductID,
			VariantID:  prItem.VariantID,
			QtyOrdered: prItem.QtyRequested,
			UnitCost:   prItem.EstimatedCost,
		})
	}

	po, err := u.CreatePurchaseOrder(ctx, poInput)
	if err != nil {
		return nil, err
	}

	// Update PR status - non-critical, PO already created
	_ = u.prRepo.UpdateStatus(ctx, prID, entity.PRStatusConverted) //nolint:errcheck // Non-critical operation, PO already created

	return po, nil
}

// Purchase Order operations

func (u *purchaseUseCase) CreatePurchaseOrder(ctx context.Context, input CreatePOInput) (*entity.PurchaseOrder, error) {
	poNo, err := u.poRepo.GeneratePONo(ctx, input.OutletID)
	if err != nil {
		return nil, err
	}

	var subtotal float64
	items := make([]entity.PurchaseOrderItem, 0, len(input.Items))

	for _, item := range input.Items {
		lineTotal := item.QtyOrdered * item.UnitCost
		subtotal += lineTotal

		items = append(items, entity.PurchaseOrderItem{
			ProductID: item.ProductID,
			VariantID: item.VariantID,

			QtyOrdered:     item.QtyOrdered,
			UnitCost:       item.UnitCost,
			DiscountAmount: item.DiscountAmount,
			LineTotal:      lineTotal - item.DiscountAmount,
		})
	}

	po := &entity.PurchaseOrder{
		SupplierID:    input.SupplierID,
		OutletID:      input.OutletID,
		WarehouseID:   &input.WarehouseID,
		UserID:        input.CreatedBy,
		PReferenceID:  input.PReferenceID,
		PONo:          poNo,
		Status:        entity.POStatusDraft,
		OrderDate:     time.Now(),
		ExpectedDate:  input.ExpectedDate,
		Subtotal:      subtotal,
		DiscountTotal: input.DiscountTotal,
		ShippingCost:  input.ShippingCost,
		TotalAmount:   subtotal + input.ShippingCost - input.DiscountTotal,
		Notes:         input.Notes,
		PaymentTerms:  input.PaymentTerms,
		Items:         items,
	}

	if err := u.poRepo.Create(ctx, po); err != nil {
		return nil, err
	}

	return po, nil
}

func (u *purchaseUseCase) GetPurchaseOrderByID(ctx context.Context, id string) (*entity.PurchaseOrder, error) {
	po, err := u.poRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Purchase Order")
	}
	return po, nil
}

func (u *purchaseUseCase) ListPurchaseOrders(ctx context.Context, filter ListPOInput) ([]entity.PurchaseOrder, int64, error) {
	repoFilter := repository.PurchaseOrderFilter{
		SupplierID:  filter.SupplierID,
		OutletID:    filter.OutletID,
		WarehouseID: filter.WarehouseID,
		Status:      filter.Status,
		Search:      filter.Search,
		Limit:       filter.PerPage,
		Offset:      (filter.Page - 1) * filter.PerPage,
		SortBy:      filter.SortBy,
		SortDir:     filter.SortOrder,
	}
	return u.poRepo.List(ctx, repoFilter)
}

func (u *purchaseUseCase) UpdatePurchaseOrder(ctx context.Context, id string, input UpdatePOInput) (*entity.PurchaseOrder, error) {
	po, err := u.poRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Purchase Order")
	}

	if !po.CanEdit() {
		return nil, errs.NewBadRequestError("Purchase order cannot be edited in current status")
	}

	if input.Notes != "" {
		po.Notes = input.Notes
	}
	if input.PaymentTerms != "" {
		po.PaymentTerms = input.PaymentTerms
	}

	if err := u.poRepo.Update(ctx, po); err != nil {
		return nil, err
	}

	return po, nil
}

func (u *purchaseUseCase) ApprovePurchaseOrder(ctx context.Context, id, approverID string) error {
	po, err := u.poRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Purchase Order")
	}

	if !po.CanApprove() {
		return errs.NewBadRequestError("Purchase order cannot be approved in current status")
	}

	po.Status = entity.POStatusApproved
	po.ApprovedBy = &approverID
	now := time.Now()
	po.ApprovedAt = &now

	return u.poRepo.Update(ctx, po)
}

func (u *purchaseUseCase) SendPurchaseOrder(ctx context.Context, id string) error {
	po, err := u.poRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Purchase Order")
	}

	if !po.CanSend() {
		return errs.NewBadRequestError("Purchase order cannot be sent in current status")
	}

	return u.poRepo.UpdateStatus(ctx, id, entity.POStatusSent)
}

func (u *purchaseUseCase) CancelPurchaseOrder(ctx context.Context, id string) error {
	po, err := u.poRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Purchase Order")
	}

	if !po.CanCancel() {
		return errs.NewBadRequestError("Purchase order cannot be canceled in current status")
	}

	return u.poRepo.UpdateStatus(ctx, id, entity.POStatusCanceled)
}

// Goods Receipt operations

func (u *purchaseUseCase) CreateGoodsReceipt(ctx context.Context, input CreateGRInput) (*entity.GoodsReceipt, error) {
	// Verify PO exists and can receive goods
	po, err := u.poRepo.GetByID(ctx, input.PurchaseOrderID)
	if err != nil {
		return nil, errs.NewNotFoundError("Purchase Order")
	}

	if !po.CanReceive() {
		return nil, errs.NewBadRequestError("Purchase order cannot receive goods in current status")
	}

	receiptNo, err := u.grRepo.GenerateReceiptNo(ctx, input.WarehouseID)
	if err != nil {
		return nil, err
	}

	items := make([]entity.GoodsReceiptItem, 0, len(input.Items))
	for _, item := range input.Items {
		items = append(items, entity.GoodsReceiptItem{
			POItemID:     item.POItemID,
			ProductID:    item.ProductID,
			VariantID:    item.VariantID,
			LocationID:   item.LocationID,
			QtyReceived:  item.QtyReceived,
			QtyRejected:  item.QtyRejected,
			RejectReason: item.RejectReason,
			BatchNo:      item.BatchNo,
			ExpiryDate:   item.ExpiryDate,
		})
	}

	gr := &entity.GoodsReceipt{
		PurchaseOrderID: input.PurchaseOrderID,
		WarehouseID:     &input.WarehouseID,
		ReceivedBy:      input.ReceivedBy,
		ReceiptNo:       receiptNo,
		ReceiptDate:     input.ReceiptDate,
		Status:          entity.GRStatusDraft,
		Notes:           input.Notes,
		Items:           items,
	}

	if err := u.grRepo.Create(ctx, gr); err != nil {
		return nil, err
	}

	return gr, nil
}

func (u *purchaseUseCase) GetGoodsReceiptByID(ctx context.Context, id string) (*entity.GoodsReceipt, error) {
	gr, err := u.grRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Goods Receipt")
	}
	return gr, nil
}

func (u *purchaseUseCase) ListGoodsReceipts(ctx context.Context, filter ListGRInput) ([]entity.GoodsReceipt, int64, error) {
	repoFilter := repository.GoodsReceiptFilter{
		PurchaseOrderID: filter.PurchaseOrderID,
		WarehouseID:     filter.WarehouseID,
		Status:          filter.Status,
		Search:          filter.Search,
		Limit:           filter.PerPage,
		Offset:          (filter.Page - 1) * filter.PerPage,
		SortBy:          filter.SortBy,
		SortDir:         filter.SortOrder,
	}
	return u.grRepo.List(ctx, repoFilter)
}

func (u *purchaseUseCase) UpdateGoodsReceipt(ctx context.Context, id string, input UpdateGRInput) (*entity.GoodsReceipt, error) {
	gr, err := u.grRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Goods Receipt")
	}

	if !gr.CanEdit() {
		return nil, errs.NewBadRequestError("Goods receipt cannot be edited in current status")
	}

	if input.Notes != "" {
		gr.Notes = input.Notes
	}

	if err := u.grRepo.Update(ctx, gr); err != nil {
		return nil, err
	}

	return gr, nil
}

func (u *purchaseUseCase) CompleteGoodsReceipt(ctx context.Context, id, userID string) error {
	return u.txMgr.WithTransaction(ctx, func(ctx context.Context) error {
		gr, err := u.grRepo.GetByID(ctx, id)
		if err != nil {
			return errs.NewNotFoundError("Goods Receipt")
		}

		if !gr.CanComplete() {
			return errs.NewBadRequestError("Goods receipt cannot be completed in current status")
		}

		// Update inventory for each received item
		for _, item := range gr.Items {
			if item.QtyReceived > 0 {
				// Create stock movement
				movement := &entity.StockMovement{
					OutletID:      gr.PurchaseOrder.OutletID,
					WarehouseID:   gr.WarehouseID,
					ProductID:     item.ProductID,
					VariantID:     item.VariantID,
					MovementType:  entity.MovementTypeIn,
					Qty:           item.QtyReceived,
					ReferenceType: "goods_receipt",
					ReferenceID:   gr.ID,
					Notes:         "Goods received from PO: " + gr.PurchaseOrder.PONo,
					CreatedBy:     userID,
				}

				// Update inventory
				inv, err := u.invRepo.GetByProduct(ctx, gr.PurchaseOrder.OutletID, item.ProductID, item.VariantID)
				if err != nil {
					// Create new inventory record
					inv = &entity.Inventory{
						OutletID:     gr.PurchaseOrder.OutletID,
						WarehouseID:  gr.WarehouseID,
						ProductID:    item.ProductID,
						VariantID:    item.VariantID,
						QtyOnHand:    item.QtyReceived,
						QtyAvailable: item.QtyReceived,
					}
					if err := u.invRepo.Upsert(ctx, inv); err != nil {
						return err
					}
				} else {
					movement.QtyBefore = inv.QtyOnHand
					movement.QtyAfter = inv.QtyOnHand + item.QtyReceived
					if err := u.invRepo.IncrementQty(ctx, inv.ID, item.QtyReceived); err != nil {
						return err
					}
				}
			}
		}

		// Update PO item received quantities
		po, err := u.poRepo.GetByID(ctx, gr.PurchaseOrderID)
		if err != nil {
			return fmt.Errorf("failed to get purchase order: %w", err)
		}
		for _, grItem := range gr.Items {
			for i := range po.Items {
				if po.Items[i].ID == grItem.POItemID {
					po.Items[i].QtyReceived += grItem.QtyReceived
				}
			}
		}

		// Check if PO is fully received
		if po.IsFullyReceived() {
			if err := u.poRepo.UpdateStatus(ctx, po.ID, entity.POStatusReceived); err != nil {
				return fmt.Errorf("failed to update PO status: %w", err)
			}
		} else {
			if err := u.poRepo.UpdateStatus(ctx, po.ID, entity.POStatusPartialReceived); err != nil {
				return fmt.Errorf("failed to update PO status: %w", err)
			}
		}

		// Complete the goods receipt
		return u.grRepo.UpdateStatus(ctx, id, entity.GRStatusCompleted)
	})
}
