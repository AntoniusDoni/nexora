package migrations

import (
	"github.com/your-org/nexora/internal/domain/entity"
	"gorm.io/gorm"
)

// Migrate runs all database migrations using GORM AutoMigrate
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		// RBAC
		&entity.Permission{},
		&entity.Role{},
		&entity.RolePermission{},

		// Organization
		&entity.Outlet{},

		// Users
		&entity.User{},
		&entity.UserRole{},
		&entity.UserOutlet{},
		&entity.UserSession{},

		// Products
		&entity.Category{},
		&entity.Product{},
		&entity.ProductVariant{},
		&entity.ProductImage{},

		// Suppliers
		&entity.Supplier{},

		// Purchase
		&entity.PurchaseRequest{},
		&entity.PurchaseRequestItem{},
		&entity.PurchaseOrder{},
		&entity.PurchaseOrderItem{},
		&entity.GoodsReceipt{},
		&entity.GoodsReceiptItem{},

		// Inventory
		&entity.Inventory{},
		&entity.StockMovement{},
	)
}

// MigrateDown drops all tables (use with caution!)
func MigrateDown(db *gorm.DB) error {
	return db.Migrator().DropTable(
		&entity.StockMovement{},
		&entity.Inventory{},
		&entity.GoodsReceiptItem{},
		&entity.GoodsReceipt{},
		&entity.PurchaseOrderItem{},
		&entity.PurchaseOrder{},
		&entity.PurchaseRequestItem{},
		&entity.PurchaseRequest{},
		&entity.Supplier{},
		&entity.ProductImage{},
		&entity.ProductVariant{},
		&entity.Product{},
		&entity.Category{},
		&entity.UserSession{},
		&entity.UserOutlet{},
		&entity.UserRole{},
		&entity.User{},
		&entity.Outlet{},
		&entity.RolePermission{},
		&entity.Role{},
		&entity.Permission{},
	)
}
