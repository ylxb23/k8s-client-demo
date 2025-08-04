package web

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ylxb23/k8s-demo/pkg"
)

func QueryNodeList(ginCon *gin.Context) {
	nodeNames, err := pkg.ListNode(context.Background())
	if err != nil {
		log.Printf("Error listing nodes: %v", err)
		ginCon.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list nodes"})
		return
	}
	ginCon.JSON(http.StatusOK, nodeNames)
}
