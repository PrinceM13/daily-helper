package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	startTime time.Time
	version   string
	env       string
}

func NewHealthHandler(version, env string) *HealthHandler {
	return &HealthHandler{
		startTime: time.Now(),
		version:   version,
		env:       env,
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string    `json:"status" example:"ok"`
	Version string    `json:"version" example:"1.0.0"`
	Uptime  string    `json:"uptime" example:"1h30m45s"`
	Env     string    `json:"env" example:"development"`
	Time    time.Time `json:"time"`
}

// HealthCheck godoc
// @Summary      Health check
// @Description  Check if the API is running and get service information
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Router       /health [get]
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	uptime := time.Since(h.startTime).String()
	c.JSON(http.StatusOK, HealthResponse{
		Status:  "ok",
		Version: h.version,
		Uptime:  uptime,
		Env:     h.env,
		Time:    time.Now().UTC(),
	})
}

func (h *HealthHandler) RegisterRoutes(r *gin.Engine) {
	r.GET("/health", h.HealthCheck)
}
