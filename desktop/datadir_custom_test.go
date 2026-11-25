package main

import (
	"testing"
)

// 环境变量是最高优先的数据目录来源。
func TestConfiguredDataDirFromEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("UCGR_DATA_DIR", dir)
	if got := configuredDataDir(); got != dir {
		t.Fatalf("env data dir = %q, want %q", got, dir)
	}
}

// 未指定时返回空串（由 dataDir 走默认 LOCALAPPDATA）。
func TestConfiguredDataDirEmpty(t *testing.T) {
	t.Setenv("UCGR_DATA_DIR", "")
	if got := configuredDataDir(); got != "" {
		t.Fatalf("empty env want empty, got %q", got)
	}
}
