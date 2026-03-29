package http

import (
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"

	"github.com/your-org/nexora/internal/delivery/http/handler"
	"github.com/your-org/nexora/internal/delivery/http/middleware"
	"github.com/your-org/nexora/internal/pkg/jwt"
)

// RouterConfig holds all handler dependencies for routing
type RouterConfig struct {
	AuthHandler      *handler.AuthHandler
	UserHandler      *handler.UserHandler
	RoleHandler      *handler.RoleHandler
	ProductHandler   *handler.ProductHandler
	PurchaseHandler  *handler.PurchaseHandler
	InventoryHandler *handler.InventoryHandler
	JWTService       jwt.Service
}

// SetupRouter configures all routes for the Echo instance
func SetupRouter(e *echo.Echo, cfg RouterConfig) {
	// Custom error handler
	e.HTTPErrorHandler = CustomHTTPErrorHandler

	// Custom validator
	e.Validator = NewValidator()

	// Global middleware
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.RequestID())
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.CORS())

	// API v1
	v1 := e.Group("/v1")

	// Public routes
	setupAuthRoutes(v1, cfg.AuthHandler)

	// Protected routes
	protected := v1.Group("")
	protected.Use(middleware.Auth(cfg.JWTService))

	// Setup protected routes
	setupUserRoutes(protected, cfg.UserHandler)
	setupRoleRoutes(protected, cfg.RoleHandler)
	setupProductRoutes(protected, cfg.ProductHandler)
	setupPurchaseRoutes(protected, cfg.PurchaseHandler)
	setupInventoryRoutes(protected, cfg.InventoryHandler)
}

func setupAuthRoutes(g *echo.Group, h *handler.AuthHandler) {
	if h == nil {
		return
	}
	auth := g.Group("/auth")
	auth.POST("/login", h.Login)
	auth.POST("/refresh", h.RefreshToken)
	auth.POST("/logout", h.Logout)
}

func setupUserRoutes(g *echo.Group, h *handler.UserHandler) {
	if h == nil {
		return
	}
	users := g.Group("/users")
	users.GET("", h.List)
	users.POST("", h.Create, middleware.RequirePermission("users", "create"))
	users.GET("/:id", h.Get)
	users.PUT("/:id", h.Update, middleware.RequirePermission("users", "update"))
	users.DELETE("/:id", h.Delete, middleware.RequirePermission("users", "delete"))
	users.POST("/:id/roles", h.AssignRole, middleware.RequirePermission("users", "assign_role"))
	users.DELETE("/:id/roles/:roleId", h.RemoveRole, middleware.RequirePermission("users", "assign_role"))
}

func setupRoleRoutes(g *echo.Group, h *handler.RoleHandler) {
	if h == nil {
		return
	}
	roles := g.Group("/roles")
	roles.GET("", h.List)
	roles.POST("", h.Create, middleware.RequirePermission("roles", "create"))
	roles.GET("/:id", h.Get)
	roles.PUT("/:id", h.Update, middleware.RequirePermission("roles", "update"))
	roles.DELETE("/:id", h.Delete, middleware.RequirePermission("roles", "delete"))
	roles.POST("/:id/permissions", h.AssignPermissions, middleware.RequirePermission("roles", "update"))

	// Permissions
	permissions := g.Group("/permissions")
	permissions.GET("", h.ListPermissions)
}

func setupProductRoutes(g *echo.Group, h *handler.ProductHandler) {
	if h == nil {
		return
	}
	// Categories
	categories := g.Group("/categories")
	categories.GET("", h.ListCategories)
	categories.POST("", h.CreateCategory, middleware.RequirePermission("products", "create"))
	categories.GET("/:id", h.GetCategory)
	categories.PUT("/:id", h.UpdateCategory, middleware.RequirePermission("products", "update"))
	categories.DELETE("/:id", h.DeleteCategory, middleware.RequirePermission("products", "delete"))

	// Products
	products := g.Group("/products")
	products.GET("", h.List)
	products.POST("", h.Create, middleware.RequirePermission("products", "create"))
	products.GET("/:id", h.Get)
	products.PUT("/:id", h.Update, middleware.RequirePermission("products", "update"))
	products.DELETE("/:id", h.Delete, middleware.RequirePermission("products", "delete"))

	// Variants
	products.POST("/:id/variants", h.CreateVariant, middleware.RequirePermission("products", "create"))
	products.PUT("/:id/variants/:variantId", h.UpdateVariant, middleware.RequirePermission("products", "update"))
	products.DELETE("/:id/variants/:variantId", h.DeleteVariant, middleware.RequirePermission("products", "delete"))
}

