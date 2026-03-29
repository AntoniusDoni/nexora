package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/your-org/nexora/internal/domain/entity"
	domainRepo "github.com/your-org/nexora/internal/domain/repository"
	"github.com/your-org/nexora/internal/infrastructure/database"
)

// Sort direction constants.
const (
	SortDirDesc     = "desc"
	SortDirDescSQL  = " DESC"
	DefaultSortDesc = "created_at DESC"
)

// ProductRepositoryImpl implements ProductRepository.
type ProductRepositoryImpl struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) domainRepo.ProductRepository {
	return &ProductRepositoryImpl{db: db}
}

func (r *ProductRepositoryImpl) Create(ctx context.Context, product *entity.Product) error {
	return database.GetTx(ctx, r.db).Create(product).Error
}

func (r *ProductRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.Product, error) {
	var product entity.Product
	err := database.GetTx(ctx, r.db).Preload("Category").Preload("Variants").Preload("Images").First(&product, id).Error
	return &product, err
}

func (r *ProductRepositoryImpl) GetBySKU(ctx context.Context, sku string) (*entity.Product, error) {
	var product entity.Product
	err := database.GetTx(ctx, r.db).Where("sku = ?", sku).First(&product).Error
	return &product, err
}

func (r *ProductRepositoryImpl) GetByBarcode(ctx context.Context, barcode string) (*entity.Product, error) {
	var product entity.Product
	err := database.GetTx(ctx, r.db).Where("barcode = ?", barcode).First(&product).Error
	return &product, err
}

func (r *ProductRepositoryImpl) Update(ctx context.Context, product *entity.Product) error {
	return database.GetTx(ctx, r.db).Save(product).Error
}

func (r *ProductRepositoryImpl) Delete(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.Product{}, id).Error
}

func (r *ProductRepositoryImpl) List(ctx context.Context, filter domainRepo.ProductFilter) ([]entity.Product, int64, error) {
	var products []entity.Product
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.Product{})

	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("name ILIKE ? OR sku ILIKE ? OR barcode ILIKE ?", search, search, search)
	}
	if filter.CategoryID != nil {
		query = query.Where("category_id = ?", *filter.CategoryID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.MinPrice > 0 {
		query = query.Where("base_price >= ?", filter.MinPrice)
	}
	if filter.MaxPrice > 0 {
		query = query.Where("base_price <= ?", filter.MaxPrice)
	}

	query.Count(&total)

	if filter.SortBy != "" {
		order := filter.SortBy
		if filter.SortDir == SortDirDesc {
			order += SortDirDescSQL
		}
		query = query.Order(order)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&products).Error
	return products, total, err
}

func (r *ProductRepositoryImpl) GetByIDs(ctx context.Context, ids []string) ([]entity.Product, error) {
	var products []entity.Product
	err := database.GetTx(ctx, r.db).Where("id IN ?", ids).Find(&products).Error
	return products, err
}

func (r *ProductRepositoryImpl) ExistsBySKU(ctx context.Context, sku string) (bool, error) {
	var count int64
	err := database.GetTx(ctx, r.db).Model(&entity.Product{}).Where("sku = ?", sku).Count(&count).Error
	return count > 0, err
}

func (r *ProductRepositoryImpl) ExistsByBarcode(ctx context.Context, barcode string) (bool, error) {
	var count int64
	err := database.GetTx(ctx, r.db).Model(&entity.Product{}).Where("barcode = ?", barcode).Count(&count).Error
	return count > 0, err
}

// Variant methods
func (r *ProductRepositoryImpl) CreateVariant(ctx context.Context, variant *entity.ProductVariant) error {
	return database.GetTx(ctx, r.db).Create(variant).Error
}

func (r *ProductRepositoryImpl) GetVariantByID(ctx context.Context, id string) (*entity.ProductVariant, error) {
	var variant entity.ProductVariant
	err := database.GetTx(ctx, r.db).First(&variant, id).Error
	return &variant, err
}

func (r *ProductRepositoryImpl) UpdateVariant(ctx context.Context, variant *entity.ProductVariant) error {
	return database.GetTx(ctx, r.db).Save(variant).Error
}

func (r *ProductRepositoryImpl) DeleteVariant(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.ProductVariant{}, id).Error
}

