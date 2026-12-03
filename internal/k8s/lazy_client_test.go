package k8s

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLazyClientInitializesAndCachesClient(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config")
	config := `apiVersion: v1
kind: Config
clusters:
- cluster:
    server: https://127.0.0.1
  name: test
contexts:
- context:
    cluster: test
    user: test
  name: test
current-context: test
users:
- name: test
  user: {}
`
	if err := os.WriteFile(configPath, []byte(config), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	t.Setenv("KUBECONFIG", configPath)

	lazyClient := NewLazyClient()
	first, err := lazyClient.getClient()
	if err != nil {
		t.Fatalf("first getClient() error = %v", err)
	}
	second, err := lazyClient.getClient()
	if err != nil {
		t.Fatalf("second getClient() error = %v", err)
	}
	if first != second {
		t.Fatal("getClient() returned a different client instead of the cached instance")
	}
}

func TestLazyClientReturnsConfigurationError(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "invalid-config")
	if err := os.WriteFile(configPath, []byte("not: [valid"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	t.Setenv("KUBECONFIG", configPath)

	if _, err := NewLazyClient().getClient(); err == nil {
		t.Fatal("getClient() succeeded with malformed kubeconfig")
	}
}
