package app

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"douyin/internal/bili"
)

const seasonAsk1965 = "检测到本合集顺序与发布时间不一致，是否按发布时间重排？"

// biliDatedSeason is a 合集 whose episodes came out on the given days, 0 for
// one B站 gives no time for.
func biliDatedSeason(days ...int) *bili.Season {
	sn := biliTestSeason(len(days))
	for i, d := range days {
		if d > 0 {
			sn.Episodes[i].PubDate = time.Date(2026, 12, d, 20, 0, 0, 0, time.Local)
		}
	}
	return sn
}

// stepTo1965 presses 下一集 and waits for the video it should go to.
func stepTo1965(t *testing.T, a *app, tt *ui.Tester, bvid string) {
	t.Helper()
	tt.Key(0, ui.KeyN)
	waitBiliEpisode(t, a, tt, bvid)
	tt.Frame()
	if tt.HasText(seasonAsk1965) {
		t.Fatalf("asked again at %s", bvid)
	}
}

// #1965: a 合集 out of order of publish time asks once whether to sort it. 是
// has 下一集 and 连播 go by publish time; 选集 goes back to B站's order.
func TestBiliSeasonByPublishTime1965(t *testing.T) {
	t.Parallel()
	sn := biliDatedSeason(4, 1, 3, 2)
	for i, ep := range biliTestSeason(60).Episodes[4:] { // long enough for the side panel's list to scroll
		ep.PubDate = time.Date(2027, 1, 1+3*(i^1), 20, 0, 0, 0, time.Local) // each pair the wrong way round
		sn.Episodes = append(sn.Episodes, ep)
	}
	a, tt := biliCollectionApp(t, sn, 1, 1) // opened at the oldest
	a.biliAutoNext = true
	if !tt.HasText(seasonAsk1965) {
		t.Fatalf("not asked: %q", tt.Texts())
	}
	click(t, tt, "是，重排")
	tt.Frame()
	if tt.HasText(seasonAsk1965) {
		t.Fatal("still asking after 是")
	}
	stepTo1965(t, a, tt, "BV1season0004") // the 2nd of December

	vp := a.bili.player.pl.vp.(*fakeHGVideoPlayer)
	vp.setPos(vp.Duration())
	tt.Frame()
	waitBiliEpisode(t, a, tt, "BV1season0003") // 连播 to the 3rd
	tt.Frame()
	if tt.HasText(seasonAsk1965) {
		t.Fatal("asked again after 连播")
	}

	click(t, tt, "选集列表")
	tt.Frame()
	click(t, tt, "恢复原序")
	tt.Frame()
	stepTo1965(t, a, tt, "BV1season0004") // after it in B站's order
	a.bili.player.drawerOpen, a.bili.player.drawerTab = true, biliDrawerTabParts
	tt.Move(10, 300)
	tt.Advance(time.Second)
	tt.Frame()
	click(t, tt, "按发布时间") // the side panel's
	tt.Frame()
	stepTo1965(t, a, tt, "BV1season0003")

	a.biliPlaySeasonEpisodeFor(a.bili.player, sn.Episodes[40])
	waitBiliEpisode(t, a, tt, "BV1season0041")
	tt.Frame()
	tt.Frame()
	click(t, tt, "恢复原序") // in reach far down the list
	tt.Frame()
	if a.bili.player.season.byDate {
		t.Fatal("恢复原序 in the side panel did nothing")
	}
}

func TestBiliSeasonOrderKept1965(t *testing.T) {
	t.Parallel()
	for _, answer := range []string{"否，保持原序", ""} {
		a, tt := biliCollectionApp(t, biliDatedSeason(5, 1, 9, 3), 0, 1)
		if !tt.HasText(seasonAsk1965) {
			t.Fatalf("not asked: %q", tt.Texts())
		}
		if answer == "" {
			tt.Key(0, ui.KeyEscape)
		} else {
			click(t, tt, answer)
		}
		tt.Frame()
		stepTo1965(t, a, tt, "BV1season0002")
		stepTo1965(t, a, tt, "BV1season0003")
	}
}