// CategoryRepositoryImpl implements CategoryRepository
type CategoryRepositoryImpl struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) domainRepo.CategoryRepository {
	return &CategoryRepositoryImpl{db: db}
}

func (r *CategoryRepositoryImpl) Create(ctx context.Context, category *entity.Category) error {
	return database.GetTx(ctx, r.db).Create(category).Error
}

func (r *CategoryRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.Category, error) {
	var category entity.Category
	err := database.GetTx(ctx, r.db).First(&category, id).Error
	return &category, err
}

func (r *CategoryRepositoryImpl) GetBySlug(ctx context.Context, slug string) (*entity.Category, error) {
	var category entity.Category
	err := database.GetTx(ctx, r.db).Where("slug = ?", slug).First(&category).Error
	return &category, err
}

func (r *CategoryRepositoryImpl) Update(ctx context.Context, category *entity.Category) error {
	return database.GetTx(ctx, r.db).Save(category).Error
}

func (r *CategoryRepositoryImpl) Delete(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.Category{}, id).Error
}

func (r *CategoryRepositoryImpl) List(ctx context.Context, filter domainRepo.CategoryFilter) ([]entity.Category, int64, error) {
	var categories []entity.Category
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.Category{})

	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("name ILIKE ?", search)
	}
	if filter.ParentID != nil {
		query = query.Where("parent_id = ?", *filter.ParentID)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	query.Count(&total)

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Order("sort_order ASC").Find(&categories).Error
	return categories, total, err
}

func (r *CategoryRepositoryImpl) GetAll(ctx context.Context) ([]entity.Category, error) {
	var categories []entity.Category
	err := database.GetTx(ctx, r.db).Order("sort_order ASC").Find(&categories).Error
	return categories, err
}

func (r *CategoryRepositoryImpl) ExistsBySlug(ctx context.Context, slug string) (bool, error) {
	var count int64
	err := database.GetTx(ctx, r.db).Model(&entity.Category{}).Where("slug = ?", slug).Count(&count).Error
	return count > 0, err
}

func (r *CategoryRepositoryImpl) GetChildren(ctx context.Context, parentID int64) ([]entity.Category, error) {
	var categories []entity.Category
	err := database.GetTx(ctx, r.db).Where("parent_id = ?", parentID).Order("sort_order ASC").Find(&categories).Error
	return categories, err
}

func (r *CategoryRepositoryImpl) GetTree(ctx context.Context) ([]entity.Category, error) {
	var categories []entity.Category
	err := database.GetTx(ctx, r.db).Where("parent_id IS NULL").Preload("Children").Order("sort_order ASC").Find(&categories).Error
	return categories, err
}

// SupplierRepositoryImpl implements SupplierRepository
type SupplierRepositoryImpl struct {
	db *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) domainRepo.SupplierRepository {
	return &SupplierRepositoryImpl{db: db}
}

func (r *SupplierRepositoryImpl) Create(ctx context.Context, supplier *entity.Supplier) error {
	return database.GetTx(ctx, r.db).Create(supplier).Error
}

func (r *SupplierRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.Supplier, error) {
	var supplier entity.Supplier
	err := database.GetTx(ctx, r.db).First(&supplier, id).Error
	return &supplier, err
}

func (r *SupplierRepositoryImpl) GetByCode(ctx context.Context, code string) (*entity.Supplier, error) {
	var supplier entity.Supplier
	err := database.GetTx(ctx, r.db).Where("code = ?", code).First(&supplier).Error
	return &supplier, err
}

func (r *SupplierRepositoryImpl) Update(ctx context.Context, supplier *entity.Supplier) error {
	return database.GetTx(ctx, r.db).Save(supplier).Error
}

func (r *SupplierRepositoryImpl) Delete(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.Supplier{}, id).Error
}

