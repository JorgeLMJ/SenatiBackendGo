package handlers

import (
	"examSenati/internal/core/domain"
	"examSenati/internal/core/ports"
	"github.com/gin-gonic/gin"
	"net/http"
	"time"
)

type LogHandler struct {
	logService ports.LogService
}

func NewLogHandler(logService ports.LogService) *LogHandler {
	return &LogHandler{logService: logService}
}

func (h *LogHandler) ReportActivity(c *gin.Context) {
	var activity domain.ActivityLog

	// Solo leemos el "event"
	if err := c.ShouldBindJSON(&activity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Datos inválidos"})
		return
	}

	// 1. EXTRAER EL USUARIO DEL TOKEN (¡Para saber quién fue!)
	userID, existe := c.Get("userID")
	if !existe {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "No autorizado"})
		return
	}
	activity.UserID = userID.(string)

	// 2. PONER LA HORA EXACTA DEL SERVIDOR (No se puede falsificar)
	activity.Timestamp = time.Now()

	// 3. GUARDAR EN MONGODB
	if err := h.logService.SaveActivity(c.Request.Context(), &activity); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al guardar"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"mensaje": "Registrado correctamente"})
}
