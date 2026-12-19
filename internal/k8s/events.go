package k8s

import (
	"context"
	"fmt"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const maxEventResults = 20

func (k8sClient *kubeClient) GetEvents(ctx context.Context, namespace string) ([]EventInfo, error) {
	events, err := k8sClient.clientSet.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("could not list Kubernetes events: %w", err)
	}
	eventInfos := make([]EventInfo, 0, len(events.Items))
	for _, event := range events.Items {
		count := event.Count
		if event.Series != nil {
			count = event.Series.Count
		}
		eventInfo := EventInfo{
			ObjectKind:          event.InvolvedObject.Kind,
			ObjectName:          event.InvolvedObject.Name,
			ObjectNamespace:     event.InvolvedObject.Namespace,
			Type:                event.Type,
			Reason:              event.Reason,
			Message:             event.Message,
			Count:               count,
			LastSeen:            eventLastSeen(&event),
			ReportingController: event.ReportingController,
		}
		eventInfos = append(eventInfos, eventInfo)
	}

	sort.SliceStable(eventInfos, func(i, j int) bool {
		if eventInfos[i].LastSeen == nil {
			return false
		}
		if eventInfos[j].LastSeen == nil {
			return true
		}
		return eventInfos[i].LastSeen.After(*eventInfos[j].LastSeen)
	})
	if len(eventInfos) > maxEventResults {
		eventInfos = eventInfos[:maxEventResults]
	}

	return eventInfos, nil
}

func eventLastSeen(event *corev1.Event) *time.Time {
	var lastSeen time.Time
	switch {
	case event.Series != nil && !event.Series.LastObservedTime.IsZero():
		lastSeen = event.Series.LastObservedTime.Time
	case !event.LastTimestamp.IsZero():
		lastSeen = event.LastTimestamp.Time
	case !event.EventTime.IsZero():
		lastSeen = event.EventTime.Time
	default:
		return nil
	}
	return &lastSeen
}

type EventInfo struct {
	ObjectKind          string     `json:"objectKind"`
	ObjectName          string     `json:"objectName"`
	ObjectNamespace     string     `json:"objectNamespace,omitempty"`
	Type                string     `json:"type"`
	Reason              string     `json:"reason"`
	Message             string     `json:"message"`
	Count               int32      `json:"count"`
	LastSeen            *time.Time `json:"lastSeen,omitempty"`
	ReportingController string     `json:"reportingController,omitempty"`
}
