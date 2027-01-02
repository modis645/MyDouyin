package app

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
)

// 设置 → 插件市场 → 来源与更新 installs a third party's .zip picked on this
// computer, as Windows makes them: backslashes in the names, and a BOM at the
// start of manifest.json (#2119). One that is no plugin says so.
func TestImportLocalPluginZip2119(t *testing.T) {
	env := newPluginTestEnv(t)
	a, tt := env.a, env.tt
	pack := func(name string, files map[string]string) string {
		at := filepath.Join(t.TempDir(), name)
		f, err := os.Create(at)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		w := zip.NewWriter(f)
		for name, data := range files {
			part, err := w.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write([]byte(data))
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return at
	}
	var picked string
	old := fqOpenDialogFn
	fqOpenDialogFn = func(mygo.OpenDialogOptions) ([]string, error) { return []string{picked}, nil }
	defer func() { fqOpenDialogFn = old }()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v in %q", label, err, tt.Texts())
		}
		tt.Frame()
	}
	tt.SetSize(1280, 820)
	a.openSettings(settingsPlugins)
	tt.Frame()
	click("来源与更新")
	tt.Frame()
	shot(t, tt, "plugin-import.png")

	picked = pack("notes.zip", map[string]string{"readme.txt": "x"})
	click("导入本地 .zip")
	env.wait(t, "refused", func() bool {
		return tt.HasText("导入插件失败：压缩包里没有 manifest.json，不是 MyDouyin 插件")
	})

	picked = pack("third.zip", map[string]string{
		`third\manifest.json`: "\xef\xbb\xbf" + `{"id":"third2119","name":"第三方测试","version":"1.0.0","entry":"main.js","capabilities":["catalog"]}`,
		`third\main.js`:       "export default { async home() { return [] } }",
	})
	click("导入本地 .zip")
	env.wait(t, "consent", func() bool { return tt.HasText("安装前请确认权限") })
	shot(t, tt, "plugin-import-consent.png")
	click("确认安装")
	if m, ok := a.ensurePluginRegistry().Manifest("third2119"); !ok || m.Version != "1.0.0" {
		t.Fatalf("not installed: %+v, toast %q", m, a.toast)
	}
}
