package inventory

import (
	"context"

	"github.com/your-org/nexora/internal/domain/entity"
	"github.com/your-org/nexora/internal/domain/repository"
	"github.com/your-org/nexora/internal/infrastructure/database"
	"github.com/your-org/nexora/internal/pkg/errs"
)

type UseCase interface {
	List(ctx context.Context, filter ListInventoryInput) ([]entity.Inventory, int64, error)
	GetSummary(ctx context.Context, outletID string) (*InventorySummary, error)
	GetLowStock(ctx context.Context, outletID string) ([]entity.Inventory, error)
	Adjust(ctx context.Context, input AdjustInventoryInput) error
	Transfer(ctx context.Context, input TransferStockInput) error
	StockCount(ctx context.Context, input StockCountInput) error
	ListMovements(ctx context.Context, filter ListMovementsInput) ([]entity.StockMovement, int64, error)
	GetMovement(ctx context.Context, id string) (*entity.StockMovement, error)
}

type useCase struct {
	invRepo     repository.InventoryRepository
	productRepo repository.ProductRepository
	txMgr       *database.TransactionManager
}

func NewUseCase(
	invRepo repository.InventoryRepository,
	productRepo repository.ProductRepository,
	txMgr *database.TransactionManager,
) UseCase {
	return &useCase{invRepo: invRepo, productRepo: productRepo, txMgr: txMgr}
}

func (u *useCase) List(ctx context.Context, filter ListInventoryInput) ([]entity.Inventory, int64, error) {
	repoFilter := repository.InventoryFilter{
		OutletID:    filter.OutletID,
		WarehouseID: filter.WarehouseID,
		ProductID:   filter.ProductID,
		CategoryID:  filter.CategoryID,
		Search:      filter.Search,
		LowStock:    filter.LowStock,
		OutOfStock:  filter.OutOfStock,
		Limit:       filter.PerPage,
		Offset:      (filter.Page - 1) * filter.PerPage,
		SortBy:      filter.SortBy,
		SortDir:     filter.SortOrder,
	}
	return u.invRepo.List(ctx, repoFilter)
}

func (u *useCase) GetSummary(ctx context.Context, outletID string) (*InventorySummary, error) {
	inventories, err := u.invRepo.GetByOutlet(ctx, outletID)
	if err != nil {
		return nil, err
	}

	summary := &InventorySummary{}
	for _, inv := range inventories {
		summary.TotalProducts++
		if inv.Product != nil {
			summary.TotalValue += inv.QtyOnHand * inv.Product.CostPrice
		}
		if inv.NeedsReorder() {
			summary.ReorderCount++
			if inv.QtyAvailable <= 0 {
				summary.OutOfStockCount++
			} else {
				summary.LowStockCount++
			}
		}
	}
	return summary, nil
}

func (u *useCase) GetLowStock(ctx context.Context, outletID string) ([]entity.Inventory, error) {
	return u.invRepo.GetLowStock(ctx, outletID)
}

func (u *useCase) Adjust(ctx context.Context, input AdjustInventoryInput) error {
	return u.txMgr.WithTransaction(ctx, func(ctx context.Context) error {
		inv, err := u.invRepo.GetByProduct(ctx, input.OutletID, input.ProductID, input.VariantID)
		if err != nil {
			inv = &entity.Inventory{
				OutletID:     input.OutletID,
				WarehouseID:  input.WarehouseID,
				ProductID:    input.ProductID,
				VariantID:    input.VariantID,
				QtyOnHand:    0,
				QtyAvailable: 0,
			}
		}

		qtyBefore := inv.QtyOnHand
		newQty := inv.QtyOnHand + input.AdjustQty

		if newQty < 0 {
			return errs.NewBadRequestError("Adjustment would result in negative stock")
		}

		movement := &entity.StockMovement{
			OutletID:      input.OutletID,
			WarehouseID:   input.WarehouseID,
			ProductID:     input.ProductID,
			VariantID:     input.VariantID,
			MovementType:  entity.MovementTypeAdjustment,
			Qty:           input.AdjustQty,
			QtyBefore:     qtyBefore,
			QtyAfter:      newQty,
			ReferenceType: "adjustment",
			Notes:         input.Reason,
			CreatedBy:     input.UserID,
		}

		inv.QtyOnHand = newQty
		inv.UpdateAvailable()

		if err := u.invRepo.Upsert(ctx, inv); err != nil {
			return err
		}
		return u.invRepo.CreateMovement(ctx, movement)
	})
}

