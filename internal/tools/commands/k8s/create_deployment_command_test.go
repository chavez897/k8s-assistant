package k8s

import (
	"testing"

	k8sapi "k8s-assistant/internal/k8s"
)

func TestParseCreateDeploymentArguments(t *testing.T) {
	tests := []struct {
		name    string
		args    map[string]any
		want    k8sapi.CreateDeploymentRequest
		wantErr bool
	}{
		{
			name: "valid request",
			args: map[string]any{"name": "web", "image": "nginx:1.27", "replicas": 3},
			want: k8sapi.CreateDeploymentRequest{Name: "web", Image: "nginx:1.27", Replicas: 3},
		},
		{name: "missing name", args: map[string]any{"image": "nginx", "replicas": 1}, wantErr: true},
		{name: "blank name", args: map[string]any{"name": " ", "image": "nginx", "replicas": 1}, wantErr: true},
		{name: "missing image", args: map[string]any{"name": "web", "replicas": 1}, wantErr: true},
		{name: "blank image", args: map[string]any{"name": "web", "image": " ", "replicas": 1}, wantErr: true},
		{name: "replicas below minimum", args: map[string]any{"name": "web", "image": "nginx", "replicas": 0}, wantErr: true},
		{name: "replicas above maximum", args: map[string]any{"name": "web", "image": "nginx", "replicas": 6}, wantErr: true},
		{name: "invalid replicas type", args: map[string]any{"name": "web", "image": "nginx", "replicas": "2"}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseCreateDeploymentArguments(test.args)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseCreateDeploymentArguments() error = %v, wantErr %v", err, test.wantErr)
			}
			if err == nil && got != test.want {
				t.Errorf("parseCreateDeploymentArguments() = %#v, want %#v", got, test.want)
			}
		})
	}
}
