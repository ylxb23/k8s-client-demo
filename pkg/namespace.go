package pkg

import (
	"context"
	"log"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func CreateNamespace(ctx context.Context, client kubernetes.Clientset, name string) error {
	namespace := &v1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: name,
		},
	}
	_, err := client.CoreV1().Namespaces().Create(ctx, namespace, metav1.CreateOptions{})
	log.Printf("创建namespace: %s", name)
	return err
}

func DeleteNamespace(ctx context.Context, client kubernetes.Clientset, name string) error {
	err := client.CoreV1().Namespaces().Delete(ctx, name, metav1.DeleteOptions{})
	log.Printf("删除namespace: %s", name)
	return err
}

func ListNamespace(ctx context.Context, client kubernetes.Clientset) ([]string, error) {
	namespaces, err := client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		log.Printf("获取namespace列表失败: %s", err.Error())
		return nil, err
	}
	names := make([]string, 0, len(namespaces.Items))
	for _, ns := range namespaces.Items {
		names = append(names, ns.Name)
	}
	log.Printf("获取namespace列表成功, 数量: %d", len(namespaces.Items))
	return names, nil
}
