package main

import (
	"github.com/ylxb23/k8s-demo/pkg/base"
	"github.com/ylxb23/k8s-demo/web"
)

func main() {
	base.DoInit()
	router := web.InitRouter()
	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
