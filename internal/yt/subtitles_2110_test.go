package yt

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type captionsTransport func(*http.Request) (*http.Response, error)

func (f captionsTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// MWEB, which the desktop plays from, gives a caption's address without its
// host (#2110).
func TestMWEBCaptionsLoad2110(t *testing.T) {
	answer := func(r *http.Request) string {
		switch {
		case r.URL.Path == "/youtubei/v1/player":
			return `{"captions":{"playerCaptionsTracklistRenderer":{"captionTracks":[{"baseUrl":"/api/timedtext?v=BbhcHbI4l7M&lang=en","languageCode":"en","kind":"asr"}]}}}`
		case r.URL.Host == "www.youtube.com" && r.URL.Path == "/api/timedtext":
			return `{"events":[{"tStartMs":0,"dDurationMs":1000,"segs":[{"utf8":"Hello"}]}]}`
		}
		return ""
	}
	c := New(Config{PureWeb: true, ProfileDir: t.TempDir(), HTTPClient: &http.Client{Transport: captionsTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(answer(r))), Request: r}, nil
	})}})
	ws, err := c.mwebPlayer(t.Context(), "BbhcHbI4l7M", defaultMwebClientVersion, "", 0, "", true)
	if err != nil || len(ws.Subtitles) != 1 {
		t.Fatalf("tracks = %+v, %v", ws, err)
	}
	if cues, err := c.FetchSubtitles(t.Context(), ws.Subtitles[0]); err != nil || len(cues) != 1 || cues[0].Text != "Hello" {
		t.Fatalf("captions = %+v, %v", cues, err)
	}
}
