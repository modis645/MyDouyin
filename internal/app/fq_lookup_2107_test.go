package app

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"douyin/internal/fq"
)

type lookupWeb func(*http.Request) (int, string, error)

func (f lookupWeb) RoundTrip(r *http.Request) (*http.Response, error) {
	code, body, err := f(r)
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// A word selected in the reader is looked up from its menu, which still
// copies, and translated from the card; a name is read by its characters, and
// no network says so (#2107).
func TestFQLookup2107(t *testing.T) {
	const bookID, chID = "7200000000000000901", "7200000000000000911"
	text := "二人素有龃龉，见面也不说话。"
	paras := []string{text, "夏侯淳站在门外，踟蹰半晌，终究没有开口。", "第三段。"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/reader/"+chID {
			fmt.Fprint(w, fqReaderHTMLChapter(bookID, chID, "查词之书", "作者", "第一章 查词", "", "", paras, nil))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	for _, mode := range []string{fqPageModeScroll, fqPageModeDouble} {
		t.Run(mode, func(t *testing.T) {
			a, tt := newFQTestApp(t, srv)
			tt.SetSize(1180, 720)
			a.fqPageMode, a.fqTapTurn = mode, fqTapTurnOff
			a.switchMode(modeFanqie)
			a.fqOpenChapter(fq.BuiltinSourceID, bookID, chID, 1)
			waitFQ(t, a, tt, func() bool { return a.fq.reader.chapter != nil }, "chapter load")
			offline := false
			if os.Getenv("DY_LOOKUP_LIVE") == "" {
				a.fq.lookup.http = &http.Client{Transport: lookupWeb(func(r *http.Request) (int, string, error) {
					word, _ := url.PathUnescape(strings.TrimPrefix(r.URL.EscapedPath(), "/uni/"))
					switch {
					case offline:
						return 0, "", errors.New("no route to host")
					case r.URL.Host != "www.moedict.tw":
						return 200, `[["They have long been at odds.","zh-CN"]]`, nil
					case word == "齟齬":
						return 200, `{"heteronyms":[{"pinyin":"jǔ yǔ","definitions":[{"def":"牙齒上下不整齊。比喻彼此不合。"}]}]}`, nil
					case word == "侯":
						return 200, `{"heteronyms":[{"pinyin":"hóu","definitions":[{"type":"名","def":"姓。"},{"type":"名","def":"古代爵位名。"}]}]}`, nil
					}
					return 404, `{"error":"NotFound"}`, nil
				})}
			}
			for range 3 {
				tt.Frame()
			}
			size := float32(a.fqFontSizeValue())
			pick := func(para string, from, to int, item string) {
				t.Helper()
				var at ui.Rect
				for _, s := range tt.Texts() {
					if strings.Contains(s, para) {
						at, _ = tt.Find(s)
					}
				}
				x, y := at.X+size*(2+float32(from)), at.Y+size*0.9
				tt.Press(x+1, y)
				tt.Move(x+size*float32(to-from)-1, y)
				tt.Release(x+size*float32(to-from)-1, y)
				tt.Frame()
				tt.RightClickAt(x+size*float32(to-from)/2, y)
				if item == "" {
					return
				}
				if err := tt.ChooseMenuItem(item); err != nil {
					t.Fatalf("%s: %v", item, err)
				}
				waitFQ(t, a, tt, func() bool { return a.fq.lookup.text != "" && !a.fq.lookup.busy }, "answer")
				tt.Frame()
				tt.Frame()
			}
			pick(text, 4, 6, "查词 / 释义")
			shot(t, tt, "fq-lookup-"+mode+".png")
			if a.fq.lookup.text != "龃龉" || !tt.HasText("jǔ yǔ") || !tt.HasText("牙齿上下不整齐。比喻彼此不合。") {
				t.Fatalf("looked up %q: %q", a.fq.lookup.text, tt.Texts())
			}
			if err := tt.Click("翻译"); err != nil {
				t.Fatal(err)
			}
			waitFQ(t, a, tt, func() bool { return !a.fq.lookup.busy }, "translation")
			tt.Frame()
			shot(t, tt, "fq-lookup-trans-"+mode+".png")
			if a.fq.lookup.result == "" {
				t.Fatalf("no translation: %q", tt.Texts())
			}
			tt.Key(0, ui.KeyEscape)
			tt.Frame()
			if a.fq.lookup.text != "" || a.fq.top().kind != fqPageReader {
				t.Fatal("Esc did not close the card alone")
			}

			pick("夏侯淳", 0, 3, "查词 / 释义")
			shot(t, tt, "fq-lookup-name-"+mode+".png")
			if !tt.HasText("hóu") {
				t.Fatalf("the name is not read by its characters: %q", tt.Texts())
			}
			if err := tt.Click("关闭"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()

			pick(text, 4, 6, "")
			if err := tt.ChooseMenuItem(tt.Menu()[3]); err != nil {
				t.Fatalf("%v in %q", err, tt.Menu())
			}
			if got := tt.Clipboard(); got != "龃龉" {
				t.Fatalf("copied %q", got)
			}
			if a.fq.lookup.http == nil {
				return
			}
			offline = true
			pick(text, 4, 6, "查词 / 释义")
			if !tt.HasText("查询失败，请检查网络后重试") || !tt.HasText("重试") {
				t.Fatalf("offline says %q", tt.Texts())
			}
		})
	}
}
