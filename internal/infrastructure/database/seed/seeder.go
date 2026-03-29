package seed

import (
	"fmt"

	"github.com/your-org/nexora/internal/domain/entity"
	"github.com/your-org/nexora/internal/pkg/hash"
	"gorm.io/gorm"
)

// Seeder handles database seeding
type Seeder struct {
	db *gorm.DB
}

// New creates a new Seeder
func New(db *gorm.DB) *Seeder {
	return &Seeder{db: db}
}

// SeedAll runs all seeders
func (s *Seeder) SeedAll() error {
	fmt.Println("🌱 Starting database seeding...")

	if err := s.SeedPermissions(); err != nil {
		return fmt.Errorf("seed permissions: %w", err)
	}

	if err := s.SeedRoles(); err != nil {
		return fmt.Errorf("seed roles: %w", err)
	}

	if err := s.SeedOutlets(); err != nil {
		return fmt.Errorf("seed outlets: %w", err)
	}

	if err := s.SeedUsers(); err != nil {
		return fmt.Errorf("seed users: %w", err)
	}

	if err := s.SeedCategories(); err != nil {
		return fmt.Errorf("seed categories: %w", err)
	}

	if err := s.SeedProducts(); err != nil {
		return fmt.Errorf("seed products: %w", err)
	}

	if err := s.SeedSuppliers(); err != nil {
		return fmt.Errorf("seed suppliers: %w", err)
	}

	fmt.Println("✅ Database seeding completed!")
	return nil
}

// SeedPermissions seeds all permissions
func (s *Seeder) SeedPermissions() error {
	fmt.Println("  → Seeding permissions...")

	permissions := []entity.Permission{
		// System
		{Module: "system", Resource: "*", Action: "*", Description: "Full system access"},

		// Users
		{Module: "user", Resource: "users", Action: "create", Description: "Create users"},
		{Module: "user", Resource: "users", Action: "read", Description: "View users"},
		{Module: "user", Resource: "users", Action: "update", Description: "Update users"},
		{Module: "user", Resource: "users", Action: "delete", Description: "Delete users"},
		{Module: "user", Resource: "users", Action: "assign_role", Description: "Assign roles to users"},

		// Roles
		{Module: "user", Resource: "roles", Action: "create", Description: "Create roles"},
		{Module: "user", Resource: "roles", Action: "read", Description: "View roles"},
		{Module: "user", Resource: "roles", Action: "update", Description: "Update roles"},
		{Module: "user", Resource: "roles", Action: "delete", Description: "Delete roles"},

		// Outlets
		{Module: "outlet", Resource: "outlets", Action: "create", Description: "Create outlets"},
		{Module: "outlet", Resource: "outlets", Action: "read", Description: "View outlets"},
		{Module: "outlet", Resource: "outlets", Action: "update", Description: "Update outlets"},
		{Module: "outlet", Resource: "outlets", Action: "delete", Description: "Delete outlets"},
		{Module: "outlet", Resource: "outlets", Action: "access_all", Description: "Access all outlets"},

		// Products
		{Module: "product", Resource: "products", Action: "create", Description: "Create products"},
		{Module: "product", Resource: "products", Action: "read", Description: "View products"},
		{Module: "product", Resource: "products", Action: "update", Description: "Update products"},
		{Module: "product", Resource: "products", Action: "delete", Description: "Delete products"},

		// Categories
		{Module: "product", Resource: "categories", Action: "create", Description: "Create categories"},
		{Module: "product", Resource: "categories", Action: "read", Description: "View categories"},
		{Module: "product", Resource: "categories", Action: "update", Description: "Update categories"},
		{Module: "product", Resource: "categories", Action: "delete", Description: "Delete categories"},

		// Inventory
		{Module: "inventory", Resource: "inventory", Action: "read", Description: "View inventory"},
		{Module: "inventory", Resource: "inventory", Action: "adjust", Description: "Adjust inventory"},
		{Module: "inventory", Resource: "inventory", Action: "transfer", Description: "Transfer stock"},

		// Purchase
		{Module: "purchase", Resource: "suppliers", Action: "create", Description: "Create suppliers"},
		{Module: "purchase", Resource: "suppliers", Action: "read", Description: "View suppliers"},
		{Module: "purchase", Resource: "suppliers", Action: "update", Description: "Update suppliers"},
		{Module: "purchase", Resource: "suppliers", Action: "delete", Description: "Delete suppliers"},

		{Module: "purchase", Resource: "purchase_requests", Action: "create", Description: "Create PR"},
		{Module: "purchase", Resource: "purchase_requests", Action: "read", Description: "View PR"},
		{Module: "purchase", Resource: "purchase_requests", Action: "approve", Description: "Approve PR"},

		{Module: "purchase", Resource: "purchase_orders", Action: "create", Description: "Create PO"},
		{Module: "purchase", Resource: "purchase_orders", Action: "read", Description: "View PO"},
		{Module: "purchase", Resource: "purchase_orders", Action: "approve", Description: "Approve PO"},

		{Module: "purchase", Resource: "goods_receipts", Action: "create", Description: "Create GR"},
		{Module: "purchase", Resource: "goods_receipts", Action: "read", Description: "View GR"},

		// POS
		{Module: "pos", Resource: "pos", Action: "access", Description: "Access POS"},
		{Module: "pos", Resource: "sales", Action: "create", Description: "Create sales"},
		{Module: "pos", Resource: "sales", Action: "read", Description: "View sales"},
		{Module: "pos", Resource: "sales", Action: "void", Description: "Void sales"},

		// Customers
		{Module: "pos", Resource: "customers", Action: "create", Description: "Create customers"},
		{Module: "pos", Resource: "customers", Action: "read", Description: "View customers"},
		{Module: "pos", Resource: "customers", Action: "update", Description: "Update customers"},

		// Finance
		{Module: "finance", Resource: "finance", Action: "read", Description: "View finance"},
		{Module: "finance", Resource: "expenses", Action: "create", Description: "Create expenses"},
		{Module: "finance", Resource: "expenses", Action: "read", Description: "View expenses"},
		{Module: "finance", Resource: "expenses", Action: "approve", Description: "Approve expenses"},

		// Reports
		{Module: "reports", Resource: "reports", Action: "read", Description: "View reports"},
		{Module: "reports", Resource: "reports", Action: "export", Description: "Export reports"},
	}

	return s.db.CreateInBatches(&permissions, 100).Error
}

