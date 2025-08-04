package pkg

import (
	"context"

	"github.com/ylxb23/k8s-demo/pkg/base"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListDeployment 列举所有部署
// 类似k8s命令：kubectl get deployments -n <namespace> 或 kubectl get deploy -A
func ListDeployment(ctx context.Context, namespace string) ([]string, error) {
	if namespace == "" || namespace == "all" {
		namespace = metav1.NamespaceAll
	}
	deployments, err := base.GetClientSet().AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	deploymentNames := make([]string, len(deployments.Items))
	for i, deployment := range deployments.Items {
		deploymentNames[i] = deployment.Name
	}

	return deploymentNames, nil
}

type DeploymentApplyRequest struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	AppId     string `json:"appId"`
	ClusterId string `json:"clusterId"`
	Operator  string `json:"operator"`
	Version   string `json:"version"`   // 版本来源
	Timestamp string `json:"timestamp"` // 时间戳
}

func ApplyDeployment(ctx context.Context, request DeploymentApplyRequest) error {
	// 这里可以添加实际的部署逻辑，例如创建或更新部署
	// 目前仅作为示例，实际应用中需要根据需求实现具体逻辑
	return nil
}
