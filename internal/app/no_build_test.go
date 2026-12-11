package app

import (
	"context"
	"errors"
	"testing"
)

// TestOMFGSelfUpdateDisabled 确认任何版本号都按 managed 运行，在线更新不能替换本 fork 的可执行文件
func TestOMFGSelfUpdateDisabled(t *testing.T) {
	if managedBy == "" {
		t.Fatal("expected managedBy to be set so online update stays managed")
	}
	for _, version := range []string{"v9.9.9", "v0.4.0", "v0.4.1-0.20261212000000-0123456789ab", "(devel)"} {
		if mode := updateMode(version); mode != "managed" {
			t.Fatalf("expected updateMode(%q) to be managed, got %q", version, mode)
		}
	}
	updater := newSelfUpdater("v9.9.9", "", nil, nil, func() { t.Fatal("restart must not run") })
	_, err := updater.ApplyUpdate(context.Background())
	var conflict updateConflictError
	if !errors.As(err, &conflict) {
		t.Fatalf("expected ApplyUpdate to refuse with a conflict, got %v", err)
	}
}
