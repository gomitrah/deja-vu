package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The Kimi plugin archive is packed during release, so its manifest must be
// pinned and the release workflow must pack it after Pin Windows manifests.
func TestKimiPluginIsPinnedBeforePacking(t *testing.T) {
	if _, ok := targets()[kimiPacked]; !ok {
		t.Fatalf("%s is not in the pinned set", kimiPacked)
	}
	if _, err := os.Stat(filepath.Join("..", "..", kimiPacked)); err != nil {
		t.Fatalf("%s is pinned but not in the repository: %v", kimiPacked, err)
	}

	wf, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(wf)
	pinIdx := strings.Index(text, "- name: Pin Windows manifests")
	packIdx := strings.Index(text, "- name: Pack the Kimi Code plugin")
	if pinIdx < 0 || packIdx < 0 {
		t.Fatalf("missing expected release steps: pinIdx=%d packIdx=%d", pinIdx, packIdx)
	}
	if packIdx < pinIdx {
		t.Fatalf("Pack the Kimi Code plugin (%d) runs before Pin Windows manifests (%d)", packIdx, pinIdx)
	}
}
