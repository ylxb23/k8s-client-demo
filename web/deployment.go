package web

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ylxb23/k8s-demo/pkg"
)

func QueryDeploymentList(ginCon *gin.Context) {
	resp := Response{}
	namespace := ginCon.DefaultQuery(PARAM_NAMESPACE, "default")
	log.Printf("QueryDeploymentList: namespace=%s, \n", namespace)
	names, err := pkg.ListDeployment(context.Background(), namespace)
	if err != nil {
		log.Printf("QueryDeploymentList failed: %s", err.Error())
		ginCon.JSON(http.StatusInternalServerError, gin.H{
			"code": 1,
			"msg":  "internal server error",
		})
		return
	}
	resp.Data = names
	resp.Code = 0
	resp.Msg = "success"
	ginCon.JSON(http.StatusOK, resp)
}
