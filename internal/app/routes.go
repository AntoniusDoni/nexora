package app

import (
	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/delivery/http/middleware"
)

// setupAuthRoutes configures authentication routes
func (a *App) setupAuthRoutes(g *echo.Group) {
	auth := g.Group("/auth")

	auth.POST("/login", a.AuthHandler.Login)
	auth.POST("/refresh", a.AuthHandler.RefreshToken)
	auth.POST("/logout", a.AuthHandler.Logout, middleware.Auth(a.JWTService))
}

// setupUserRoutes configures user management routes
func (a *App) setupUserRoutes(g *echo.Group) {
	users := g.Group("/users")

	users.GET("", a.UserHandler.List)
	users.POST("", a.UserHandler.Create, middleware.RequirePermission("users", "create"))
	users.GET("/:id", a.UserHandler.Get)
	users.PUT("/:id", a.UserHandler.Update, middleware.RequirePermission("users", "update"))
	users.DELETE("/:id", a.UserHandler.Delete, middleware.RequirePermission("users", "delete"))
	users.POST("/:id/roles", a.UserHandler.AssignRole, middleware.RequirePermission("users", "assign_role"))
	users.DELETE("/:id/outlets/:outletId/role", a.UserHandler.RemoveRole, middleware.RequirePermission("users", "assign_role"))
}

// setupRoleRoutes configures role and permission routes
func (a *App) setupRoleRoutes(g *echo.Group) {
	roles := g.Group("/roles")

	roles.GET("", a.RoleHandler.List)
	roles.POST("", a.RoleHandler.Create, middleware.RequirePermission("roles", "create"))
	roles.GET("/:id", a.RoleHandler.Get)
	roles.PUT("/:id", a.RoleHandler.Update, middleware.RequirePermission("roles", "update"))
	roles.DELETE("/:id", a.RoleHandler.Delete, middleware.RequirePermission("roles", "delete"))
	roles.POST("/:id/permissions", a.RoleHandler.AssignPermissions, middleware.RequirePermission("roles", "update"))

	// Permissions
	g.GET("/permissions", a.RoleHandler.ListPermissions)
}

// setupProductRoutes configures product and category routes
func (a *App) setupProductRoutes(g *echo.Group) {
	// Categories
	categories := g.Group("/categories")
	categories.GET("", a.ProductHandler.ListCategories)
	categories.POST("", a.ProductHandler.CreateCategory, middleware.RequirePermission("products", "create"))
	categories.GET("/:id", a.ProductHandler.GetCategory)
	categories.PUT("/:id", a.ProductHandler.UpdateCategory, middleware.RequirePermission("products", "update"))
	categories.DELETE("/:id", a.ProductHandler.DeleteCategory, middleware.RequirePermission("products", "delete"))

	// Products
	products := g.Group("/products")
	products.GET("", a.ProductHandler.List)
	products.POST("", a.ProductHandler.Create, middleware.RequirePermission("products", "create"))
	products.GET("/:id", a.ProductHandler.Get)
	products.PUT("/:id", a.ProductHandler.Update, middleware.RequirePermission("products", "update"))
	products.DELETE("/:id", a.ProductHandler.Delete, middleware.RequirePermission("products", "delete"))

	// Variants
	products.POST("/:id/variants", a.ProductHandler.CreateVariant, middleware.RequirePermission("products", "create"))
	products.PUT("/:id/variants/:variantId", a.ProductHandler.UpdateVariant, middleware.RequirePermission("products", "update"))
	products.DELETE("/:id/variants/:variantId", a.ProductHandler.DeleteVariant, middleware.RequirePermission("products", "delete"))
}

