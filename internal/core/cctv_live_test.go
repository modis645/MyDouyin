package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket/wsjson"

	"douyin/internal/cctvlive"
	"douyin/internal/media"
	"douyin/internal/plugin"
)

// startCCTVLiveCore starts a core with the MyCCTV plugin and an app whose
// WebView gives answer's value, or error text, for the page and script asked.
func startCCTVLiveCore(t *testing.T, answer func(page, js string) (value, errText string)) *Core {
	t.Helper()
	t.Cleanup(func() { media.SetH5EDecryptNals(nil) })
	c := startCore(t, Config{})
	bundle, _ := plugin.BuiltinBundle("cctv")
	if _, err := c.plugins.Install(bundle); err != nil {
		t.Fatal(err)
	}
	c.syncPluginModes()
	conn := dialWS(t, c, "/api/v1/native/bridge")
	go func() {
		for {
			var req bridgeRequest
			if wsjson.Read(context.Background(), conn, &req) != nil {
				return
			}
			p := req.Params.(map[string]any)
			page := p["url"].(string)
			if p["blank"] == true {
				page = "blank:" + page
			}
			if p["desktop"] == true {
				page = "desktop:" + page
			}
			reply := map[string]any{"id": req.ID}
			if value, errText := answer(page, p["js"].(string)); errText != "" {
				reply["error"] = errText
			} else {
				reply["result"] = map[string]any{"value": value, "cookies": []string{}}
			}
			_ = wsjson.Write(context.Background(), conn, reply)
		}
	}()
	for deadline := time.Now().Add(3 * time.Second); !c.env.bridge.Connected(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("bridge did not connect")
		}
	}
	return c
}

func TestCCTVExtendedChannelsInTheAppsWebView(t *testing.T) {
	var cmgReadied atomic.Bool
	payload := regexp.MustCompile(`window\.__yspCMGDec\("([A-Za-z0-9+/=]*)"\)`)
	c := startCCTVLiveCore(t, func(page, js string) (string, string) {
		switch {
		case page == "desktop:"+cctvlive.YSPPageURL && strings.Contains(js, `__yspResolveAll("600002475", "2024054803", ["fhd","shd","hd"])`):
			return `{"lines":[{"defn":"fhd","label":"央视频 · 蓝光","url":"https://x.ysp.cctv.cn/1_web.m3u8"}],"error":""}`, ""
		case page == "blank:"+yspBlankPage && payload.MatchString(js):
			b, _ := base64.StdEncoding.DecodeString(payload.FindStringSubmatch(js)[1])
			if len(b) == 0 {
				cmgReadied.Store(true)
				return `[]`, ""
			}
			out, _ := json.Marshal([][]byte{append([]byte("clear "), b[4:]...)})
			return string(out), ""
		case page != "blank:"+gdtvBlankPage:
		case strings.Contains(js, "WebAssembly.instantiate"):
			return `"function"`, ""
		case strings.Contains(js, "__gdtvLiveApi.list(0)"):
			return `[{"pk":44,"name":"广东珠江"}]`, ""
		case strings.Contains(js, "__gdtvLiveApi.list(1)"):
			return `[{"pk":85,"name":"广东新闻广播"}]`, ""
		case strings.Contains(js, "__gdtvLiveApi.epgBatch("):
			return `{}`, ""
		case strings.Contains(js, "__gdtvLiveApi.radioUrl(85)"):
			return `{"url":"https://rlizhi.gdtv.cn/audio/fm914.m3u8"}`, ""
		case strings.Contains(js, "getwsparam") && strings.Contains(js, "__gdtvLiveApi.radioUrl(44, node)"):
			return `{"url":"https://tcdn.itouchtv.cn/live/gdzj.m3u8?t_token=1"}`, ""
		}
		return "", "unexpected call at " + page
	})

	for channel, id := range map[string]string{"gd": "gd-44", "radio": "gd-85", "weishi": "ysp-600002475"} {
		var page FeedPage
		call(t, c, "GET", "/api/v1/modes/cctv/feed?channel="+channel, nil, &page)
		found := false
		for _, card := range page.Items {
			found = found || card.ID == id && card.Source == "cctv"
		}
		if !found {
			t.Errorf("channel %s has no %s: %+v", channel, id, page.Items)
		}
	}

	src := bridgeCCTVLive{c.env}
	for _, r := range []struct{ path, body, want string }{
		{"/health", "", `{"ok":true}`},
		{"/gdtv/list?category=0", "", "广东珠江"},
		{"/gdtv/stream", `{"pk":44}`, "gdzj.m3u8"},
		{"/gdtv/stream", `{"pk":85,"radio":true}`, "fm914.m3u8"},
		{"/ysp/resolve", `{"pid":"600002475","streamId":"2024054803"}`, "1_web.m3u8"},
	} {
		method := http.MethodGet
		if r.body != "" {
			method = http.MethodPost
		}
		st, out, err := cctvlive.Serve(context.Background(), src, method, plugin.CCTVLiveBridgeBaseURL+r.path, []byte(r.body))
		if err != nil || st != http.StatusOK || !strings.Contains(string(out), r.want) {
			t.Errorf("%s %s = %d %s, %v", r.path, r.body, st, out, err)
		}
	}

	// The decryptor's page takes the place of the site's, whose player runs on.
	for deadline := time.Now().Add(3 * time.Second); !cmgReadied.Load(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the CMG module was not readied after a resolve")
		}
	}
	out, err := c.env.bridge.decryptCMG([][]byte{[]byte("slice")})
	if err != nil || len(out) != 1 || string(out[0]) != "clear slice" {
		t.Fatalf("decryptCMG = %q, %v", out, err)
	}
}

// A device whose WebView cannot run the sites' scripts keeps the satellite
// channels of the user's own live lists.
func TestCCTVLiveIsUnhealthyWithoutAUsableWebView(t *testing.T) {
	c := startCCTVLiveCore(t, func(string, string) (string, string) {
		return "", "当前设备系统 WebView 版本过低（Chrome 52，需要 66 以上）"
	})
	if (bridgeCCTVLive{c.env}).Healthy(context.Background()) {
		t.Fatal("healthy on a WebView too old for the scripts")
	}
	c.env.bridge = &bridge{}
	if (bridgeCCTVLive{c.env}).Healthy(context.Background()) {
		t.Fatal("healthy with no app connected")
	}
}

// A core that stops takes back its own hooks, not those of one started since.
func TestStoppedCoreLeavesAnothersCCTVLiveHooks(t *testing.T) {
	first := startCore(t, Config{})
	second := startCore(t, Config{})
	first.Stop()
	if !media.CMGAvailable() {
		t.Fatal("stopping one core cleared the other's CMG decryptor")
	}
	second.Stop()
	if media.CMGAvailable() {
		t.Fatal("the CMG decryptor outlived its core")
	}
}
