// internal/application/application.go
package application

import (
	"context"
	"database/sql"
	"errors"

	"loan-service/internal/handlers"
	"loan-service/internal/repositories"
	"loan-service/internal/services"
	"loan-service/pkg/adapters"
	"loan-service/pkg/config"
	"loan-service/pkg/database"
	"loan-service/pkg/logger"
	"loan-service/pkg/rabbitmq"
	"loan-service/pkg/redis"
)

type Application struct {
	// Core dependencies
	Config   *config.Config
	Logger   *logger.Logger
	DB       *sql.DB
	Redis     *redis.RedisClient
	RabbitMQ  *rabbitmq.RabbitMQClient
	Firestore *database.FirestoreAdapter

	// Repositories
	LoanRepo repositories.LoanRepositoryInterface

	// Adapters
	EmailAdapter   adapters.EmailAdapterInterface
	PaymentAdapter adapters.PaymentAdapterInterface
	FileAdapter    adapters.FileAdapterInterface

	// Services
	LoanService  services.LoanServiceInterface
	CronService  *services.CronService
	OrderService services.OrderServiceInterface

	// Handlers
	LoanHandler   *handlers.LoanHandler
	FileHandler   *handlers.FileHandler
	OrderHandler  *handlers.OrderHandler
	HealthHandler *handlers.HealthHandler
}

func NewApplication() *Application {
	return &Application{}
}

func (app *Application) WithConfig(cfg *config.Config) *Application {
	app.Config = cfg
	return app
}

func (app *Application) WithLogger(logger *logger.Logger) *Application {
	app.Logger = logger
	return app
}

func (app *Application) WithDatabase(db *sql.DB) *Application {
	app.DB = db
	return app
}

func (app *Application) WithRedis() *Application {
	redisClient, err := redis.NewConnection(app.Config.Redis, app.Logger)
	if err != nil {
		app.Logger.Error("Failed to initialize Redis", map[string]interface{}{
			"error": err.Error(),
		})
		// You might want to handle this error differently based on your requirements
		// For now, we'll just log the error and continue
	}
	app.Redis = redisClient
	return app
}

func (app *Application) WithRabbitMQ() *Application {
	rabbitmqClient, err := rabbitmq.NewConnection(app.Config.RabbitMQ, app.Logger)
	if err != nil {
		app.Logger.Error("Failed to initialize RabbitMQ", map[string]interface{}{
			"error": err.Error(),
		})
		// You might want to handle this error differently based on your requirements
		// For now, we'll just log the error and continue
	}
	app.RabbitMQ = rabbitmqClient
	return app
}

func (app *Application) WithFirestore() *Application {
	if app.Config.Firebase.ProjectID == "" {
		app.Logger.Info("Firebase ProjectID not set, skipping Firestore initialization", nil)
		return app
	}
	
	// Create a background context for the Firestore client
	ctx := context.Background()
	firestoreAdapter, err := database.NewFirestoreAdapter(
		ctx,
		app.Config.Firebase.ProjectID,
		app.Config.Firebase.CredentialsFile,
		app.Logger,
	)
	if err != nil {
		app.Logger.Error("Failed to initialize Firestore", map[string]interface{}{
			"error": err.Error(),
		})
	} else {
		app.Firestore = firestoreAdapter
	}
	return app
}

func (app *Application) WithRepositories() *Application {
	app.LoanRepo = repositories.NewLoanRepository(app.DB, app.Logger)
	return app
}

func (app *Application) WithAdapters() *Application {
	app.EmailAdapter = adapters.NewEmailAdapter(app.Config.Email, app.Logger)
	app.PaymentAdapter = adapters.NewPaymentAdapter(app.Config.Payment, app.Logger)
	app.FileAdapter = adapters.NewFileAdapter(app.Logger)
	return app
}

func (app *Application) WithServices() *Application {
	app.LoanService = services.NewLoanService(
		app.LoanRepo,
		app.PaymentAdapter,
		app.EmailAdapter,
		app.Logger,
		app.DB,
	)

	app.CronService = services.NewCronService(
		app.LoanRepo,
		app.EmailAdapter,
		app.Logger,
		app.DB,
		app.Config,
	)

	if app.Firestore != nil {
		app.OrderService = services.NewOrderService(app.Firestore, app.Logger)
	}

	return app
}

func (app *Application) WithHandlers() *Application {
	app.LoanHandler = handlers.NewLoanHandler(app.LoanService, app.Logger)
	app.FileHandler = handlers.NewFileHandler(app.Logger, app.FileAdapter)
	app.HealthHandler = handlers.NewHealthHandler(app.DB, app.Redis, app.Config)
	
	if app.OrderService != nil {
		app.OrderHandler = handlers.NewOrderHandler(app.OrderService, app.Logger)
	}
	
	return app
}

func (app *Application) Validate() error {
	if app.Config == nil {
		return errors.New("config not initialized")
	}
	if app.Logger == nil {
		return errors.New("logger not initialized")
	}
	if app.DB == nil {
		return errors.New("database not initialized")
	}
	if app.Redis == nil {
		return errors.New("redis not initialized")
	}
	if app.RabbitMQ == nil {
		return errors.New("rabbitmq not initialized")
	}

	return nil
}
