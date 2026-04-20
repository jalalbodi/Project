package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"secscan/backend/internal/scanner"
	pdfutil "secscan/backend/internal/utils/pdf"
)

type Handler struct {
	service *scanner.Service
	logger  *slog.Logger
}

func NewRouter(service *scanner.Service, logger *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery(), requestLogger(logger), corsMiddleware())

	handler := &Handler{
		service: service,
		logger:  logger,
	}

	router.GET("/health", handler.health)

	api := router.Group("/api")
	{
		api.POST("/scan", handler.startScan)
		api.GET("/scan/:id", handler.getScan)
		api.GET("/scan/:id/stream", handler.streamScan)
		api.GET("/scan/:id/report.pdf", handler.downloadPDF)
	}

	return router
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"service":   "secscan-backend",
		"timestamp": time.Now().UTC(),
	})
}

type startScanRequest struct {
	URL string `json:"url"`
}

func (h *Handler) startScan(c *gin.Context) {
	var req startScanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if strings.TrimSpace(req.URL) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
		return
	}

	id, err := h.service.StartScan(c.Request.Context(), req.URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"scan_id": id,
		"status":  scanner.StatusQueued,
		"url":     req.URL,
	})
}

func (h *Handler) getScan(c *gin.Context) {
	report, err := h.service.Get(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, report)
}

func (h *Handler) streamScan(c *gin.Context) {
	report, err := h.service.Get(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	updates, unsubscribe, err := h.service.Subscribe(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	defer unsubscribe()

	writer := c.Writer
	writer.Header().Set("Content-Type", "text/event-stream")
	writer.Header().Set("Cache-Control", "no-cache")
	writer.Header().Set("Connection", "keep-alive")
	writer.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := writer.(http.Flusher)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "streaming not supported"})
		return
	}

	initial := scanner.ScanUpdate{
		Type:      "snapshot",
		ScanID:    report.ID,
		Status:    report.Status,
		Message:   "current scan snapshot",
		Progress:  report.Progress,
		Timestamp: time.Now().UTC(),
		Report:    &report,
	}

	writeSSE(writer, "snapshot", initial)
	flusher.Flush()

	if report.Status == scanner.StatusCompleted || report.Status == scanner.StatusFailed {
		return
	}

	pingTicker := time.NewTicker(15 * time.Second)
	defer pingTicker.Stop()

	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-pingTicker.C:
			writeSSE(writer, "ping", gin.H{"timestamp": time.Now().UTC()})
			flusher.Flush()
		case update := <-updates:
			writeSSE(writer, update.Type, update)
			flusher.Flush()

			if update.Status == scanner.StatusCompleted || update.Status == scanner.StatusFailed {
				return
			}
		}
	}
}

func (h *Handler) downloadPDF(c *gin.Context) {
	report, err := h.service.Get(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	payload, err := pdfutil.Generate(report)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate pdf"})
		return
	}

	filename := fmt.Sprintf("secscan-report-%s.pdf", report.ID)
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	c.Data(http.StatusOK, "application/pdf", payload)
}

func requestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()

		logger.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(started).Milliseconds(),
			"client_ip", c.ClientIP(),
		)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func writeSSE(writer http.ResponseWriter, event string, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		body = []byte(`{"error":"marshal_failed"}`)
	}

	_, _ = fmt.Fprintf(writer, "event: %s\n", event)
	_, _ = fmt.Fprintf(writer, "data: %s\n\n", body)
}