func (r *SupplierRepositoryImpl) List(ctx context.Context, filter domainRepo.SupplierFilter) ([]entity.Supplier, int64, error) {
	var suppliers []entity.Supplier
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.Supplier{})

	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("name ILIKE ? OR code ILIKE ?", search, search)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	query.Count(&total)

	if filter.SortBy != "" {
		order := filter.SortBy
		if filter.SortDir == SortDirDesc {
			order += SortDirDescSQL
		}
		query = query.Order(order)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&suppliers).Error
	return suppliers, total, err
}

func (r *SupplierRepositoryImpl) GetAll(ctx context.Context) ([]entity.Supplier, error) {
	var suppliers []entity.Supplier
	err := database.GetTx(ctx, r.db).Where("is_active = ?", true).Find(&suppliers).Error
	return suppliers, err
}

func (r *SupplierRepositoryImpl) ExistsByCode(ctx context.Context, code string) (bool, error) {
	var count int64
	err := database.GetTx(ctx, r.db).Model(&entity.Supplier{}).Where("code = ?", code).Count(&count).Error
	return count > 0, err
}

// PurchaseRequestRepositoryImpl implements PurchaseRequestRepository
type PurchaseRequestRepositoryImpl struct {
	db *gorm.DB
}

func NewPurchaseRequestRepository(db *gorm.DB) domainRepo.PurchaseRequestRepository {
	return &PurchaseRequestRepositoryImpl{db: db}
}

func (r *PurchaseRequestRepositoryImpl) Create(ctx context.Context, pr *entity.PurchaseRequest) error {
	return database.GetTx(ctx, r.db).Create(pr).Error
}

func (r *PurchaseRequestRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.PurchaseRequest, error) {
	var pr entity.PurchaseRequest
	err := database.GetTx(ctx, r.db).Preload("Items").Preload("Items.Product").First(&pr, id).Error
	return &pr, err
}

func (r *PurchaseRequestRepositoryImpl) GetByPRNo(ctx context.Context, prNo string) (*entity.PurchaseRequest, error) {
	var pr entity.PurchaseRequest
	err := database.GetTx(ctx, r.db).Where("pr_no = ?", prNo).First(&pr).Error
	return &pr, err
}

func (r *PurchaseRequestRepositoryImpl) Update(ctx context.Context, pr *entity.PurchaseRequest) error {
	return database.GetTx(ctx, r.db).Save(pr).Error
}

func (r *PurchaseRequestRepositoryImpl) Delete(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.PurchaseRequest{}, id).Error
}

func (r *PurchaseRequestRepositoryImpl) List(ctx context.Context, filter domainRepo.PurchaseRequestFilter) ([]entity.PurchaseRequest, int64, error) {
	var prs []entity.PurchaseRequest
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.PurchaseRequest{})

	if filter.OutletID != "" {
		query = query.Where("outlet_id = ?", filter.OutletID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Priority != "" {
		query = query.Where("priority = ?", filter.Priority)
	}
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("pr_no ILIKE ?", search)
	}

	query.Count(&total)

	if filter.SortBy != "" {
		order := filter.SortBy
		if filter.SortDir == SortDirDesc {
			order += SortDirDescSQL
		}
		query = query.Order(order)
	} else {
		query = query.Order(DefaultSortDesc)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&prs).Error
	return prs, total, err
}

func (r *PurchaseRequestRepositoryImpl) UpdateStatus(ctx context.Context, id string, status entity.PurchaseRequestStatus) error {
	return database.GetTx(ctx, r.db).Model(&entity.PurchaseRequest{}).Where("id = ?", id).Update("status", status).Error
}

func (r *PurchaseRequestRepositoryImpl) GeneratePRNo(ctx context.Context, outletID string) (string, error) {
	today := time.Now().Format("20060102")
	return fmt.Sprintf("PR-%s-%s-%04d", outletID, today, 1), nil // TODO: implement proper sequence
}

// PurchaseOrderRepositoryImpl implements PurchaseOrderRepository
type PurchaseOrderRepositoryImpl struct {
	db *gorm.DB
}

