package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"company-knowledge-base/internal/api"
	"company-knowledge-base/internal/config"
	"company-knowledge-base/internal/repository/pgvector"
	"company-knowledge-base/internal/services/embedding"
	"company-knowledge-base/internal/services/generator"
	"company-knowledge-base/internal/services/parser"
	"company-knowledge-base/internal/services/retriever"
	"company-knowledge-base/internal/utils"
	"company-knowledge-base/pkg/glm"

	"github.com/jackc/pgx/v4/pgxpool"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化日志
	logger := config.SetupLogger(cfg.Environment)

	// 初始化GLM客户端
	glmClient := glm.NewClient(cfg.GLMAPIKey)

	// 配置数据库连接池
	dbConfig, err := pgxpool.ParseConfig(cfg.DatabaseURL)
	if err != nil {
		logger.Fatalf("Unable to parse database config: %v", err)
	}

	// 设置连接池参数
	dbConfig.MaxConns = int32(cfg.DBMaxConns)
	dbConfig.MinConns = int32(cfg.DBMinConns)
	dbConfig.MaxConnLifetime = cfg.DBMaxConnLifetime
	dbConfig.MaxConnIdleTime = cfg.DBMaxConnIdleTime
	dbConfig.HealthCheckPeriod = cfg.DBHealthCheckPeriod

	// 连接数据库
	dbPool, err := pgxpool.ConnectConfig(context.Background(), dbConfig)
	if err != nil {
		logger.Fatalf("Unable to connect to database: %v", err)
	}
	defer dbPool.Close()

	// 记录连接池配置
	logger.Printf("Database pool configured: MaxConns=%d, MinConns=%d, MaxConnLifetime=%v, MaxConnIdleTime=%v",
		cfg.DBMaxConns, cfg.DBMinConns, cfg.DBMaxConnLifetime, cfg.DBMaxConnIdleTime)

	// 运行数据库迁移
	if err := pgvector.RunMigrations(cfg.DatabaseURL); err != nil {
		logger.Fatalf("Failed to run migrations: %v", err)
	}

	// 初始化服务层
	documentRepo := pgvector.NewDocumentRepository(dbPool)
	embeddingService := embedding.NewGLMEmbeddingService(glmClient)
	parserService := parser.NewDocumentParserService(cfg.TikaServerURL)
	retrieverService := retriever.NewVectorRetrieverService(dbPool)
	generatorService := generator.NewGLMGeneratorService(glmClient)

	// 初始化API处理器
	apiHandler := api.NewHandler(
		documentRepo,
		embeddingService,
		*parserService,
		retrieverService,
		generatorService,
		logger,
	)

	// 设置路由
	router := api.SetupRouter(apiHandler)

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// 启动HTTP服务器
	server := &http.Server{
		Addr:         cfg.ServerAddress,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	// 启动连接池监控
	go func() {
		ticker := time.NewTicker(5 * time.Minute) // 每5分钟记录一次连接池状态
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				utils.LogConnectionPoolStats(dbPool)
			case <-quit:
				return
			}
		}
	}()

	go func() {
		logger.Printf("Starting server on %s", cfg.ServerAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	<-quit
	logger.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}

	logger.Println("Server exited")
}
