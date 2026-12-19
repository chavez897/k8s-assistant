package k8s

import (
	"context"
	"sync"
)

type LazyClient struct {
	client *kubeClient
	mutex  sync.Mutex
}

func NewLazyClient() *LazyClient {
	return &LazyClient{}
}

func withClient[T any](lazyClient *LazyClient, call func(*kubeClient) (T, error)) (T, error) {
	client, err := lazyClient.getClient()
	if err != nil {
		var zero T
		return zero, err
	}
	return call(client)
}

func (lazyClient *LazyClient) getClient() (*kubeClient, error) {
	lazyClient.mutex.Lock()
	defer lazyClient.mutex.Unlock()
	if lazyClient.client == nil {
		client, err := newKubeClient()
		if err != nil {
			return nil, err
		}
		lazyClient.client = client
	}
	return lazyClient.client, nil
}

func (lazyClient *LazyClient) GetPods(ctx context.Context, namespace string) ([]PodInfo, error) {
	return withClient(lazyClient, func(client *kubeClient) ([]PodInfo, error) {
		return client.GetPods(ctx, namespace)
	})
}

func (lazyClient *LazyClient) GetDeployments(ctx context.Context, namespace string) ([]DeploymentInfo, error) {
	return withClient(lazyClient, func(client *kubeClient) ([]DeploymentInfo, error) {
		return client.GetDeployments(ctx, namespace)
	})
}

func (lazyClient *LazyClient) GetEvents(ctx context.Context, namespace string) ([]EventInfo, error) {
	return withClient(lazyClient, func(client *kubeClient) ([]EventInfo, error) {
		return client.GetEvents(ctx, namespace)
	})
}

func (lazyClient *LazyClient) CreateDeployment(ctx context.Context, namespace string, request CreateDeploymentRequest) (DeploymentInfo, error) {
	return withClient(lazyClient, func(client *kubeClient) (DeploymentInfo, error) {
		return client.CreateDeployment(ctx, namespace, request)
	})
}

func (lazyClient *LazyClient) GetPodLogs(ctx context.Context, namespace string, request PodLogsRequest) (PodLogs, error) {
	return withClient(lazyClient, func(client *kubeClient) (PodLogs, error) {
		return client.GetPodLogs(ctx, namespace, request)
	})
}
