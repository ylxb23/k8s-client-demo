package base

import (
	"flag"
	"log"
	"sync"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

var CLIENT_SET kubernetes.Interface
var ONCE sync.Once

// GetClientSet returns the Kubernetes client set.
func GetClientSet() kubernetes.Interface {
	// Ensure that the client set is initialized before returning it
	if CLIENT_SET == nil {
		DoInit()
	}
	return CLIENT_SET
}

func SetClientSet(clientSet kubernetes.Interface) {
	CLIENT_SET = clientSet
}

// DoInit initializes the Kubernetes client set.
// It uses a sync.Once to ensure that the initialization is done only once.
func DoInit() {
	// Initialize the CLIENT_SET only once
	ONCE.Do(func() {
		CLIENT_SET = initKubeClient()
	})
}

// 初始化kubernetes client set
func initKubeClient() kubernetes.Interface {
	log.Println("Initializing Kubernetes client set...")
	var kubeconfig *string
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", home+"/.kube/config", "absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}
	// 加载配置文件
	config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		panic(err.Error())
	}
	CLIENT_SET, err := kubernetes.NewForConfig(config)
	if err != nil {
		panic(err.Error())
	}
	log.Println("kubernetes客户端初始化成功...")
	return CLIENT_SET
}