func NewPurchaseOrderRepository(db *gorm.DB) domainRepo.PurchaseOrderRepository {
	return &PurchaseOrderRepositoryImpl{db: db}
}

func (r *PurchaseOrderRepositoryImpl) Create(ctx context.Context, po *entity.PurchaseOrder) error {
	return database.GetTx(ctx, r.db).Create(po).Error
}

func (r *PurchaseOrderRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.PurchaseOrder, error) {
	var po entity.PurchaseOrder
	err := database.GetTx(ctx, r.db).Preload("Items").Preload("Items.Product").Preload("Supplier").First(&po, id).Error
	return &po, err
}

func (r *PurchaseOrderRepositoryImpl) GetByPONo(ctx context.Context, poNo string) (*entity.PurchaseOrder, error) {
	var po entity.PurchaseOrder
	err := database.GetTx(ctx, r.db).Where("po_no = ?", poNo).First(&po).Error
	return &po, err
}

func (r *PurchaseOrderRepositoryImpl) Update(ctx context.Context, po *entity.PurchaseOrder) error {
	return database.GetTx(ctx, r.db).Save(po).Error
}

func (r *PurchaseOrderRepositoryImpl) Delete(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.PurchaseOrder{}, id).Error
}

func (r *PurchaseOrderRepositoryImpl) List(ctx context.Context, filter domainRepo.PurchaseOrderFilter) ([]entity.PurchaseOrder, int64, error) {
	var pos []entity.PurchaseOrder
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.PurchaseOrder{})

	if filter.SupplierID != "" {
		query = query.Where("supplier_id = ?", filter.SupplierID)
	}
	if filter.OutletID != "" {
		query = query.Where("outlet_id = ?", filter.OutletID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("po_no ILIKE ?", search)
	}

	query.Count(&total)

	if filter.SortBy != "" {
		order := filter.SortBy
		if filter.SortDir == SortDirDesc {
			order += SortDirDescSQL
		}
		query = query.Order(order)
	} else {
		query = query.Order(DefaultSortDesc)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&pos).Error
	return pos, total, err
}

func (r *PurchaseOrderRepositoryImpl) UpdateStatus(ctx context.Context, id string, status entity.PurchaseOrderStatus) error {
	return database.GetTx(ctx, r.db).Model(&entity.PurchaseOrder{}).Where("id = ?", id).Update("status", status).Error
}

func (r *PurchaseOrderRepositoryImpl) GeneratePONo(ctx context.Context, outletID string) (string, error) {
	today := time.Now().Format("20060102")
	return fmt.Sprintf("PO-%s-%s-%04d", outletID, today, 1), nil // TODO: implement proper sequence
}

// GoodsReceiptRepositoryImpl implements GoodsReceiptRepository
type GoodsReceiptRepositoryImpl struct {
	db *gorm.DB
}

func NewGoodsReceiptRepository(db *gorm.DB) domainRepo.GoodsReceiptRepository {
	return &GoodsReceiptRepositoryImpl{db: db}
}

func (r *GoodsReceiptRepositoryImpl) Create(ctx context.Context, gr *entity.GoodsReceipt) error {
	return database.GetTx(ctx, r.db).Create(gr).Error
}

func (r *GoodsReceiptRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.GoodsReceipt, error) {
	var gr entity.GoodsReceipt
	err := database.GetTx(ctx, r.db).Preload("Items").Preload("PurchaseOrder").First(&gr, id).Error
	return &gr, err
}

func (r *GoodsReceiptRepositoryImpl) GetByReceiptNo(ctx context.Context, receiptNo string) (*entity.GoodsReceipt, error) {
	var gr entity.GoodsReceipt
	err := database.GetTx(ctx, r.db).Where("receipt_no = ?", receiptNo).First(&gr).Error
	return &gr, err
}

func (r *GoodsReceiptRepositoryImpl) Update(ctx context.Context, gr *entity.GoodsReceipt) error {
	return database.GetTx(ctx, r.db).Save(gr).Error
}

func (r *GoodsReceiptRepositoryImpl) Delete(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.GoodsReceipt{}, id).Error
}

