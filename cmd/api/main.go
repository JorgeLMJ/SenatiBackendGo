package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"examSenati/internal/adapters/handlers"
	"examSenati/internal/adapters/middleware"
	"examSenati/internal/adapters/repositories"
	"examSenati/internal/core/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// ==========================================
	// 1. CONFIGURACIÓN DE MONGODB
	// ==========================================
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Fatal("Error al conectar a MongoDB: ", err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("No se pudo hacer ping a MongoDB. ¿Está el servicio activo?: ", err)
	}
	fmt.Println("🟢 ¡Conectado a MongoDB exitosamente!")

	db := client.Database("exam_proctoring_db")

	// ==========================================
	// 2. INYECCIÓN DE DEPENDENCIAS
	// ==========================================
	userRepo := repositories.NewMongoUserRepository(db)
	questionRepo := repositories.NewMongoQuestionRepository(db)
	logRepo := repositories.NewMongoLogRepository(db)

	authService := services.NewAuthService(userRepo)
	questionService := services.NewQuestionService(questionRepo)
	logService := services.NewLogService(logRepo)

	authHandler := handlers.NewAuthHandler(authService)
	questionHandler := handlers.NewQuestionHandler(questionService)
	monitoringHandler := handlers.NewMonitoringHandler()
	logHandler := handlers.NewLogHandler(logService)

	// ==========================================
	// 3. CONFIGURACIÓN DE GIN CON CORS
	// ==========================================
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Grupo principal de la API
	api := r.Group("/api/v1")
	{
		// --- RUTAS PÚBLICAS ---
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)
		api.GET("/ws/monitoring/:exam_id", monitoringHandler.ConnectWs)

		// (La ruta /report-activity ya NO está aquí)

		// --- RUTAS PROTEGIDAS (Requieren Token JWT) ---
		protegidas := api.Group("/")
		protegidas.Use(middleware.RequireAuth())
		{
			protegidas.POST("/questions", questionHandler.CreateQuestion)
			protegidas.GET("/exams/:exam_id/questions", questionHandler.GetQuestions)

			// <--- ¡AQUÍ ESTÁ EL CAMBIO! --->
			// Ahora la ruta está protegida. Go verificará el token y sabrá qué alumno hizo trampa.
			protegidas.POST("/report-activity", logHandler.ReportActivity)
		}
	}

	// ==========================================
	// 4. LEVANTAR EL SERVIDOR
	// ==========================================
	fmt.Println("🚀 Servidor con CORS habilitado corriendo en el puerto 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Error al iniciar el servidor Gin: ", err)
	}
}
