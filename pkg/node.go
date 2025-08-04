package pkg

import (
	"context"

	"github.com/ylxb23/k8s-demo/pkg/base"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func ListNode(ctx context.Context) ([]string, error) {
	nodes, err := base.GetClientSet().CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	nodeNames := make([]string, len(nodes.Items))
	for i, node := range nodes.Items {
		nodeNames[i] = node.Name
	}

	return nodeNames, nil
}
