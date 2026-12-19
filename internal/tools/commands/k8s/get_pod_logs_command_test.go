package k8s

import (
	"slices"
	"testing"

	k8sapi "k8s-assistant/internal/k8s"
)

func TestParseGetPodLogsArguments(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]any
		want    k8sapi.PodLogsRequest
		wantErr bool
	}{
		{
			name: "pod name only uses defaults",
			args: map[string]any{"pod_name": "web"},
			want: k8sapi.PodLogsRequest{PodName: "web", TailLines: defaultPodLogTailLines},
		},
		{
			name: "all arguments",
			args: map[string]any{"pod_name": "web", "container": "app", "previous": true},
			want: k8sapi.PodLogsRequest{PodName: "web", Container: "app", Previous: true, TailLines: defaultPodLogTailLines},
		},
		{
			name: "trims pod and container names",
			args: map[string]any{"pod_name": "  web ", "container": " app  "},
			want: k8sapi.PodLogsRequest{PodName: "web", Container: "app", TailLines: defaultPodLogTailLines},
		},
		{
			name: "tail lines from the model are ignored",
			args: map[string]any{"pod_name": "web", "tail_lines": 5000},
			want: k8sapi.PodLogsRequest{PodName: "web", TailLines: defaultPodLogTailLines},
		},
		{name: "missing pod name", args: map[string]any{"container": "app"}, wantErr: true},
		{name: "blank pod name", args: map[string]any{"pod_name": "   "}, wantErr: true},
		{name: "invalid pod name type", args: map[string]any{"pod_name": 42}, wantErr: true},
		{name: "invalid previous type", args: map[string]any{"pod_name": "web", "previous": "yes"}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseGetPodLogsArguments(test.args)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseGetPodLogsArguments() error = %v, wantErr %v", err, test.wantErr)
			}
			if err == nil && got != test.want {
				t.Errorf("parseGetPodLogsArguments() = %#v, want %#v", got, test.want)
			}
		})
	}
}

func TestGetPodLogsDefinitionRequiresOnlyPodName(t *testing.T) {
	definition := NewGetPodLogsCommand(k8sapi.NewLazyClient()).Definition()

	if definition.Function.Name != "get_pod_logs" {
		t.Errorf("Name = %q, want get_pod_logs", definition.Function.Name)
	}
	if !slices.Equal(definition.Function.Parameters.Required, []string{"pod_name"}) {
		t.Errorf("Required = %v, want [pod_name]", definition.Function.Parameters.Required)
	}
	for _, property := range []string{"pod_name", "container", "previous"} {
		if _, ok := definition.Function.Parameters.Properties[property]; !ok {
			t.Errorf("Properties is missing %q", property)
		}
	}
}