// setupPurchaseRoutes configures purchase related routes
func (a *App) setupPurchaseRoutes(g *echo.Group) {
	// Suppliers
	suppliers := g.Group("/suppliers")
	suppliers.GET("", a.PurchaseHandler.ListSuppliers)
	suppliers.POST("", a.PurchaseHandler.CreateSupplier, middleware.RequirePermission("purchase", "create"))
	suppliers.GET("/:id", a.PurchaseHandler.GetSupplier)
	suppliers.PUT("/:id", a.PurchaseHandler.UpdateSupplier, middleware.RequirePermission("purchase", "update"))
	suppliers.DELETE("/:id", a.PurchaseHandler.DeleteSupplier, middleware.RequirePermission("purchase", "delete"))

	// Purchase Requests
	pr := g.Group("/purchase-requests")
	pr.GET("", a.PurchaseHandler.ListPurchaseRequests)
	pr.POST("", a.PurchaseHandler.CreatePurchaseRequest, middleware.RequirePermission("purchase", "create"))
	pr.GET("/:id", a.PurchaseHandler.GetPurchaseRequest)
	pr.PUT("/:id", a.PurchaseHandler.UpdatePurchaseRequest, middleware.RequirePermission("purchase", "update"))
	pr.POST("/:id/submit", a.PurchaseHandler.SubmitPurchaseRequest, middleware.RequirePermission("purchase", "create"))
	pr.POST("/:id/approve", a.PurchaseHandler.ApprovePurchaseRequest, middleware.RequirePermission("purchase", "approve"))
	pr.POST("/:id/reject", a.PurchaseHandler.RejectPurchaseRequest, middleware.RequirePermission("purchase", "approve"))
	pr.POST("/:id/convert-to-po", a.PurchaseHandler.ConvertPRtoPO, middleware.RequirePermission("purchase", "create"))

	// Purchase Orders
	po := g.Group("/purchase-orders")
	po.GET("", a.PurchaseHandler.ListPurchaseOrders)
	po.POST("", a.PurchaseHandler.CreatePurchaseOrder, middleware.RequirePermission("purchase", "create"))
	po.GET("/:id", a.PurchaseHandler.GetPurchaseOrder)
	po.PUT("/:id", a.PurchaseHandler.UpdatePurchaseOrder, middleware.RequirePermission("purchase", "update"))
	po.POST("/:id/approve", a.PurchaseHandler.ApprovePurchaseOrder, middleware.RequirePermission("purchase", "approve"))
	po.POST("/:id/send", a.PurchaseHandler.SendPurchaseOrder, middleware.RequirePermission("purchase", "update"))
	po.POST("/:id/cancel", a.PurchaseHandler.CancelPurchaseOrder, middleware.RequirePermission("purchase", "delete"))

	// Goods Receipts
	gr := g.Group("/goods-receipts")
	gr.GET("", a.PurchaseHandler.ListGoodsReceipts)
	gr.POST("", a.PurchaseHandler.CreateGoodsReceipt, middleware.RequirePermission("purchase", "create"))
	gr.GET("/:id", a.PurchaseHandler.GetGoodsReceipt)
	gr.PUT("/:id", a.PurchaseHandler.UpdateGoodsReceipt, middleware.RequirePermission("purchase", "update"))
	gr.POST("/:id/complete", a.PurchaseHandler.CompleteGoodsReceipt, middleware.RequirePermission("purchase", "update"))
}

// setupInventoryRoutes configures inventory management routes
func (a *App) setupInventoryRoutes(g *echo.Group) {
	inv := g.Group("/inventory")

	inv.GET("", a.InventoryHandler.List)
	inv.GET("/summary", a.InventoryHandler.GetSummary)
	inv.GET("/low-stock", a.InventoryHandler.GetLowStock)
	inv.POST("/adjust", a.InventoryHandler.Adjust, middleware.RequirePermission("inventory", "adjust"))
	inv.POST("/transfer", a.InventoryHandler.Transfer, middleware.RequirePermission("inventory", "transfer"))
	inv.POST("/count", a.InventoryHandler.StockCount, middleware.RequirePermission("inventory", "adjust"))

	// Stock Movements
	movements := g.Group("/stock-movements")
	movements.GET("", a.InventoryHandler.ListMovements)
	movements.GET("/:id", a.InventoryHandler.GetMovement)
}
