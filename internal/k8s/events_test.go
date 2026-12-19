package k8s

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	fakekubernetes "k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"
)

func TestGetEventsSortsNewestFirstAndLimitsResults(t *testing.T) {
	baseTime := time.Date(2026, time.December, 6, 12, 0, 0, 0, time.UTC)
	events := make([]*corev1.Event, 25)
	for i := range events {
		events[i] = &corev1.Event{
			ObjectMeta: metav1.ObjectMeta{
				Name:      fmt.Sprintf("event-%02d", i),
				Namespace: "demo",
			},
			InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: fmt.Sprintf("pod-%02d", i)},
			LastTimestamp:  metav1.NewTime(baseTime.Add(time.Duration(i) * time.Minute)),
		}
	}

	seriesLastSeen := baseTime.Add(time.Hour)
	events[24].Series = &corev1.EventSeries{
		Count:            30,
		LastObservedTime: metav1.NewMicroTime(seriesLastSeen),
	}
	events[23].LastTimestamp = metav1.Time{}
	eventTime := baseTime.Add(30 * time.Minute)
	events[23].EventTime = metav1.NewMicroTime(eventTime)

	objects := make([]runtime.Object, len(events))
	for i, event := range events {
		objects[i] = event
	}
	client := &kubeClient{clientSet: fakekubernetes.NewSimpleClientset(objects...)}

	got, err := client.GetEvents(context.Background(), "demo")
	if err != nil {
		t.Fatalf("GetEvents() error = %v", err)
	}
	if len(got) != maxEventResults {
		t.Fatalf("GetEvents() returned %d events, want %d", len(got), maxEventResults)
	}
	if got[0].ObjectName != "pod-24" || got[0].LastSeen == nil || !got[0].LastSeen.Equal(seriesLastSeen) {
		t.Errorf("newest event = %#v, want series last-observed timestamp", got[0])
	}
	if got[0].Count != 30 {
		t.Errorf("series event count = %d, want 30", got[0].Count)
	}
	if got[1].ObjectName != "pod-23" || got[1].LastSeen == nil || !got[1].LastSeen.Equal(eventTime) {
		t.Errorf("second event = %#v, want EventTime fallback", got[1])
	}
	if got[len(got)-1].ObjectName != "pod-05" {
		t.Errorf("oldest returned event = %#v, want pod-05 after truncation", got[len(got)-1])
	}
}

func TestGetEventsFiltersByNamespace(t *testing.T) {
	client := &kubeClient{clientSet: fakekubernetes.NewSimpleClientset(
		&corev1.Event{
			ObjectMeta:     metav1.ObjectMeta{Name: "in-namespace", Namespace: "demo"},
			InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: "demo-pod"},
		},
		&corev1.Event{
			ObjectMeta:     metav1.ObjectMeta{Name: "other-namespace", Namespace: "other"},
			InvolvedObject: corev1.ObjectReference{Kind: "Pod", Name: "other-pod"},
		},
	)}

	got, err := client.GetEvents(context.Background(), "demo")
	if err != nil {
		t.Fatalf("GetEvents() error = %v", err)
	}
	if len(got) != 1 || got[0].ObjectName != "demo-pod" {
		t.Fatalf("GetEvents() = %#v, want only event from demo namespace", got)
	}
}

func TestGetEventsReturnsEmptyList(t *testing.T) {
	client := &kubeClient{clientSet: fakekubernetes.NewSimpleClientset()}

	got, err := client.GetEvents(context.Background(), "demo")
	if err != nil {
		t.Fatalf("GetEvents() error = %v", err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("GetEvents() = %#v, want non-nil empty list", got)
	}
}

func TestGetEventsWrapsClientError(t *testing.T) {
	wantErr := errors.New("api unavailable")
	clientSet := fakekubernetes.NewSimpleClientset()
	clientSet.PrependReactor("list", "events", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, wantErr
	})
	client := &kubeClient{clientSet: clientSet}

	_, err := client.GetEvents(context.Background(), "demo")
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetEvents() error = %v, want wrapped %v", err, wantErr)
	}
}

func TestEventLastSeenReturnsNilWhenNoTimestampExists(t *testing.T) {
	if got := eventLastSeen(&corev1.Event{}); got != nil {
		t.Fatalf("eventLastSeen() = %v, want nil", got)
	}
}
