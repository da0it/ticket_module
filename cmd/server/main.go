// cmd/server/main.go
package main

import (
    "log"
    "os"
    
    "github.com/gin-gonic/gin"
    "ticket_module/internal/adapters"
    "ticket_module/internal/clients"
    "ticket_module/internal/database"
    "ticket_module/internal/handlers"
    "ticket_module/internal/services"
    "ticket_module/pkg/config"
)

func main() {
    // Загрузка конфигурации
    cfg := config.Load()
    
    // Подключение к БД
    db, err := database.NewDatabase(cfg.DatabaseURL)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer db.Close()
    log.Println("Connected to database")
    
    // Инициализация репозитория
    ticketRepo := database.NewTicketRepository(db)
    
    // Инициализация клиентов
    pythonClient := clients.NewPythonClient(cfg.PythonNERServiceURL)
    summarizer := services.NewClaudeSummarizer(cfg.AnthropicAPIKey)
    
    // Выбор адаптера тикет-системы
    var ticketAdapter adapters.TicketSystemAdapter
    switch cfg.TicketSystem {
    case "mock":
        ticketAdapter = adapters.NewMockAdapter()
        log.Println("Using Mock ticket adapter")
    default:
        ticketAdapter = adapters.NewMockAdapter()
        log.Printf("Unknown ticket system '%s', using Mock", cfg.TicketSystem)
    }
    
    // Инициализация сервиса
    ticketService := services.NewTicketCreatorService(
        pythonClient,
        summarizer,
        ticketAdapter,
        ticketRepo,
    )
    
    // Инициализация обработчиков
    ticketHandler := handlers.NewTicketHandler(ticketService)
    
    // Настройка роутера
    router := setupRouter(ticketHandler)
    
    // Запуск сервера
    addr := ":" + cfg.ServerPort
    log.Printf("Starting ticket service on %s", addr)
    if err := router.Run(addr); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}

func setupRouter(h *handlers.TicketHandler) *gin.Engine {
    // В production используй gin.SetMode(gin.ReleaseMode)
    if os.Getenv("GIN_MODE") == "" {
        gin.SetMode(gin.DebugMode)
    }
    
    router := gin.Default()
    
    // Middleware
    router.Use(gin.Recovery())
    router.Use(corsMiddleware())
    
    // Health check
    router.GET("/health", h.Health)
    
    // API routes
    api := router.Group("/api")
    {
        // Создание тикета
        api.POST("/tickets", h.CreateTicket)
        
        // Получение тикета
        api.GET("/tickets/:id", h.GetTicket)
        
        // Список тикетов
        api.GET("/tickets", h.ListTickets)
        
        // Обновление статуса
        api.PATCH("/tickets/:id/status", h.UpdateTicketStatus)
        
        // Статистика
        api.GET("/tickets/stats", h.GetStats)
    }
    
    return router
}

func corsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    }
}