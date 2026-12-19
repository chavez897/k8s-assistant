package k8s

import (
	"context"
	"errors"
	"reflect"
	"sort"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	fakekubernetes "k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"
)

func TestGetPodsSummarizesContainerStatesAndPodsWithoutStatuses(t *testing.T) {
	clientSet := fakekubernetes.NewSimpleClientset(
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "demo"},
			Status: corev1.PodStatus{
				Phase: corev1.PodRunning,
				ContainerStatuses: []corev1.ContainerStatus{
					{
						Name:         "app",
						RestartCount: 2,
						State:        corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}},
					},
					{
						Name:  "sidecar",
						State: corev1.ContainerState{Terminated: &corev1.ContainerStateTerminated{Reason: "Error"}},
					},
				},
			},
		},
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "pending", Namespace: "demo"},
			Status:     corev1.PodStatus{Phase: corev1.PodPending},
		},
		&corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: "other-namespace", Namespace: "other"},
			Status:     corev1.PodStatus{Phase: corev1.PodRunning},
		},
	)
	client := &kubeClient{clientSet: clientSet}

	got, err := client.GetPods(context.Background(), "demo")
	if err != nil {
		t.Fatalf("GetPods() error = %v", err)
	}
	want := []PodInfo{
		{Name: "web", CurrentStatus: "Running", ContainerName: "app", RestartCount: 2, Reason: "CrashLoopBackOff"},
		{Name: "web", CurrentStatus: "Running", ContainerName: "sidecar", Reason: "Error"},
		{Name: "pending", CurrentStatus: "Pending"},
	}
	sort.Slice(got, func(i, j int) bool {
		if got[i].Name != got[j].Name {
			return got[i].Name < got[j].Name
		}
		return got[i].ContainerName < got[j].ContainerName
	})
	sort.Slice(want, func(i, j int) bool {
		if want[i].Name != want[j].Name {
			return want[i].Name < want[j].Name
		}
		return want[i].ContainerName < want[j].ContainerName
	})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GetPods() = %#v, want %#v", got, want)
	}
}

func TestGetPodsWrapsClientError(t *testing.T) {
	wantErr := errors.New("api unavailable")
	clientSet := fakekubernetes.NewSimpleClientset()
	clientSet.PrependReactor("list", "pods", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, wantErr
	})
	client := &kubeClient{clientSet: clientSet}

	_, err := client.GetPods(context.Background(), "demo")
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetPods() error = %v, want wrapped %v", err, wantErr)
	}
}
