package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"douyin/internal/cctvlive"
	"douyin/internal/media"
	"douyin/internal/plugin"
)

// The app has one WebView, and each of these pages takes it from the one
// before. Only 央视频's play URLs need the site's own page; the rest run in blank
// pages holding just the site's scripts, which are back in under a second.
const (
	yspBlankPage  = "https://www.yangshipin.cn/"
	gdtvBlankPage = "https://www.gdtv.cn/"
)

// cctvHealthTimeout is less than the plugin waits for /health.
const cctvHealthTimeout = 2 * time.Second

// loadSiteScripts is a function that runs, in order, the scripts of page whose
// address contains part: the addresses change with each of the site's releases.
const loadSiteScripts = `(async (page, part) => {
  const html = await (await fetch(page)).text();
  const srcs = [...new DOMParser().parseFromString(html, 'text/html').scripts].map((s) => s.src).filter((s) => s.includes(part));
  if (!srcs.length) throw new Error('cctv live: no ' + part + ' at ' + page);
  for (const src of srcs) {
    await new Promise((resolve, reject) => {
      const s = document.createElement('script');
      s.src = src;
      s.onload = resolve;
      s.onerror = () => { s.remove(); reject(new Error('cctv live: script did not load: ' + src)); };
      document.head.appendChild(s);
    });
  }
})`

// gdtvReady leaves window.__gdtvLiveApi on gdtvBlankPage.
const gdtvReady = `if (!window.__gdtvLiveApi) {
  await ` + loadSiteScripts + `('` + gdtvBlankPage + `', '/platforms/gdtv/js/');
  ` + cctvlive.GDTVInstall + `;
}
`

// gdtvTVNode is the CDN node a TV channel's address is signed for. The site's
// socket class negotiates it; the address plays on after the socket closes.
const gdtvTVNode = `const api = window.__gdtvReq(48);
const id = Object.keys(window.__gdtvReq.m).find((k) => String(window.__gdtvReq.m[k]).includes('getwsparam'));
if (!id) throw new Error('gdtv socket module missing');
let socket;
const node = await new Promise((resolve, reject) => {
  const failed = () => reject(new Error('荔枝网线路协商失败，请稍后重试'));
  setTimeout(failed, 10000);
  socket = new (window.__gdtvReq(id).default)({
    socketUrl: 'wss://tcdn-ws.itouchtv.cn:3800/connect',
    msgListener: { onMessage: () => { if (socket.wsnode) resolve(socket.getNode().node); }, onError: failed },
    fetchTvTCDN: async () => ({ data: await api.getTcdnNode({}) }),
  });
  socket.start();
}).finally(() => { if (socket.socketTask) socket.close(); });
`

// cmgReady leaves window.__yspCMGDec on yspBlankPage.
const cmgReady = `if (!window.__yspCMGDec) {
  await ` + loadSiteScripts + `('` + cctvlive.YSPPageURL + `', 'cmg.worker.js');
  const M = CMGDecModule();
  await new Promise((resolve, reject) => {
    M.then(() => resolve());
    setTimeout(() => reject(new Error('ysp CMG runtime init timeout')), 20000);
  });
` + cctvlive.CMGDecryptJS + `}
`

// installCCTVLive has the MyCCTV plugin and the media proxy use the app's
// WebView, until the returned function is called.
func (c *Core) installCCTVLive() (remove func()) {
	removeBridge := plugin.SetCCTVLiveBridgeHandler(func(ctx context.Context, method, rawURL string, body []byte) (int, []byte, error) {
		return cctvlive.Serve(ctx, bridgeCCTVLive{c.env}, method, rawURL, body)
	})
	removeCMG := media.SetCMGDecryptNals(c.env.bridge.decryptCMG)
	return func() {
		removeBridge()
		removeCMG()
	}
}

// bridgeCCTVLive is the cctvlive.Source of the app's WebView.
type bridgeCCTVLive struct{ e *env }

