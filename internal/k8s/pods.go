package k8s

import (
	"bytes"
	"context"
	"fmt"
	"io"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (k8sClient *kubeClient) GetPods(ctx context.Context, namespace string) ([]PodInfo, error) {
	pods, err := k8sClient.clientSet.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("could not list Kubernetes pods: %w", err)
	}
	var result []PodInfo
	for _, pod := range pods.Items {
		if len(pod.Status.ContainerStatuses) == 0 {
			result = append(result, PodInfo{
				Name:          pod.Name,
				CurrentStatus: string(pod.Status.Phase),
			})
		}
		for _, containerStatus := range pod.Status.ContainerStatuses {
			podInfo := PodInfo{
				Name:          pod.Name,
				CurrentStatus: string(pod.Status.Phase),
				ContainerName: containerStatus.Name,
				RestartCount:  containerStatus.RestartCount,
			}
			if containerStatus.State.Terminated != nil {
				podInfo.Reason = containerStatus.State.Terminated.Reason
			} else if containerStatus.State.Waiting != nil {
				podInfo.Reason = containerStatus.State.Waiting.Reason
			}
			result = append(result, podInfo)
		}
	}
	return result, nil
}

// maxPodLogBytes caps how much log output is returned to the model. Only the
// most recent bytes are kept, because the end of a log usually explains a crash.
const maxPodLogBytes = 16 * 1024

type PodLogsRequest struct {
	PodName   string `json:"pod_name"`
	Container string `json:"container"`
	TailLines int64  `json:"tail_lines"`
	Previous  bool   `json:"previous"`
}

type PodLogs struct {
	Pod       string `json:"pod"`
	Container string `json:"container,omitempty"`
	Previous  bool   `json:"previous"`
	Truncated bool   `json:"truncated"`
	Logs      string `json:"logs"`
}

func (k8sClient *kubeClient) GetPodLogs(ctx context.Context, namespace string, request PodLogsRequest) (PodLogs, error) {
	options := &corev1.PodLogOptions{
		Container: request.Container,
		Previous:  request.Previous,
	}
	if request.TailLines > 0 {
		tailLines := request.TailLines
		options.TailLines = &tailLines
	}

	stream, err := k8sClient.clientSet.CoreV1().Pods(namespace).GetLogs(request.PodName, options).Stream(ctx)
	if err != nil {
		return PodLogs{}, fmt.Errorf("could not get logs for pod %q: %w", request.PodName, err)
	}
	defer stream.Close()

	buffer := &tailBuffer{max: maxPodLogBytes}
	if _, err := io.Copy(buffer, stream); err != nil {
		return PodLogs{}, fmt.Errorf("could not read logs for pod %q: %w", request.PodName, err)
	}

	return PodLogs{
		Pod:       request.PodName,
		Container: request.Container,
		Previous:  request.Previous,
		Truncated: buffer.truncated,
		Logs:      buffer.String(),
	}, nil
}

// tailBuffer is an io.Writer that keeps only the last max bytes written to it.
type tailBuffer struct {
	max       int
	data      []byte
	truncated bool
}

func (buffer *tailBuffer) Write(p []byte) (int, error) {
	buffer.data = append(buffer.data, p...)
	if len(buffer.data) > buffer.max {
		buffer.data = buffer.data[len(buffer.data)-buffer.max:]
		buffer.truncated = true
	}
	return len(p), nil
}

// String returns the kept bytes. When output was truncated, the leading partial
// line is dropped so the result starts on a line boundary.
func (buffer *tailBuffer) String() string {
	if !buffer.truncated {
		return string(buffer.data)
	}
	if newline := bytes.IndexByte(buffer.data, '\n'); newline >= 0 {
		return string(buffer.data[newline+1:])
	}
	return string(buffer.data)
}

type PodInfo struct {
	Name          string `json:"name"`
	CurrentStatus string `json:"currentStatus"`
	ContainerName string `json:"containerName"`
	RestartCount  int32  `json:"restartCount"`
	Reason        string `json:"reason"`
}