func setupPurchaseRoutes(g *echo.Group, h *handler.PurchaseHandler) {
	if h == nil {
		return
	}
	// Suppliers
	suppliers := g.Group("/suppliers")
	suppliers.GET("", h.ListSuppliers)
	suppliers.POST("", h.CreateSupplier, middleware.RequirePermission("purchase", "create"))
	suppliers.GET("/:id", h.GetSupplier)
	suppliers.PUT("/:id", h.UpdateSupplier, middleware.RequirePermission("purchase", "update"))
	suppliers.DELETE("/:id", h.DeleteSupplier, middleware.RequirePermission("purchase", "delete"))

	// Purchase Requests
	pr := g.Group("/purchase-requests")
	pr.GET("", h.ListPurchaseRequests)
	pr.POST("", h.CreatePurchaseRequest, middleware.RequirePermission("purchase", "create"))
	pr.GET("/:id", h.GetPurchaseRequest)
	pr.PUT("/:id", h.UpdatePurchaseRequest, middleware.RequirePermission("purchase", "update"))
	pr.POST("/:id/submit", h.SubmitPurchaseRequest, middleware.RequirePermission("purchase", "create"))
	pr.POST("/:id/approve", h.ApprovePurchaseRequest, middleware.RequirePermission("purchase", "approve"))
	pr.POST("/:id/reject", h.RejectPurchaseRequest, middleware.RequirePermission("purchase", "approve"))
	pr.POST("/:id/convert-to-po", h.ConvertPRtoPO, middleware.RequirePermission("purchase", "create"))

	// Purchase Orders
	po := g.Group("/purchase-orders")
	po.GET("", h.ListPurchaseOrders)
	po.POST("", h.CreatePurchaseOrder, middleware.RequirePermission("purchase", "create"))
	po.GET("/:id", h.GetPurchaseOrder)
	po.PUT("/:id", h.UpdatePurchaseOrder, middleware.RequirePermission("purchase", "update"))
	po.POST("/:id/approve", h.ApprovePurchaseOrder, middleware.RequirePermission("purchase", "approve"))
	po.POST("/:id/send", h.SendPurchaseOrder, middleware.RequirePermission("purchase", "update"))
	po.POST("/:id/cancel", h.CancelPurchaseOrder, middleware.RequirePermission("purchase", "delete"))

	// Goods Receipts
	gr := g.Group("/goods-receipts")
	gr.GET("", h.ListGoodsReceipts)
	gr.POST("", h.CreateGoodsReceipt, middleware.RequirePermission("purchase", "create"))
	gr.GET("/:id", h.GetGoodsReceipt)
	gr.PUT("/:id", h.UpdateGoodsReceipt, middleware.RequirePermission("purchase", "update"))
	gr.POST("/:id/complete", h.CompleteGoodsReceipt, middleware.RequirePermission("purchase", "update"))
}

func setupInventoryRoutes(g *echo.Group, h *handler.InventoryHandler) {
	if h == nil {
		return
	}
	inventory := g.Group("/inventory")
	inventory.GET("", h.List)
	inventory.GET("/summary", h.GetSummary)
	inventory.GET("/low-stock", h.GetLowStock)
	inventory.POST("/adjust", h.Adjust, middleware.RequirePermission("inventory", "adjust"))
	inventory.POST("/transfer", h.Transfer, middleware.RequirePermission("inventory", "transfer"))
	inventory.POST("/count", h.StockCount, middleware.RequirePermission("inventory", "adjust"))

	// Stock Movements
	movements := g.Group("/stock-movements")
	movements.GET("", h.ListMovements)
	movements.GET("/:id", h.GetMovement)
}
