package panel

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/misakano7545/workbuddy2api-panel/internal/pool"
)

// TestUpdateEndpointsRemoved 更新相关面板接口已整体移除：带鉴权访问应落到 404，
// 不存在残留的更新检查/安装/探测入口。
func TestUpdateEndpointsRemoved(t *testing.T) {
	p := newTestPanel()
	for _, endpoint := range []struct{ method, path string }{
		{http.MethodGet, "/panel/api/update"},
		{http.MethodPost, "/panel/api/update/check"},
		{http.MethodPost, "/panel/api/update/install"},
		{http.MethodPost, "/panel/api/update/probe"},
	} {
		req := httptest.NewRequest(endpoint.method, endpoint.path, nil)
		req.Header.Set("Authorization", "Bearer test-key")
		rec := httptest.NewRecorder()
		p.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s: got %d, want 404", endpoint.method, endpoint.path, rec.Code)
		}
	}
}

// TestOverviewHasNoUpdatePayload overview 不再透出 update/Release 状态，只保留版本号展示。
func TestOverviewHasNoUpdatePayload(t *testing.T) {
	pl := pool.New("")
	defer pl.Close()
	p := New(Config{Version: "v2026.12.18.1200", APIKey: "test-key", Pool: pl})
	req := httptest.NewRequest(http.MethodGet, "/panel/api/overview", nil)
	req.Header.Set("Authorization", "Bearer test-key")
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("overview status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if _, ok := payload["update"]; ok {
		t.Fatalf("overview 不应再包含 update 字段: %s", rec.Body.String())
	}
	if payload["version"] != "v2026.12.18.1200" {
		t.Fatalf("overview.version=%v", payload["version"])
	}
}

// TestPanelAssetsHaveNoUpdateUI 前端资源里不再包含「版本与更新」卡片、更新按钮或更新 API 调用。
func TestPanelAssetsHaveNoUpdateUI(t *testing.T) {
	p := newTestPanel()
	rec := httptest.NewRecorder()
	p.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panel/app.js", nil))
	app := rec.Body.String()
	for _, bad := range []string{"update/check", "update/install", "update/probe", "renderUpdateStatus", "btnUpdateCheck", "navUpdate"} {
		if strings.Contains(app, bad) {
			t.Errorf("app.js 仍包含更新逻辑 %q", bad)
		}
	}
	rec = httptest.NewRecorder()
	p.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panel/", nil))
	html := rec.Body.String()
	for _, bad := range []string{"版本与更新", "检查更新", "测试连通性", "自动更新", "updateNote", "navUpdate"} {
		if strings.Contains(html, bad) {
			t.Errorf("index.html 仍包含更新界面 %q", bad)
		}
	}
}
