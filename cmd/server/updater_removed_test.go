package main

import (
	"os"
	"strings"
	"testing"
)

// TestServerEntryHasNoUpdater 自动更新已移除：服务入口不再导入 updater、
// 不再启动后台更新循环，也不再有私有自更新子命令入口。
func TestServerEntryHasNoUpdater(t *testing.T) {
	src, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	all := string(src)
	for _, forbidden := range []string{
		"internal/updater",
		"updater.",
		"HandleSelfUpdate",
		"updateManager",
		"updateSettingsFrom",
	} {
		if strings.Contains(all, forbidden) {
			t.Errorf("main.go 仍包含更新相关引用 %q", forbidden)
		}
	}
}