// Nothing is asked of a 合集 in order, of one with a time missing, or over a
// 播放列表, which has its own order.
func TestBiliSeasonOrderNotAsked1965(t *testing.T) {
	t.Parallel()
	for name, sn := range map[string]*bili.Season{
		"in order": biliDatedSeason(1, 2, 2, 3), "no time": biliDatedSeason(5, 0, 9, 3),
	} {
		_, tt := biliCollectionApp(t, sn, 0, 1)
		if tt.HasText(seasonAsk1965) {
			t.Errorf("%s: asked", name)
		}
		click(t, tt, "选集列表")
		tt.Frame()
		if tt.HasText("按发布时间") {
			t.Errorf("%s: offers another order", name)
		}
	}

	sn := biliDatedSeason(5, 1, 9, 3)
	a, tt := biliCollectionApp(t, sn, 0, 1)
	click(t, tt, "否，保持原序")
	clear(a.biliSeasonByDate)
	var items []bili.Video
	for _, ep := range sn.Episodes {
		items = append(items, bili.Video{AID: ep.AID, BVID: ep.BVID, CID: ep.CID, Title: ep.Title, Duration: time.Minute})
	}
	a.biliOpenCollectionPlaylist(bili.Collection{ID: 7, Title: "跑跑合集"}, items, 1, biliPlayOrderSeq)
	waitBiliEpisode(t, a, tt, "BV1season0002")
	tt.Frame()
	if tt.HasText(seasonAsk1965) {
		t.Error("asked over a 播放列表")
	}
}

// #2124: a 合集 with one episode out of place, or newest first, is not worth a
// question, and the order can still be chosen in 选集.
func TestBiliSeasonMostlyInOrderNotAsked2124(t *testing.T) {
	t.Parallel()
	for name, sn := range map[string]*bili.Season{
		"one out of place": biliDatedSeason(1, 3, 5, 7, 2, 9, 11, 13), "newest first": biliDatedSeason(9, 6, 3),
		"same batch": biliDatedSeason(2, 1, 2, 1),
	} {
		_, tt := biliCollectionApp(t, sn, 0, 1)
		if tt.HasText(seasonAsk1965) {
			t.Errorf("%s: asked", name)
		}
		click(t, tt, "选集列表")
		tt.Frame()
		if !tt.HasText("按发布时间") {
			t.Errorf("%s: the order cannot be chosen", name)
		}
	}
}

// #2124: the answer for a 合集 outlasts a restart, and 设置 stops the question.
func TestBiliSeasonAnswerKeptAndSwitch2124(t *testing.T) {
	t.Parallel()
	sn := biliDatedSeason(5, 1, 9, 3)
	a, tt := biliCollectionApp(t, sn, 0, 1)
	click(t, tt, "是，重排")
	tt.Frame()

	b, bt := biliCollectionApp(t, sn, 0, 1)
	reopen := func(at int) {
		t.Helper()
		ep := sn.Episodes[at]
		b.biliOpenVideoInMain(bili.Video{BVID: ep.BVID, Title: ep.Title}, 0, nil, true)
		waitBiliEpisode(t, b, bt, ep.BVID)
		bt.Frame()
		bt.Frame()
	}
	shot := func(name string) {
		if dir := os.Getenv("NOTE_SHOT"); dir != "" {
			bt.Advance(time.Second)
			var buf bytes.Buffer
			if err := png.Encode(&buf, bt.Image()); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, name+".png"), buf.Bytes(), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	b.settingsFile, b.biliSeasonByDate = a.settingsFile, nil // as launched again
	reopen(1)
	if bt.HasText(seasonAsk1965) || !b.bili.player.season.byDate {
		t.Fatalf("after a restart: asked %v, by date %v", bt.HasText(seasonAsk1965), b.bili.player.season.byDate)
	}

	clear(b.biliSeasonByDate)
	reopen(2)
	if !bt.HasText(seasonAsk1965) {
		t.Fatal("a 合集 not chosen for is not asked about")
	}
	shot("dialog")
	click(t, bt, "否，保持原序")
	b.openModeSettings(modeBili)
	bt.Frame()
	bt.Scroll(720, 500, 0, 420)
	bt.Frame()
	shot("settings")
	clickScrolled(t, bt, "合集顺序错乱时询问重排开关")
	flushTestSettings(t, b)
	c := withRoots(&app{volume: 1, pages: []*page{stub("推荐", 1)}})
	c.loadSettings(b.settingsFile)
	if !c.settingsSave.biliSeasonNoAsk {
		t.Fatal("the switch is not saved")
	}
	b.settingsOpen = false
	clear(b.biliSeasonByDate)
	reopen(3)
	if bt.HasText(seasonAsk1965) {
		t.Fatal("asked with the question off")
	}
}
