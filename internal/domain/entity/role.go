package entity

import (
	"time"
)

// Role represents a role in the RBAC system
type Role struct {
	IDField
	Name        string `json:"name" gorm:"size:50;uniqueIndex;not null"`
	Description string `json:"description,omitempty" gorm:"size:200"`
	Level       int    `json:"level" gorm:"default:0"`
	IsSystem    bool   `json:"is_system" gorm:"default:false"`
	IsActive    bool   `json:"is_active" gorm:"default:true"`
	TimestampFields

	// Relations
	Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:role_permissions;"`
}

// Permission represents a permission that can be granted to roles
type Permission struct {
	IDField
	Module      string    `json:"module" gorm:"size:50;not null"`
	Resource    string    `json:"resource" gorm:"size:50;not null"`
	Action      string    `json:"action" gorm:"size:30;not null"`
	Description string    `json:"description,omitempty" gorm:"size:200"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
}

// RolePermission represents the many-to-many relationship
type RolePermission struct {
	IDField
	RoleID       string    `json:"role_id" gorm:"type:uuid;not null"`
	PermissionID string    `json:"permission_id" gorm:"type:uuid;not null"`
	GrantedAt    time.Time `json:"granted_at" gorm:"autoCreateTime"`
	GrantedBy    *string   `json:"granted_by,omitempty" gorm:"type:uuid"`
}

// System roles
const (
	RoleSuperAdmin     = "super_admin"
	RoleAdmin          = "admin"
	RoleManager        = "manager"
	RoleSupervisor     = "supervisor"
	RoleCashier        = "cashier"
	RoleInventoryStaff = "inventory_staff"
	RoleAccountant     = "accountant"
	RolePurchasing     = "purchasing"
)

// Role levels (higher = more access)
const (
	LevelSuperAdmin     = 100
	LevelAdmin          = 90
	LevelManager        = 70
	LevelSupervisor     = 60
	LevelAccountant     = 50
	LevelPurchasing     = 50
	LevelInventoryStaff = 40
	LevelCashier        = 30
)

// Permission modules
const (
	ModulePOS       = "pos"
	ModuleInventory = "inventory"
	ModuleFinance   = "finance"
	ModulePurchase  = "purchase"
	ModuleProduct   = "product"
	ModuleReports   = "reports"
	ModuleUser      = "user"
	ModuleOutlet    = "outlet"
	ModuleSystem    = "system"
)

// Permission actions
const (
	ActionCreate  = "create"
	ActionRead    = "read"
	ActionUpdate  = "update"
	ActionDelete  = "delete"
	ActionApprove = "approve"
	ActionVoid    = "void"
	ActionExport  = "export"
	ActionImport  = "import"
	ActionAll     = "*"
)

// Menu items for FE
const (
	MenuDashboard       = "dashboard"
	MenuPOS             = "pos"
	MenuProducts        = "products"
	MenuCategories      = "categories"
	MenuInventory       = "inventory"
	MenuStockMovements  = "stock_movements"
	MenuStockTransfer   = "stock_transfer"
	MenuStockAdjustment = "stock_adjustment"
	MenuPurchaseRequest = "purchase_request"
	MenuPurchaseOrder   = "purchase_order"
	MenuGoodsReceipt    = "goods_receipt"
	MenuSuppliers       = "suppliers"
	MenuSales           = "sales"
	MenuSalesReport     = "sales_report"
	MenuCustomers       = "customers"
	MenuFinance         = "finance"
	MenuExpenses        = "expenses"
	MenuCashManagement  = "cash_management"
	MenuUsers           = "users"
	MenuRoles           = "roles"
	MenuOutlets         = "outlets"
	MenuSettings        = "settings"
	MenuReports         = "reports"
)

// RoleMenuMapping defines which menus each role can access
var RoleMenuMapping = map[string][]string{
	RoleSuperAdmin: {
		MenuDashboard, MenuPOS, MenuProducts, MenuCategories, MenuInventory,
		MenuStockMovements, MenuStockTransfer, MenuStockAdjustment,
		MenuPurchaseRequest, MenuPurchaseOrder, MenuGoodsReceipt, MenuSuppliers,
		MenuSales, MenuSalesReport, MenuCustomers, MenuFinance, MenuExpenses,
		MenuCashManagement, MenuUsers, MenuRoles, MenuOutlets, MenuSettings, MenuReports,
	},
	RoleAdmin: {
		MenuDashboard, MenuPOS, MenuProducts, MenuCategories, MenuInventory,
		MenuStockMovements, MenuStockTransfer, MenuStockAdjustment,
		MenuPurchaseRequest, MenuPurchaseOrder, MenuGoodsReceipt, MenuSuppliers,
		MenuSales, MenuSalesReport, MenuCustomers, MenuFinance, MenuExpenses,
		MenuCashManagement, MenuUsers, MenuSettings, MenuReports,
	},
	RoleManager: {
		MenuDashboard, MenuPOS, MenuProducts, MenuCategories, MenuInventory,
		MenuStockMovements, MenuStockTransfer,
		MenuPurchaseRequest, MenuPurchaseOrder, MenuGoodsReceipt, MenuSuppliers,
		MenuSales, MenuSalesReport, MenuCustomers, MenuReports,
	},
	RoleSupervisor: {
		MenuDashboard, MenuPOS, MenuProducts, MenuInventory, MenuStockMovements,
		MenuSales, MenuSalesReport, MenuCustomers, MenuReports,
	},
	RoleCashier: {
		MenuDashboard, MenuPOS, MenuCustomers,
	},
	RoleInventoryStaff: {
		MenuDashboard, MenuProducts, MenuInventory, MenuStockMovements,
		MenuStockTransfer, MenuStockAdjustment, MenuGoodsReceipt,
	},
	RoleAccountant: {
		MenuDashboard, MenuFinance, MenuExpenses, MenuCashManagement,
		MenuSalesReport, MenuReports,
	},
	RolePurchasing: {
		MenuDashboard, MenuProducts, MenuSuppliers, MenuPurchaseRequest,
		MenuPurchaseOrder, MenuGoodsReceipt, MenuInventory,
	},
}

// PermissionKey returns a unique key for the permission
func (p *Permission) PermissionKey() string {
	return p.Module + ":" + p.Resource + ":" + p.Action
}

// HasPermission checks if the role has a specific permission
func (r *Role) HasPermission(module, resource, action string) bool {
	for _, p := range r.Permissions {
		// Check for wildcard permissions (super_admin)
		if p.Resource == "*" && p.Action == "*" {
			return true
		}
		// Check specific permission
		if p.Resource == resource && (p.Action == action || p.Action == "*") {
			if module == "" || p.Module == module {
				return true
			}
		}
	}
	return false
}

// CanManage checks if this role can manage (assign) another role based on level
func (r *Role) CanManage(other *Role) bool {
	return r.Level > other.Level
}

// GetAllowedMenus returns the list of menus this role can access
func (r *Role) GetAllowedMenus() []string {
	if menus, ok := RoleMenuMapping[r.Name]; ok {
		return menus
	}
	// Default: only dashboard
	return []string{MenuDashboard}
}

// IsSuperAdmin checks if role is super admin
func (r *Role) IsSuperAdmin() bool {
	return r.Name == RoleSuperAdmin
}

// CanAccessPOS checks if role can access POS module
func (r *Role) CanAccessPOS() bool {
	menus := r.GetAllowedMenus()
	for _, m := range menus {
		if m == MenuPOS {
			return true
		}
	}
	return false
}

// CanAccessBackoffice checks if role can access backoffice (more than just POS)
func (r *Role) CanAccessBackoffice() bool {
	menus := r.GetAllowedMenus()
	return len(menus) > 2 // More than just dashboard + pos
}