func (r *GoodsReceiptRepositoryImpl) List(ctx context.Context, filter domainRepo.GoodsReceiptFilter) ([]entity.GoodsReceipt, int64, error) {
	var grs []entity.GoodsReceipt
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.GoodsReceipt{})

	if filter.PurchaseOrderID != "" {
		query = query.Where("purchase_order_id = ?", filter.PurchaseOrderID)
	}
	if filter.WarehouseID != "" {
		query = query.Where("warehouse_id = ?", filter.WarehouseID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("receipt_no ILIKE ?", search)
	}

	query.Count(&total)

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Order("created_at DESC").Find(&grs).Error
	return grs, total, err
}

func (r *GoodsReceiptRepositoryImpl) GetByPOID(ctx context.Context, poID string) ([]entity.GoodsReceipt, error) {
	var grs []entity.GoodsReceipt
	err := database.GetTx(ctx, r.db).Where("purchase_order_id = ?", poID).Find(&grs).Error
	return grs, err
}

func (r *GoodsReceiptRepositoryImpl) UpdateStatus(ctx context.Context, id string, status entity.GoodsReceiptStatus) error {
	return database.GetTx(ctx, r.db).Model(&entity.GoodsReceipt{}).Where("id = ?", id).Update("status", status).Error
}

func (r *GoodsReceiptRepositoryImpl) GenerateReceiptNo(ctx context.Context, warehouseID string) (string, error) {
	today := time.Now().Format("20060102")
	return fmt.Sprintf("GR-%s-%s-%04d", warehouseID, today, 1), nil // TODO: implement proper sequence
}

// InventoryRepositoryImpl implements InventoryRepository
type InventoryRepositoryImpl struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) domainRepo.InventoryRepository {
	return &InventoryRepositoryImpl{db: db}
}

func (r *InventoryRepositoryImpl) Create(ctx context.Context, inventory *entity.Inventory) error {
	return database.GetTx(ctx, r.db).Create(inventory).Error
}

func (r *InventoryRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.Inventory, error) {
	var inv entity.Inventory
	err := database.GetTx(ctx, r.db).Preload("Product").First(&inv, id).Error
	return &inv, err
}

func (r *InventoryRepositoryImpl) Update(ctx context.Context, inventory *entity.Inventory) error {
	return database.GetTx(ctx, r.db).Save(inventory).Error
}

func (r *InventoryRepositoryImpl) List(ctx context.Context, filter domainRepo.InventoryFilter) ([]entity.Inventory, int64, error) {
	var inventories []entity.Inventory
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.Inventory{}).Preload("Product")

	if filter.OutletID != "" {
		query = query.Where("outlet_id = ?", filter.OutletID)
	}
	if filter.WarehouseID != "" {
		query = query.Where("warehouse_id = ?", filter.WarehouseID)
	}
	if filter.ProductID != "" {
		query = query.Where("product_id = ?", filter.ProductID)
	}
	if filter.LowStock {
		query = query.Where("qty_available <= reorder_level")
	}
	if filter.OutOfStock {
		query = query.Where("qty_available <= 0")
	}

	query.Count(&total)

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&inventories).Error
	return inventories, total, err
}

func (r *InventoryRepositoryImpl) GetByProduct(ctx context.Context, outletID, productID string, variantID *string) (*entity.Inventory, error) {
	var inv entity.Inventory
	query := database.GetTx(ctx, r.db).Where("outlet_id = ? AND product_id = ?", outletID, productID)
	if variantID != nil {
		query = query.Where("variant_id = ?", *variantID)
	} else {
		query = query.Where("variant_id IS NULL")
	}
	err := query.First(&inv).Error
	return &inv, err
}

func (r *InventoryRepositoryImpl) GetByOutlet(ctx context.Context, outletID string) ([]entity.Inventory, error) {
	var inventories []entity.Inventory
	err := database.GetTx(ctx, r.db).Preload("Product").Where("outlet_id = ?", outletID).Find(&inventories).Error
	return inventories, err
}

