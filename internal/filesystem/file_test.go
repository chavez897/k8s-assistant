package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateFileCreatesWithoutOverwriting(t *testing.T) {
	dir := t.TempDir()
	chdirForTest(t, dir)

	if err := CreateFile("notes.txt", "first version"); err != nil {
		t.Fatalf("CreateFile() error = %v", err)
	}

	err := CreateFile("notes.txt", "replacement")
	if err == nil {
		t.Fatal("CreateFile() succeeded for an existing file")
	}

	content, err := os.ReadFile(filepath.Join(dir, "notes.txt"))
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if got, want := string(content), "first version"; got != want {
		t.Fatalf("file content = %q, want %q", got, want)
	}
}

func TestCreateFileRejectsPathOutsideWorkingDirectory(t *testing.T) {
	parent := t.TempDir()
	projectDir := filepath.Join(parent, "project")
	if err := os.Mkdir(projectDir, 0o755); err != nil {
		t.Fatalf("os.Mkdir() error = %v", err)
	}
	chdirForTest(t, projectDir)

	err := CreateFile("../escaped.txt", "outside")
	if err == nil {
		t.Fatal("CreateFile() succeeded for a path outside the working directory")
	}
	if _, err := os.Stat(filepath.Join(parent, "escaped.txt")); !os.IsNotExist(err) {
		t.Fatalf("outside file stat error = %v, want not-exist", err)
	}
}

func TestFileOperationsRejectSymlinksOutsideWorkingDirectory(t *testing.T) {
	parent := t.TempDir()
	projectDir := filepath.Join(parent, "project")
	if err := os.Mkdir(projectDir, 0o755); err != nil {
		t.Fatalf("os.Mkdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(parent, "secret.txt"), []byte("outside"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	if err := os.Symlink(parent, filepath.Join(projectDir, "external")); err != nil {
		t.Fatalf("os.Symlink() error = %v", err)
	}
	chdirForTest(t, projectDir)

	if _, err := ReadFile(filepath.Join("external", "secret.txt")); err == nil {
		t.Fatal("ReadFile() succeeded through a symlink outside the working directory")
	}
	if err := CreateFile(filepath.Join("external", "created.txt"), "outside"); err == nil {
		t.Fatal("CreateFile() succeeded through a symlink outside the working directory")
	}
	if _, err := os.Stat(filepath.Join(parent, "created.txt")); !os.IsNotExist(err) {
		t.Fatalf("outside file stat error = %v, want not-exist", err)
	}
}

func TestReadFileAcceptsFileAtSizeLimit(t *testing.T) {
	dir := t.TempDir()
	chdirForTest(t, dir)
	want := strings.Repeat("x", MaxReadFileSize)
	if err := os.WriteFile(filepath.Join(dir, "limit.txt"), []byte(want), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	got, err := ReadFile("limit.txt")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if got != want {
		t.Fatalf("ReadFile() returned %d bytes, want %d", len(got), len(want))
	}
}

func TestReadFileReadsContentAndRejectsOversizedFiles(t *testing.T) {
	dir := t.TempDir()
	chdirForTest(t, dir)

	const expected = "file contents\n"
	if err := os.WriteFile(filepath.Join(dir, "small.txt"), []byte(expected), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	content, err := ReadFile("small.txt")
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if content != expected {
		t.Fatalf("ReadFile() content = %q, want %q", content, expected)
	}

	oversizedContent := strings.Repeat("x", MaxReadFileSize+1)
	if err := os.WriteFile(filepath.Join(dir, "large.txt"), []byte(oversizedContent), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	content, err = ReadFile("large.txt")
	if err == nil {
		t.Fatal("ReadFile() succeeded for a file larger than MaxReadFileSize")
	}
	if content != "" {
		t.Fatalf("ReadFile() returned partial content for oversized file: %d bytes", len(content))
	}
}

func TestReadFileRejectsPathOutsideWorkingDirectory(t *testing.T) {
	parent := t.TempDir()
	projectDir := filepath.Join(parent, "project")
	if err := os.Mkdir(projectDir, 0o755); err != nil {
		t.Fatalf("os.Mkdir() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(parent, "secret.txt"), []byte("outside"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	chdirForTest(t, projectDir)

	if _, err := ReadFile("../secret.txt"); err == nil {
		t.Fatal("ReadFile() succeeded for a path outside the working directory")
	}
}

func TestModifyFileAppliesReplacements(t *testing.T) {
	dir := t.TempDir()
	chdirForTest(t, dir)
	const original = "project: k8s-assistant\nstatus: in progress\nnext: add file editing\n"
	const expected = "project: k8s-assistant\nstatus: active\nowner: Rodrigo\nnext: add file editing\n"
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte(original), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}
	if err := os.Chmod(filepath.Join(dir, "notes.txt"), 0o640); err != nil {
		t.Fatalf("os.Chmod() error = %v", err)
	}

	replacements := []FileReplacement{
		{OldText: "status: in progress", NewText: "status: active"},
		{OldText: "next: add file editing", NewText: "owner: Rodrigo\nnext: add file editing"},
	}
	if err := ModifyFile("notes.txt", replacements); err != nil {
		t.Fatalf("ModifyFile() error = %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "notes.txt"))
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if string(got) != expected {
		t.Fatalf("file content = %q, want %q", got, expected)
	}
	info, err := os.Stat(filepath.Join(dir, "notes.txt"))
	if err != nil {
		t.Fatalf("os.Stat() error = %v", err)
	}
	if got, want := info.Mode().Perm(), os.FileMode(0o640); got != want {
		t.Fatalf("file mode = %04o, want %04o", got, want)
	}
	assertNoModifyTempFiles(t, dir)
}

func TestModifyFileMissingTextLeavesOriginalAndCleansTempFile(t *testing.T) {
	dir := t.TempDir()
	chdirForTest(t, dir)
	const original = "existing content\n"
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte(original), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	replacements := []FileReplacement{{OldText: "missing content", NewText: "replacement"}}
	if err := ModifyFile("notes.txt", replacements); err == nil {
		t.Fatal("ModifyFile() succeeded when old_text was absent")
	}

	got, err := os.ReadFile(filepath.Join(dir, "notes.txt"))
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	if string(got) != original {
		t.Fatalf("file content = %q, want original %q", got, original)
	}
	assertNoModifyTempFiles(t, dir)
}

func TestValidateFileModificationRejectsAmbiguousOldText(t *testing.T) {
	dir := t.TempDir()
	chdirForTest(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("repeat\nrepeat\n"), 0o600); err != nil {
		t.Fatalf("os.WriteFile() error = %v", err)
	}

	err := ValidateFileModification("notes.txt", []FileReplacement{
		{OldText: "repeat", NewText: "changed"},
	})
	if err == nil {
		t.Fatal("ValidateFileModification() succeeded when old_text matched more than once")
	}
}

func assertNoModifyTempFiles(t *testing.T, dir string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("os.ReadDir() error = %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".modify-") {
			t.Errorf("temporary file %q was not cleaned up", entry.Name())
		}
	}
}

func chdirForTest(t *testing.T, dir string) {
	t.Helper()

	originalDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd() error = %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("os.Chdir(%q) error = %v", dir, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalDir); err != nil {
			t.Errorf("os.Chdir(%q) during cleanup error = %v", originalDir, err)
		}
	})
}