// SeedRoles seeds all roles with permissions
func (s *Seeder) SeedRoles() error {
	fmt.Println("  → Seeding roles...")

	roles := []entity.Role{
		{Name: entity.RoleSuperAdmin, Description: "Super Administrator", Level: entity.LevelSuperAdmin, IsSystem: true, IsActive: true},
		{Name: entity.RoleAdmin, Description: "Administrator", Level: entity.LevelAdmin, IsSystem: true, IsActive: true},
		{Name: entity.RoleManager, Description: "Store Manager", Level: entity.LevelManager, IsSystem: true, IsActive: true},
		{Name: entity.RoleSupervisor, Description: "Store Supervisor", Level: entity.LevelSupervisor, IsSystem: true, IsActive: true},
		{Name: entity.RoleCashier, Description: "Cashier", Level: entity.LevelCashier, IsSystem: true, IsActive: true},
		{Name: entity.RoleInventoryStaff, Description: "Inventory Staff", Level: entity.LevelInventoryStaff, IsSystem: true, IsActive: true},
		{Name: entity.RoleAccountant, Description: "Accountant", Level: entity.LevelAccountant, IsSystem: true, IsActive: true},
		{Name: entity.RolePurchasing, Description: "Purchasing Staff", Level: entity.LevelPurchasing, IsSystem: true, IsActive: true},
	}

	for i := range roles {
		if err := s.db.Create(&roles[i]).Error; err != nil {
			return err
		}
	}

	// Assign all permissions to super_admin
	var superAdminRole entity.Role
	s.db.Where("name = ?", entity.RoleSuperAdmin).First(&superAdminRole)

	var allPerms []entity.Permission
	s.db.Find(&allPerms)

	return s.db.Model(&superAdminRole).Association("Permissions").Append(allPerms)
}

// SeedOutlets seeds default outlets
func (s *Seeder) SeedOutlets() error {
	fmt.Println("  → Seeding outlets...")

	outlets := []entity.Outlet{
		{Code: "HQ", Name: "Headquarters", Address: "Jl. Sudirman No. 1, Jakarta", Phone: "021-5551234", Email: "hq@nexora.com", IsActive: true},
		{Code: "STORE-001", Name: "Main Store", Address: "Jl. Gatot Subroto No. 10, Jakarta", Phone: "021-5555678", Email: "store1@nexora.com", IsActive: true},
	}

	return s.db.Create(&outlets).Error
}

