// Package cctvlive serves the built-in MyCCTV plugin's requests for what only
// the official sites' scripts can give: 央视频's play URLs, and 荔枝网's lists,
// guide and play URLs. The desktop and the mobile core each run the scripts in
// a WebView of their own, as a Source.
package cctvlive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Line is one quality of a 央视频 channel.
type Line struct {
	Defn  string `json:"defn"`
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Source runs the sites' scripts.
type Source interface {
	// Healthy tells whether the scripts can run here at all.
	Healthy(ctx context.Context) bool
	ResolveYSP(ctx context.Context, pid, streamID string, defns []string) ([]Line, error)
	GDTVList(ctx context.Context, category int) (json.RawMessage, error)
	GDTVEPG(ctx context.Context, pks []int, begin, end string) (json.RawMessage, error)
	GDTVRadio(ctx context.Context, pk int) (string, error)
	GDTVStream(ctx context.Context, pk int) (string, error)
}

// ParseYSPLines reads what window.__yspResolveAll answered.
func ParseYSPLines(reply []byte) ([]Line, error) {
	var payload struct {
		Lines []Line `json:"lines"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(reply, &payload); err != nil {
		return nil, fmt.Errorf("ysp live resolve: %w", err)
	}
	if len(payload.Lines) == 0 {
		if payload.Error != "" {
			return nil, errors.New(payload.Error)
		}
		return nil, errors.New("该频道暂无可用直播流")
	}
	return payload.Lines, nil
}

// defaultTimeout bounds a request whose context has no deadline of its own.
const defaultTimeout = 45 * time.Second

func isNumericToken(s string, maxLen int) bool {
	if s == "" || len(s) > maxLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func validBridgeDate(s string) bool {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if i == 4 || i == 7 {
			continue
		}
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func beijingDateOffset(days int) string {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	return time.Now().In(loc).AddDate(0, 0, days).Format("2006-01-02")
}

// Serve answers one request to plugin.CCTVLiveBridgeBaseURL from src.
func Serve(ctx context.Context, src Source, method, rawURL string, body []byte) (int, []byte, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return http.StatusBadRequest, nil, errors.New("invalid bridge URL")
	}
	bctx := ctx
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		bctx, cancel = context.WithTimeout(ctx, defaultTimeout)
		defer cancel()
	}

	switch u.Path {
	case "/health":
		if !src.Healthy(bctx) {
			return http.StatusServiceUnavailable, nil, errors.New("cctv live bridge unavailable")
		}
		return http.StatusOK, []byte(`{"ok":true}`), nil

	case "/ysp/resolve":
		if method != http.MethodPost {
			return http.StatusMethodNotAllowed, nil, errors.New("method not allowed")
		}
		var req struct {
			PID      string   `json:"pid"`
			StreamID string   `json:"streamId"`
			Defns    []string `json:"defns"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			return http.StatusBadRequest, nil, errors.New("invalid request body")
		}
		if !isNumericToken(req.PID, 20) || !isNumericToken(req.StreamID, 20) {
			return http.StatusBadRequest, nil, errors.New("invalid pid or streamId")
		}
		if len(req.Defns) == 0 {
			req.Defns = []string{"fhd", "shd", "hd"}
		}
		lines, err := src.ResolveYSP(bctx, req.PID, req.StreamID, req.Defns)
		if err != nil {
			return 0, nil, err
		}
		out, err := json.Marshal(map[string]any{"lines": lines})
		return http.StatusOK, out, err

	case "/gdtv/list":
		cat, _ := strconv.Atoi(u.Query().Get("category"))
		if cat < 0 || cat > 10 {
			return http.StatusBadRequest, nil, errors.New("invalid category")
		}
		raw, err := src.GDTVList(bctx, cat)
		if err != nil {
			return 0, nil, err
		}
		return http.StatusOK, raw, nil

	case "/gdtv/epg":
		if method != http.MethodPost {
			return http.StatusMethodNotAllowed, nil, errors.New("method not allowed")
		}
		var req struct {
			PKs   []int  `json:"pks"`
			Begin string `json:"begin"`
			End   string `json:"end"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			return http.StatusBadRequest, nil, errors.New("invalid request body")
		}
		if len(req.PKs) == 0 {
			return http.StatusOK, []byte(`{}`), nil
		}
		if len(req.PKs) > 40 {
			req.PKs = req.PKs[:40]
		}
		cleanPKs := make([]int, 0, len(req.PKs))
		for _, pk := range req.PKs {
			if pk > 0 {
				cleanPKs = append(cleanPKs, pk)
			}
		}
		if !validBridgeDate(req.Begin) || !validBridgeDate(req.End) {
			req.Begin = beijingDateOffset(0)
			req.End = beijingDateOffset(1)
		}
		raw, err := src.GDTVEPG(bctx, cleanPKs, strings.TrimSpace(req.Begin), strings.TrimSpace(req.End))
		if err != nil {
			return 0, nil, err
		}
		return http.StatusOK, raw, nil

	case "/gdtv/stream":
		if method != http.MethodPost {
			return http.StatusMethodNotAllowed, nil, errors.New("method not allowed")
		}
		var req struct {
			PK    int  `json:"pk"`
			Radio bool `json:"radio"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.PK <= 0 {
			return http.StatusBadRequest, nil, errors.New("invalid pk")
		}
		var streamURL string
		if req.Radio {
			streamURL, err = src.GDTVRadio(bctx, req.PK)
		} else {
			streamURL, err = src.GDTVStream(bctx, req.PK)
		}
		if err != nil {
			return 0, nil, err
		}
		out, err := json.Marshal(map[string]string{"url": streamURL})
		return http.StatusOK, out, err
	}

	return http.StatusNotFound, nil, errors.New("unknown bridge endpoint")
}