func (u *useCase) Transfer(ctx context.Context, input TransferStockInput) error {
	return u.txMgr.WithTransaction(ctx, func(ctx context.Context) error {
		for _, item := range input.Items {
			srcInv, err := u.invRepo.GetByProduct(ctx, input.FromOutletID, item.ProductID, item.VariantID)
			if err != nil {
				return errs.NewNotFoundError("Source inventory not found")
			}

			if srcInv.QtyAvailable < item.Qty {
				return errs.NewBadRequestError("Insufficient stock for transfer")
			}

			qtyBefore := srcInv.QtyOnHand
			srcInv.QtyOnHand -= item.Qty
			srcInv.UpdateAvailable()

			if err := u.invRepo.Update(ctx, srcInv); err != nil {
				return err
			}

			outMovement := &entity.StockMovement{
				OutletID:      input.FromOutletID,
				WarehouseID:   input.FromWarehouseID,
				ProductID:     item.ProductID,
				VariantID:     item.VariantID,
				MovementType:  entity.MovementTypeTransfer,
				Qty:           -item.Qty,
				QtyBefore:     qtyBefore,
				QtyAfter:      srcInv.QtyOnHand,
				ReferenceType: "transfer_out",
				Notes:         item.Notes,
				CreatedBy:     input.UserID,
			}

			if err := u.invRepo.CreateMovement(ctx, outMovement); err != nil {
				return err
			}

			dstInv, err := u.invRepo.GetByProduct(ctx, input.ToOutletID, item.ProductID, item.VariantID)
			if err != nil {
				dstInv = &entity.Inventory{
					OutletID:     input.ToOutletID,
					WarehouseID:  input.ToWarehouseID,
					ProductID:    item.ProductID,
					VariantID:    item.VariantID,
					QtyOnHand:    0,
					QtyAvailable: 0,
				}
			}

			dstQtyBefore := dstInv.QtyOnHand
			dstInv.QtyOnHand += item.Qty
			dstInv.UpdateAvailable()

			if err := u.invRepo.Upsert(ctx, dstInv); err != nil {
				return err
			}

			inMovement := &entity.StockMovement{
				OutletID:      input.ToOutletID,
				WarehouseID:   input.ToWarehouseID,
				ProductID:     item.ProductID,
				VariantID:     item.VariantID,
				MovementType:  entity.MovementTypeTransfer,
				Qty:           item.Qty,
				QtyBefore:     dstQtyBefore,
				QtyAfter:      dstInv.QtyOnHand,
				ReferenceType: "transfer_in",
				Notes:         item.Notes,
				CreatedBy:     input.UserID,
			}

			if err := u.invRepo.CreateMovement(ctx, inMovement); err != nil {
				return err
			}
		}
		return nil
	})
}

func (u *useCase) StockCount(ctx context.Context, input StockCountInput) error {
	return u.txMgr.WithTransaction(ctx, func(ctx context.Context) error {
		for _, item := range input.Items {
			inv, err := u.invRepo.GetByProduct(ctx, input.OutletID, item.ProductID, item.VariantID)
			if err != nil {
				continue
			}

			difference := item.CountedQty - item.SystemQty

			if difference != 0 {
				movement := &entity.StockMovement{
					OutletID:      input.OutletID,
					WarehouseID:   input.WarehouseID,
					ProductID:     item.ProductID,
					VariantID:     item.VariantID,
					MovementType:  entity.MovementTypeAdjustment,
					Qty:           difference,
					QtyBefore:     item.SystemQty,
					QtyAfter:      item.CountedQty,
					ReferenceType: "stock_count",
					Notes:         item.Notes,
					CreatedBy:     input.UserID,
				}

				if err := u.invRepo.CreateMovement(ctx, movement); err != nil {
					return err
				}

				inv.QtyOnHand = item.CountedQty
				inv.UpdateAvailable()
				if err := u.invRepo.Update(ctx, inv); err != nil {
					return err
				}
			}

			if err := u.invRepo.UpdateLastCount(ctx, inv.ID, input.CountDate); err != nil {
				return err
			}
		}
		return nil
	})
}

func (u *useCase) ListMovements(ctx context.Context, filter ListMovementsInput) ([]entity.StockMovement, int64, error) {
	repoFilter := repository.StockMovementFilter{
		OutletID:      filter.OutletID,
		WarehouseID:   filter.WarehouseID,
		ProductID:     filter.ProductID,
		MovementType:  filter.MovementType,
		ReferenceType: filter.ReferenceType,
		Limit:         filter.PerPage,
		Offset:        (filter.Page - 1) * filter.PerPage,
		SortBy:        filter.SortBy,
		SortDir:       filter.SortOrder,
	}
	return u.invRepo.ListMovements(ctx, repoFilter)
}

func (u *useCase) GetMovement(ctx context.Context, id string) (*entity.StockMovement, error) {
	movement, err := u.invRepo.GetMovementByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Stock Movement")
	}
	return movement, nil
}
