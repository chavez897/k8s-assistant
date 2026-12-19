package k8s

import (
	"context"
	"io"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	fakekubernetes "k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"
)

func TestGetPodLogsPassesOptionsAndReturnsLogs(t *testing.T) {
	clientSet := fakekubernetes.NewSimpleClientset()
	client := &kubeClient{clientSet: clientSet}

	got, err := client.GetPodLogs(context.Background(), "demo", PodLogsRequest{
		PodName:   "web",
		Container: "app",
		TailLines: 50,
		Previous:  true,
	})
	if err != nil {
		t.Fatalf("GetPodLogs() error = %v", err)
	}
	// The fake clientset always returns "fake logs" as the log body.
	want := PodLogs{Pod: "web", Container: "app", Previous: true, Logs: "fake logs"}
	if got != want {
		t.Errorf("GetPodLogs() = %#v, want %#v", got, want)
	}

	actions := clientSet.Actions()
	if len(actions) != 1 {
		t.Fatalf("recorded %d actions, want 1", len(actions))
	}
	action, ok := actions[0].(ktesting.GenericAction)
	if !ok || actions[0].GetSubresource() != "log" || actions[0].GetNamespace() != "demo" {
		t.Fatalf("action = %#v, want get pods/log in namespace demo", actions[0])
	}
	options, ok := action.GetValue().(*corev1.PodLogOptions)
	if !ok {
		t.Fatalf("action value = %T, want *corev1.PodLogOptions", action.GetValue())
	}
	if options.Container != "app" || !options.Previous || options.TailLines == nil || *options.TailLines != 50 {
		t.Errorf("PodLogOptions = %#v, want container app, previous, tailLines 50", options)
	}
}

func TestGetPodLogsLeavesTailLinesUnsetWhenZero(t *testing.T) {
	clientSet := fakekubernetes.NewSimpleClientset()
	client := &kubeClient{clientSet: clientSet}

	if _, err := client.GetPodLogs(context.Background(), "demo", PodLogsRequest{PodName: "web"}); err != nil {
		t.Fatalf("GetPodLogs() error = %v", err)
	}
	options := clientSet.Actions()[0].(ktesting.GenericAction).GetValue().(*corev1.PodLogOptions)
	if options.TailLines != nil {
		t.Errorf("TailLines = %d, want nil", *options.TailLines)
	}
}

func TestTailBufferKeepsMostRecentBytes(t *testing.T) {
	tests := []struct {
		name          string
		max           int
		writes        []string
		want          string
		wantTruncated bool
	}{
		{name: "empty", max: 10, writes: nil, want: ""},
		{name: "under limit", max: 20, writes: []string{"line1\n", "line2\n"}, want: "line1\nline2\n"},
		{name: "exactly at limit", max: 6, writes: []string{"line1\n"}, want: "line1\n"},
		{
			name:          "drops partial leading line",
			max:           10,
			writes:        []string{"first\nsecond\nthird\n"},
			want:          "third\n",
			wantTruncated: true,
		},
		{
			name:          "truncates across writes",
			max:           12,
			writes:        []string{"aaaa\n", "bbbb\n", "cccc\n", "dddd\n"},
			want:          "cccc\ndddd\n",
			wantTruncated: true,
		},
		{
			name:          "no newline keeps raw tail",
			max:           4,
			writes:        []string{"abcdefgh"},
			want:          "efgh",
			wantTruncated: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := &tailBuffer{max: tt.max}
			for _, write := range tt.writes {
				if _, err := io.Copy(buffer, strings.NewReader(write)); err != nil {
					t.Fatalf("write error = %v", err)
				}
			}
			if got := buffer.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
			if buffer.truncated != tt.wantTruncated {
				t.Errorf("truncated = %v, want %v", buffer.truncated, tt.wantTruncated)
			}
		})
	}
}
