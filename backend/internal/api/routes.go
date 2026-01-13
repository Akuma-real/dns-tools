package api

import (
	"dnscert/internal/db"
	"dnscert/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.Use(corsMiddleware())

	api := r.Group("/api")
	{
		api.GET("/providers", listProviders)
		api.POST("/providers", createProvider)
		api.DELETE("/providers/:id", deleteProvider)

		api.GET("/records/:provider_id/:domain", listRecords)
		api.POST("/records/:provider_id/:domain", createRecord)
		api.DELETE("/records/:provider_id/:domain/:record_id", deleteRecord)

		api.GET("/certs", listCerts)
		api.POST("/certs", issueCert)
		api.DELETE("/certs/:id", deleteCert)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func listProviders(c *gin.Context) {
	var providers []models.DNSProvider
	db.DB.Find(&providers)
	c.JSON(http.StatusOK, providers)
}

func createProvider(c *gin.Context) {
	var p models.DNSProvider
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.DB.Create(&p)
	c.JSON(http.StatusOK, p)
}

func deleteProvider(c *gin.Context) {
	db.DB.Delete(&models.DNSProvider{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func listRecords(c *gin.Context) {
	// TODO: call DNS provider API
	c.JSON(http.StatusOK, []interface{}{})
}

func createRecord(c *gin.Context) {
	// TODO: call DNS provider API
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func deleteRecord(c *gin.Context) {
	// TODO: call DNS provider API
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func listCerts(c *gin.Context) {
	var certs []models.Certificate
	db.DB.Find(&certs)
	c.JSON(http.StatusOK, certs)
}

func issueCert(c *gin.Context) {
	var req struct {
		Domain     string `json:"domain"`
		ProviderID uint   `json:"provider_id"`
		AutoRenew  bool   `json:"auto_renew"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// TODO: implement ACME cert issuance
	c.JSON(http.StatusOK, gin.H{"status": "pending"})
}

func deleteCert(c *gin.Context) {
	db.DB.Delete(&models.Certificate{}, c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
