package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Define routes
	router.GET("/pods", QueryPodList)
	router.GET("/deployments", QueryDeploymentList)
	router.GET("/nodes", QueryNodeList)

	router.Use(gin.Recovery())
	router.Use(gin.Logger())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})
	return router
}
