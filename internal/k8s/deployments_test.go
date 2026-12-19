package k8s

import (
	"context"
	"errors"
	"reflect"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	fakekubernetes "k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"
)

func TestGetDeploymentsMapsDeploymentSummaries(t *testing.T) {
	replicas := int32(3)
	clientSet := fakekubernetes.NewSimpleClientset(
		&appsv1.Deployment{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "web",
				Namespace: "demo",
				Labels:    map[string]string{"team": "platform"},
			},
			Spec: appsv1.DeploymentSpec{
				Replicas: replicasPointer(replicas),
				Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": "web"}},
				Template: corev1.PodTemplateSpec{Spec: corev1.PodSpec{Containers: []corev1.Container{
					{Name: "app", Image: "nginx:1.27"},
					{Name: "proxy", Image: "proxy:2"},
				}}},
				Strategy: appsv1.DeploymentStrategy{Type: appsv1.RollingUpdateDeploymentStrategyType},
			},
			Status: appsv1.DeploymentStatus{
				ReadyReplicas:       2,
				AvailableReplicas:   2,
				UpdatedReplicas:     3,
				UnavailableReplicas: 1,
			},
		},
		&appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "other", Namespace: "other"}},
	)
	client := &kubeClient{clientSet: clientSet}

	got, err := client.GetDeployments(context.Background(), "demo")
	if err != nil {
		t.Fatalf("GetDeployments() error = %v", err)
	}
	want := []DeploymentInfo{
		{
			Name:                "web",
			Namespace:           "demo",
			DesiredReplicas:     &replicas,
			ReadyReplicas:       2,
			AvailableReplicas:   2,
			UpdatedReplicas:     3,
			UnavailableReplicas: 1,
			ContainerImages:     []string{"nginx:1.27", "proxy:2"},
			Labels:              map[string]string{"team": "platform"},
			Selector:            map[string]string{"app": "web"},
			Strategy:            string(appsv1.RollingUpdateDeploymentStrategyType),
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetDeployments() = %#v, want %#v", got, want)
	}
}

func TestCreateDeploymentBuildsMatchingSelectorAndTemplateLabels(t *testing.T) {
	clientSet := fakekubernetes.NewSimpleClientset()
	clientSet.PrependReactor("create", "deployments", func(action ktesting.Action) (bool, runtime.Object, error) {
		created := action.(ktesting.CreateAction).GetObject().(*appsv1.Deployment).DeepCopy()
		created.Namespace = action.GetNamespace()
		return true, created, nil
	})
	client := &kubeClient{clientSet: clientSet}

	got, err := client.CreateDeployment(context.Background(), "demo", CreateDeploymentRequest{
		Name:     "web",
		Image:    "nginx:1.27",
		Replicas: 2,
	})
	if err != nil {
		t.Fatalf("CreateDeployment() error = %v", err)
	}
	if got.Name != "web" || got.Namespace != "demo" || got.DesiredReplicas == nil || *got.DesiredReplicas != 2 {
		t.Fatalf("CreateDeployment() summary = %#v", got)
	}

	actions := clientSet.Actions()
	if len(actions) != 1 {
		t.Fatalf("got %d Kubernetes actions, want one create", len(actions))
	}
	created, ok := actions[0].(ktesting.CreateAction).GetObject().(*appsv1.Deployment)
	if !ok {
		t.Fatalf("created object has type %T, want *appsv1.Deployment", actions[0].(ktesting.CreateAction).GetObject())
	}
	if actions[0].GetNamespace() != "demo" || created.Name != "web" {
		t.Fatalf("create action namespace/name = %s/%s, want demo/web", actions[0].GetNamespace(), created.Name)
	}
	if !reflect.DeepEqual(created.Spec.Selector.MatchLabels, created.Spec.Template.Labels) {
		t.Fatalf("selector labels %v do not match template labels %v", created.Spec.Selector.MatchLabels, created.Spec.Template.Labels)
	}
	if len(created.Spec.Template.Spec.Containers) != 1 ||
		created.Spec.Template.Spec.Containers[0].Image != "nginx:1.27" {
		t.Fatalf("created containers = %#v, want one nginx container", created.Spec.Template.Spec.Containers)
	}
}

func TestGetDeploymentsWrapsClientError(t *testing.T) {
	wantErr := errors.New("api unavailable")
	clientSet := fakekubernetes.NewSimpleClientset()
	clientSet.PrependReactor("list", "deployments", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, wantErr
	})
	client := &kubeClient{clientSet: clientSet}

	_, err := client.GetDeployments(context.Background(), "demo")
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetDeployments() error = %v, want wrapped %v", err, wantErr)
	}
}

func TestCreateDeploymentWrapsClientError(t *testing.T) {
	wantErr := errors.New("api unavailable")
	clientSet := fakekubernetes.NewSimpleClientset()
	clientSet.PrependReactor("create", "deployments", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, wantErr
	})
	client := &kubeClient{clientSet: clientSet}

	_, err := client.CreateDeployment(context.Background(), "demo", CreateDeploymentRequest{
		Name: "web", Image: "nginx:1.27", Replicas: 1,
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("CreateDeployment() error = %v, want wrapped %v", err, wantErr)
	}
}

func replicasPointer(replicas int32) *int32 {
	return &replicas
}
