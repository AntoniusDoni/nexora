package app

import (
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/your-org/nexora/config"
	apphttp "github.com/your-org/nexora/internal/delivery/http"
	"github.com/your-org/nexora/internal/delivery/http/handler"
	appmiddleware "github.com/your-org/nexora/internal/delivery/http/middleware"
	"github.com/your-org/nexora/internal/infrastructure/cache"
	"github.com/your-org/nexora/internal/infrastructure/database"
	"github.com/your-org/nexora/internal/infrastructure/repository"
	"github.com/your-org/nexora/internal/pkg/jwt"
	"github.com/your-org/nexora/internal/usecase/auth"
	"github.com/your-org/nexora/internal/usecase/inventory"
	"github.com/your-org/nexora/internal/usecase/product"
	"github.com/your-org/nexora/internal/usecase/purchase"
	"github.com/your-org/nexora/internal/usecase/user"
)

// App holds all application dependencies
type App struct {
	Config *config.Config
	Logger *zap.Logger
	DB     *gorm.DB
	Redis  *cache.Redis
	TxMgr  *database.TransactionManager

	// Services
	JWTService jwt.Service

	// Handlers
	AuthHandler      *handler.AuthHandler
	UserHandler      *handler.UserHandler
	RoleHandler      *handler.RoleHandler
	ProductHandler   *handler.ProductHandler
	PurchaseHandler  *handler.PurchaseHandler
	InventoryHandler *handler.InventoryHandler
}

// New creates and initializes the application
func New(cfg *config.Config, log *zap.Logger) (*App, error) {
	app := &App{
		Config: cfg,
		Logger: log,
	}

	// Initialize infrastructure
	if err := app.initInfrastructure(); err != nil {
		return nil, err
	}

	// Initialize services
	app.initServices()

	// Initialize use cases and handlers
	app.initUseCasesAndHandlers()

	return app, nil
}

func (a *App) initInfrastructure() error {
	var err error

	// Database
	a.DB, err = database.NewDatabase(a.Config.Database, a.Logger)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	a.TxMgr = database.NewTransactionManager(a.DB)

	// Redis
	a.Redis, err = cache.NewRedis(a.Config.Redis, a.Logger)
	if err != nil {
		return fmt.Errorf("redis: %w", err)
	}

	return nil
}

func (a *App) initServices() {
	a.JWTService = jwt.NewService(jwt.Config{
		SecretKey:       a.Config.JWT.SecretKey,
		AccessTokenTTL:  a.Config.JWT.AccessTokenTTL,
		RefreshTokenTTL: a.Config.JWT.RefreshTokenTTL,
		Issuer:          a.Config.JWT.Issuer,
	})
}

func (a *App) initUseCasesAndHandlers() {
	// Repositories
	userRepo := repository.NewUserRepository(a.DB)
	roleRepo := repository.NewRoleRepository(a.DB)
	sessionRepo := repository.NewSessionRepository(a.DB)
	productRepo := repository.NewProductRepository(a.DB)
	categoryRepo := repository.NewCategoryRepository(a.DB)
	supplierRepo := repository.NewSupplierRepository(a.DB)
	prRepo := repository.NewPurchaseRequestRepository(a.DB)
	poRepo := repository.NewPurchaseOrderRepository(a.DB)
	grRepo := repository.NewGoodsReceiptRepository(a.DB)
	invRepo := repository.NewInventoryRepository(a.DB)

	// Use Cases
	authUC := auth.NewUseCase(userRepo, sessionRepo, roleRepo, a.JWTService, a.Redis)
	userUC := user.NewUseCase(userRepo, roleRepo, a.TxMgr)
	productUC := product.NewUseCase(productRepo, categoryRepo, a.TxMgr)
	purchaseUC := purchase.NewUseCase(supplierRepo, prRepo, poRepo, grRepo, invRepo, productRepo, a.TxMgr)
	inventoryUC := inventory.NewUseCase(invRepo, productRepo, a.TxMgr)

	// Handlers
	a.AuthHandler = handler.NewAuthHandler(authUC)
	a.UserHandler = handler.NewUserHandler(userUC)
	a.RoleHandler = handler.NewRoleHandler(userUC)
	a.ProductHandler = handler.NewProductHandler(productUC)
	a.PurchaseHandler = handler.NewPurchaseHandler(purchaseUC)
	a.InventoryHandler = handler.NewInventoryHandler(inventoryUC)
}

// SetupServer creates and configures the Echo server
func (a *App) SetupServer(version, buildTime, gitCommit string) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.Debug = a.Config.App.Debug
	e.HTTPErrorHandler = apphttp.CustomHTTPErrorHandler
	e.Validator = apphttp.NewValidator()

	// Middleware
	a.setupMiddleware(e)

	// Routes
	a.setupRoutes(e, version, buildTime, gitCommit)

	return e
}

func (a *App) setupMiddleware(e *echo.Echo) {
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "${time_rfc3339} | ${status} | ${latency_human} | ${remote_ip} | ${method} ${uri}\n",
	}))
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000", "http://localhost:5173", "*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))
}

func (a *App) setupRoutes(e *echo.Echo, version, buildTime, gitCommit string) {
	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"status":     "ok",
			"time":       time.Now().Format(time.RFC3339),
			"version":    version,
			"build_time": buildTime,
			"git_commit": gitCommit,
		})
	})

	// API v1
	v1 := e.Group("/v1")

	// Public routes
	a.setupAuthRoutes(v1)

	// Protected routes
	protected := v1.Group("")
	protected.Use(appmiddleware.Auth(a.JWTService))

	a.setupUserRoutes(protected)
	a.setupRoleRoutes(protected)
	a.setupProductRoutes(protected)
	a.setupPurchaseRoutes(protected)
	a.setupInventoryRoutes(protected)
}

// Close closes all connections
func (a *App) Close() error {
	var errs []error

	if a.Redis != nil {
		if err := a.Redis.Close(); err != nil {
			errs = append(errs, fmt.Errorf("redis: %w", err))
		}
	}

	if a.DB != nil {
		if err := database.CloseDatabase(a.DB); err != nil {
			errs = append(errs, fmt.Errorf("database: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("close errors: %v", errs)
	}

	return nil
}
