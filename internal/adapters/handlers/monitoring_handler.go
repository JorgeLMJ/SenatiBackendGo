package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// Configuramos el "Upgrader" que convierte una petición HTTP en un WebSocket
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// En desarrollo permitimos que cualquier origen se conecte.
	// (En producción, aquí validarías que solo tu app pueda conectarse).
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type MonitoringHandler struct{}

func NewMonitoringHandler() *MonitoringHandler {
	return &MonitoringHandler{}
}

// ConnectWs es la ruta donde las apps de los alumnos se quedarán "enganchadas"
func (h *MonitoringHandler) ConnectWs(c *gin.Context) {
	// 1. Transformamos la petición HTTP a WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		fmt.Println("Error al establecer WebSocket:", err)
		return
	}
	defer conn.Close() // Nos aseguramos de cerrar la conexión cuando el alumno salga

	// 2. Extraemos el ID del examen de la URL
	examID := c.Param("exam_id")
	fmt.Printf("🟢 ¡Nuevo dispositivo conectado al monitoreo del examen %s!\n", examID)

	// 3. Bucle infinito: Aquí el servidor se queda escuchando todo lo que hace el alumno
	for {
		// Leemos el mensaje enviado por la app del alumno
		messageType, p, err := conn.ReadMessage()
		if err != nil {
			fmt.Println("🔴 Alumno desconectado o error de red:", err)
			break // Rompemos el bucle si se corta la conexión
		}

		// Aquí imprimirías alertas como: {"evento": "blur", "alumno": "Juan"}
		fmt.Printf("🚨 Alerta recibida (Examen %s): %s\n", examID, string(p))

		// Opcional: Le devolvemos un mensaje a la app del alumno para confirmar recepción
		respuesta := []byte("Servidor: Alerta registrada")
		if err := conn.WriteMessage(messageType, respuesta); err != nil {
			fmt.Println("Error al responder por WebSocket:", err)
			break
		}
	}
}