// SeedUsers seeds default users
func (s *Seeder) SeedUsers() error {
	fmt.Println("  → Seeding users...")

	// Get roles
	var superAdminRole, adminRole, cashierRole entity.Role
	s.db.Where("name = ?", entity.RoleSuperAdmin).First(&superAdminRole)
	s.db.Where("name = ?", entity.RoleAdmin).First(&adminRole)
	s.db.Where("name = ?", entity.RoleCashier).First(&cashierRole)

	// Get outlets
	var hqOutlet, storeOutlet entity.Outlet
	s.db.Where("code = ?", "HQ").First(&hqOutlet)
	s.db.Where("code = ?", "STORE-001").First(&storeOutlet)

	// Default password: password123
	passwordHash, err := hash.HashPassword("password123")
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	users := []struct {
		User     entity.User
		RoleID   string
		OutletID string
	}{
		{
			User:     entity.User{FullName: "Super Admin", Email: "superadmin@nexora.com", Phone: "081234567890", PasswordHash: passwordHash, Status: entity.UserStatusActive, IsEmailVerified: true},
			RoleID:   superAdminRole.ID,
			OutletID: hqOutlet.ID,
		},
		{
			User:     entity.User{FullName: "Admin User", Email: "admin@nexora.com", Phone: "081234567891", PasswordHash: passwordHash, Status: entity.UserStatusActive, IsEmailVerified: true},
			RoleID:   adminRole.ID,
			OutletID: hqOutlet.ID,
		},
		{
			User:     entity.User{FullName: "Cashier User", Email: "cashier@nexora.com", Phone: "081234567892", PasswordHash: passwordHash, Status: entity.UserStatusActive, IsEmailVerified: true},
			RoleID:   cashierRole.ID,
			OutletID: storeOutlet.ID,
		},
	}

	for _, u := range users {
		if err := s.db.Create(&u.User).Error; err != nil {
			return err
		}

		// Assign role
		userRole := entity.UserRole{
			UserID:   u.User.ID,
			RoleID:   u.RoleID,
			OutletID: u.OutletID,
		}
		if err := s.db.Create(&userRole).Error; err != nil {
			return err
		}

		// Assign outlet
		userOutlet := entity.UserOutlet{
			UserID:    u.User.ID,
			OutletID:  u.OutletID,
			IsPrimary: true,
		}
		if err := s.db.Create(&userOutlet).Error; err != nil {
			return err
		}
	}

	return nil
}

// SeedCategories seeds product categories
func (s *Seeder) SeedCategories() error {
	fmt.Println("  → Seeding categories...")

	categories := []entity.Category{
		{Name: "Food & Beverages", Slug: "food-beverages", SortOrder: 1, IsActive: true},
		{Name: "Electronics", Slug: "electronics", SortOrder: 2, IsActive: true},
		{Name: "Fashion", Slug: "fashion", SortOrder: 3, IsActive: true},
	}

	if err := s.db.Create(&categories).Error; err != nil {
		return err
	}

	// Create subcategories
	var foodCat entity.Category
	s.db.Where("slug = ?", "food-beverages").First(&foodCat)

	subCategories := []entity.Category{
		{ParentID: &foodCat.ID, Name: "Snacks", Slug: "snacks", SortOrder: 1, IsActive: true},
		{ParentID: &foodCat.ID, Name: "Beverages", Slug: "beverages", SortOrder: 2, IsActive: true},
	}

	return s.db.Create(&subCategories).Error
}

// SeedProducts seeds sample products
func (s *Seeder) SeedProducts() error {
	fmt.Println("  → Seeding products...")

	var snacksCat, beveragesCat entity.Category
	s.db.Where("slug = ?", "snacks").First(&snacksCat)
	s.db.Where("slug = ?", "beverages").First(&beveragesCat)

	products := []entity.Product{
		{CategoryID: &snacksCat.ID, SKU: "SNK-001", Barcode: "8991234567001", Name: "Potato Chips Original", BasePrice: 15000, CostPrice: 10000, Unit: "pcs", TrackInventory: true, IsActive: true},
		{CategoryID: &snacksCat.ID, SKU: "SNK-002", Barcode: "8991234567002", Name: "Chocolate Bar", BasePrice: 12000, CostPrice: 8000, Unit: "pcs", TrackInventory: true, IsActive: true},
		{CategoryID: &beveragesCat.ID, SKU: "BEV-001", Barcode: "8991234567003", Name: "Mineral Water 600ml", BasePrice: 5000, CostPrice: 2500, Unit: "pcs", TrackInventory: true, IsActive: true},
	}

	return s.db.Create(&products).Error
}

// SeedSuppliers seeds sample suppliers
func (s *Seeder) SeedSuppliers() error {
	fmt.Println("  → Seeding suppliers...")

	suppliers := []entity.Supplier{
		{Code: "SUP-001", Name: "PT Distribusi Makanan Indonesia", Phone: "021-7771234", Email: "info@dmi.co.id", Address: "Jl. Industri No. 5, Jakarta", ContactPerson: "Budi Santoso", PaymentTerms: "NET30", PaymentDays: 30, IsActive: true},
		{Code: "SUP-002", Name: "CV Minuman Segar", Phone: "021-7775678", Email: "sales@minumansegar.com", Address: "Jl. Raya Bogor No. 100, Bogor", ContactPerson: "Siti Rahayu", PaymentTerms: "NET14", PaymentDays: 14, IsActive: true},
	}

	return s.db.Create(&suppliers).Error
}
