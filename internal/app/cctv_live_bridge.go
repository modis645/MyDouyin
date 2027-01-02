package app

import (
	"context"
	"encoding/json"
	"sync"

	"douyin/internal/cctvlive"
	"douyin/internal/media"
	"douyin/internal/plugin"
)

var installCMGHookOnce sync.Once

func (a *app) installCCTVLiveSources() {
	cctvYSP.bindApp(a)
	cctvGDTv.bindApp(a)
	installCMGHookOnce.Do(func() {
		media.SetCMGDecryptNals(cctvYSP.decrypt)
	})
	plugin.SetCCTVLiveBridgeHandler(a.handleCCTVLiveBridge)
}

func (a *app) handleCCTVLiveBridge(ctx context.Context, method, rawURL string, body []byte) (int, []byte, error) {
	return cctvlive.Serve(ctx, desktopCCTVLive{}, method, rawURL, body)
}

// desktopCCTVLive is the cctvlive.Source of the app's hidden WebViews.
type desktopCCTVLive struct{}

func (desktopCCTVLive) Healthy(context.Context) bool { return true }

func (desktopCCTVLive) ResolveYSP(ctx context.Context, pid, streamID string, defns []string) ([]cctvlive.Line, error) {
	return cctvYSP.resolveLines(ctx, pid, streamID, defns)
}

func (desktopCCTVLive) GDTVList(ctx context.Context, category int) (json.RawMessage, error) {
	return cctvGDTv.list(ctx, category)
}

func (desktopCCTVLive) GDTVEPG(ctx context.Context, pks []int, begin, end string) (json.RawMessage, error) {
	return cctvGDTv.epgBatch(ctx, pks, begin, end)
}

func (desktopCCTVLive) GDTVRadio(ctx context.Context, pk int) (string, error) {
	return cctvGDTv.resolveRadio(ctx, pk)
}

func (desktopCCTVLive) GDTVStream(ctx context.Context, pk int) (string, error) {
	return cctvGDTv.resolveStream(ctx, pk)
}
