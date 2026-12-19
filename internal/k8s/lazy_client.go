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
	client, err := lazyClient.getClient()
	if err != nil {
		return nil, err
	}
	return client.GetPods(ctx, namespace)
}

func (lazyClient *LazyClient) GetDeployments(ctx context.Context, namespace string) ([]DeploymentInfo, error) {
	client, err := lazyClient.getClient()
	if err != nil {
		return nil, err
	}
	return client.GetDeployments(ctx, namespace)
}

func (lazyClient *LazyClient) GetEvents(ctx context.Context, namespace string) ([]EventInfo, error) {
	client, err := lazyClient.getClient()
	if err != nil {
		return nil, err
	}
	return client.GetEvents(ctx, namespace)
}

func (lazyClient *LazyClient) CreateDeployment(ctx context.Context, namespace string, request CreateDeploymentRequest) (DeploymentInfo, error) {
	client, err := lazyClient.getClient()
	if err != nil {
		return DeploymentInfo{}, err
	}
	return client.CreateDeployment(ctx, namespace, request)
}

func (lazyClient *LazyClient) GetPodLogs(ctx context.Context, namespace string, request PodLogsRequest) (PodLogs, error) {
	client, err := lazyClient.getClient()
	if err != nil {
		return PodLogs{}, err
	}
	return client.GetPodLogs(ctx, namespace, request)
}
