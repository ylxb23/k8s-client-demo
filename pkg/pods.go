package pkg

import (
	"context"
	"log"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/selection"

	"github.com/ylxb23/k8s-demo/pkg/base"
)

// QueryPodListByLabelApp 根据label: app查询指定命名空间下的Pod列表
func QueryPodListByLabelApp(con context.Context, namespace string, app string) ([]string, error) {
	log.Printf("根据label: app查询Pod列表，请求namespace: %s, app: %s", namespace, app)
	// 创建label选择器，匹配app标签等于指定值的资源
	equalReqirement, err := labels.NewRequirement("app", selection.Equals, []string{app})
	if err != nil {
		log.Printf("匹配label查询初始化失败: %s", err.Error())
		return nil, err
	}
	labelSelector := labels.NewSelector().Add(*equalReqirement)
	// 调用Kubernetes API查询符合条件的Pod列表
	podList, err := base.GetClientSet().CoreV1().Pods(namespace).List(con, metav1.ListOptions{ // Update GetClientSet() to services.GetClientSet()
		LabelSelector: labelSelector.String(),
	})
	if err != nil {
		log.Printf("查询Pod列表失败: %s", err.Error())
		return nil, err
	}
	names := make([]string, 0, len(podList.Items))
	for _, v := range podList.Items {
		names = append(names, v.Name)

	}
	log.Printf("查询Pod列表成功, 数量: %d", len(podList.Items))
	return names, nil
}
