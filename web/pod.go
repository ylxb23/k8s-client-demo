package web

import (
	"context"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/ylxb23/k8s-demo/pkg"
)

const (
	PARAM_NAMESPACE = "namespace"
	PARAM_APP       = "app"
)

func QueryPodList(ginCon *gin.Context) {
	resp := Response{}
	namespace := ginCon.DefaultQuery(PARAM_NAMESPACE, "default")
	app := ginCon.DefaultQuery(PARAM_APP, "")
	log.Printf("QueryPodList: namespace=%s, app=%s \n", namespace, app)
	names, err := pkg.QueryPodListByLabelApp(context.Background(), namespace, app)
	if err != nil {
		log.Printf("QueryPodList failed: %s", err.Error())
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