// Healthy is false with no app connected, as on the web edition, and where the
// WebView is missing or too old for the scripts.
func (s bridgeCCTVLive) Healthy(ctx context.Context) bool {
	if !s.e.bridge.Connected() {
		return false
	}
	if s.e.webviewRunsWasm.Load() {
		return true
	}
	ctx, cancel := context.WithTimeout(ctx, cctvHealthTimeout)
	defer cancel()
	_, err := bridgeEval(ctx, s.e.bridge, gdtvBlankPage, "return typeof WebAssembly.instantiate;", true)
	if err == nil {
		s.e.webviewRunsWasm.Store(true)
	}
	return err == nil || webviewFaultOf(err) == webviewHiccup
}

func (s bridgeCCTVLive) ResolveYSP(ctx context.Context, pid, streamID string, defns []string) ([]cctvlive.Line, error) {
	args, _ := json.Marshal(defns)
	js := cctvlive.YSPResolveJS + fmt.Sprintf("return JSON.parse(await window.__yspResolveAll(%q, %q, %s));", pid, streamID, args)
	r, err := s.e.bridge.evalPage(ctx, webPage{URL: cctvlive.YSPPageURL, Desktop: true}, js)
	// The site's page goes on playing its own channel. The decryptor's takes its
	// place, ready for the first segment.
	go func() {
		if _, err := s.e.bridge.decryptCMG(nil); err != nil {
			log.Printf("cctv live: CMG module not ready: %v", err)
		}
	}()
	if err != nil {
		return nil, err
	}
	return cctvlive.ParseYSPLines(r.Value)
}

// gdtv runs js on 荔枝网's blank page.
func (s bridgeCCTVLive) gdtv(ctx context.Context, js string) (json.RawMessage, error) {
	r, err := bridgeEval(ctx, s.e.bridge, gdtvBlankPage, gdtvReady+js, true)
	return r.Value, err
}

func (s bridgeCCTVLive) GDTVList(ctx context.Context, category int) (json.RawMessage, error) {
	return s.gdtv(ctx, fmt.Sprintf("return JSON.parse(await window.__gdtvLiveApi.list(%d));", category))
}

func (s bridgeCCTVLive) GDTVEPG(ctx context.Context, pks []int, begin, end string) (json.RawMessage, error) {
	args, _ := json.Marshal(pks)
	return s.gdtv(ctx, fmt.Sprintf("return JSON.parse(await window.__gdtvLiveApi.epgBatch(%s, %q, %q));", args, begin, end))
}

func (s bridgeCCTVLive) GDTVRadio(ctx context.Context, pk int) (string, error) {
	return s.gdtvURL(ctx, fmt.Sprintf("return JSON.parse(await window.__gdtvLiveApi.radioUrl(%d));", pk))
}

func (s bridgeCCTVLive) GDTVStream(ctx context.Context, pk int) (string, error) {
	return s.gdtvURL(ctx, gdtvTVNode+fmt.Sprintf("return JSON.parse(await window.__gdtvLiveApi.radioUrl(%d, node));", pk))
}

func (s bridgeCCTVLive) gdtvURL(ctx context.Context, js string) (string, error) {
	raw, err := s.gdtv(ctx, js)
	if err != nil {
		return "", err
	}
	var r struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return "", err
	}
	if r.URL == "" {
		return "", errors.New("荔枝网频道暂未获取到播放地址，请稍后重试")
	}
	return r.URL, nil
}

// decryptCMG decrypts the slices of 央视频's live streams in the app's WebView.
// With no nals it only readies the module.
func (b *bridge) decryptCMG(nals [][]byte) ([][]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cctvH5ETimeout)
	defer cancel()
	js := cmgReady + fmt.Sprintf("return JSON.parse(window.__yspCMGDec(%q));", media.H5EPayload(nals))
	r, err := bridgeEval(ctx, b, yspBlankPage, js, true)
	if err != nil {
		return nil, err
	}
	return media.ParseH5EReply(r.Value, len(nals))
}
