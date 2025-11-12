import (
        "net/http"
        "runtime"
        "time"

        "github.com/gin-gonic/gin"
)

// HealthResponse represents the structure of the /health endpoint
type HealthResponse struct {
        Status    string `json:"status"`
        Timestamp string `json:"timestamp"`
        Uptime    string `json:"uptime"`
        GoVersion string `json:"go_version"`
        NumGoroutine int `json:"goroutines"`
}

var startTime = time.Now()

func main() {
        // Gin router
        r := gin.Default()

        // Enable recovery middleware (recovers from panics)
        r.Use(gin.Recovery())

        // GET /health - returns detailed health information
        r.GET("/health", func(c *gin.Context) {
                uptime := time.Since(startTime)

                health := HealthResponse{
                        Status:       "healthy",
                        Timestamp:    time.Now().Format(time.RFC3339),
                        Uptime:       uptime.Round(time.Second).String(),
                        GoVersion:    runtime.Version(),
                        NumGoroutine: runtime.NumGoroutine(),
                }

                c.JSON(http.StatusOK, health)
        })

        // GET /ping - simple pong response
        r.GET("/ping", func(c *gin.Context) {
                c.String(http.StatusOK, "pong")
        })

        // Optional: add a root endpoint for convenience
        r.GET("/", func(c *gin.Context) {
                c.JSON(http.StatusOK, gin.H{
                        "message": "Welcome! Available endpoints: /health and /ping",
                })
        })

        // Start server on port 9080
        port := "9080"
        r.Run(":" + port) // listens on 0.0.0.0:8080
}