func (r *InventoryRepositoryImpl) GetLowStock(ctx context.Context, outletID string) ([]entity.Inventory, error) {
	var inventories []entity.Inventory
	err := database.GetTx(ctx, r.db).Preload("Product").
		Where("outlet_id = ? AND qty_available <= reorder_level", outletID).
		Find(&inventories).Error
	return inventories, err
}

func (r *InventoryRepositoryImpl) GetOutOfStock(ctx context.Context, outletID string) ([]entity.Inventory, error) {
	var inventories []entity.Inventory
	err := database.GetTx(ctx, r.db).Preload("Product").
		Where("outlet_id = ? AND qty_available <= 0", outletID).
		Find(&inventories).Error
	return inventories, err
}

func (r *InventoryRepositoryImpl) UpdateQty(ctx context.Context, id string, qtyOnHand, qtyReserved float64) error {
	return database.GetTx(ctx, r.db).Model(&entity.Inventory{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"qty_on_hand":   qtyOnHand,
			"qty_reserved":  qtyReserved,
			"qty_available": qtyOnHand - qtyReserved,
		}).Error
}

func (r *InventoryRepositoryImpl) IncrementQty(ctx context.Context, id string, qty float64) error {
	return database.GetTx(ctx, r.db).Model(&entity.Inventory{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"qty_on_hand":   gorm.Expr("qty_on_hand + ?", qty),
			"qty_available": gorm.Expr("qty_available + ?", qty),
		}).Error
}

func (r *InventoryRepositoryImpl) DecrementQty(ctx context.Context, id string, qty float64) error {
	return database.GetTx(ctx, r.db).Model(&entity.Inventory{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"qty_on_hand":   gorm.Expr("qty_on_hand - ?", qty),
			"qty_available": gorm.Expr("qty_available - ?", qty),
		}).Error
}

func (r *InventoryRepositoryImpl) ReserveQty(ctx context.Context, id string, qty float64) error {
	return database.GetTx(ctx, r.db).Model(&entity.Inventory{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"qty_reserved":  gorm.Expr("qty_reserved + ?", qty),
			"qty_available": gorm.Expr("qty_available - ?", qty),
		}).Error
}

func (r *InventoryRepositoryImpl) ReleaseQty(ctx context.Context, id string, qty float64) error {
	return database.GetTx(ctx, r.db).Model(&entity.Inventory{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"qty_reserved":  gorm.Expr("qty_reserved - ?", qty),
			"qty_available": gorm.Expr("qty_available + ?", qty),
		}).Error
}

func (r *InventoryRepositoryImpl) UpdateLastCount(ctx context.Context, id string, countedAt time.Time) error {
	return database.GetTx(ctx, r.db).Model(&entity.Inventory{}).Where("id = ?", id).
		Update("last_count_at", countedAt).Error
}

func (r *InventoryRepositoryImpl) Upsert(ctx context.Context, inventory *entity.Inventory) error {
	return database.GetTx(ctx, r.db).Save(inventory).Error
}

// Stock movement methods
func (r *InventoryRepositoryImpl) CreateMovement(ctx context.Context, movement *entity.StockMovement) error {
	return database.GetTx(ctx, r.db).Create(movement).Error
}

func (r *InventoryRepositoryImpl) ListMovements(ctx context.Context, filter domainRepo.StockMovementFilter) ([]entity.StockMovement, int64, error) {
	var movements []entity.StockMovement
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.StockMovement{}).Preload("Product")

	if filter.OutletID != "" {
		query = query.Where("outlet_id = ?", filter.OutletID)
	}
	if filter.ProductID != "" {
		query = query.Where("product_id = ?", filter.ProductID)
	}
	if filter.MovementType != "" {
		query = query.Where("movement_type = ?", filter.MovementType)
	}

	query.Count(&total)

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Order("created_at DESC").Find(&movements).Error
	return movements, total, err
}

func (r *InventoryRepositoryImpl) GetMovementByID(ctx context.Context, id string) (*entity.StockMovement, error) {
	var movement entity.StockMovement
	err := database.GetTx(ctx, r.db).Preload("Product").First(&movement, id).Error
	return &movement, err
}
