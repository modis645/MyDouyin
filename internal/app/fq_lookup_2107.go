package app

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"

	"douyin/internal/hant"
	"douyin/internal/plugin"
	"douyin/internal/yt"
)

// 查词 in MyFanqie's reader (#2107): the text selected is looked up, or
// translated, in a card beside it. The dictionary is 萌典's public one, of
// Taiwan's 《重編國語辭典修訂本》; the translator is the one YouTube's comments
// use, or the user's own.

const (
	fqLookupWordRunes = 8    // a longer selection is no word
	fqLookupTextRunes = 1500 // and this much is translated of a long one
	fqLookupW         = 340
)

type fqLookup struct {
	text    string  // what was selected; "" while the card is closed
	x, y    float32 // where the menu opened, in the window
	gen     int
	trans   bool // 翻译, not 查词
	busy    bool
	err     string
	entries []fqDictEntry
	result  string // the translation

	http *http.Client // test hook; nil for one with the app's proxy
}

// fqDictEntry is a word in one of its readings.
type fqDictEntry struct {
	word, pinyin string
	senses       []string
}

// fqSelected is the text selected in box, a line a paragraph.
func fqSelected(box ui.Element) string {
	var lines []string
	for _, p := range box.SelectedTexts() {
		r := []rune(p.Text)
		lines = append(lines, strings.TrimSpace(string(r[min(p.Start, len(r)):min(p.End, len(r))])))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func fqIsWord(s string) bool {
	return s != "" && len([]rune(s)) <= fqLookupWordRunes && !strings.ContainsFunc(s, func(r rune) bool { return !unicode.Is(unicode.Han, r) })
}

// fqTextMenu is the menu of the text selected in box, its 复制 kept.
func (a *app) fqTextMenu(f *fqApp, box ui.Element) {
	box.ContextMenu(func(m *ui.Menu) {
		text := fqSelected(box)
		look := func(trans bool) {
			b := box.Bounds()
			x, y, _ := box.PointerPosition()
			f.lookup.x, f.lookup.y = b.X+x, b.Y+y
			a.fqLookUp(f, text, trans)
		}
		if m.Item(tl("查词 / 释义")).Disabled(!fqIsWord(text)).Chosen() {
			look(false)
		}
		if m.Item(tl("翻译")).Disabled(text == "").Chosen() {
			look(true)
		}
		m.Separator()
		m.EditItems()
	})
}

// fqLookUp opens the card on text.
func (a *app) fqLookUp(f *fqApp, text string, trans bool) {
	lk := &f.lookup
	lk.gen++
	gen := lk.gen
	lk.text, lk.trans, lk.busy, lk.err, lk.entries, lk.result = text, trans, true, "", nil, ""
	hc := lk.http
	if hc == nil {
		hc = plugin.NewMarketHTTPClient(strings.TrimSpace(a.proxyURL))
	}
	var translate func() (string, error)
	if trans {
		translate = a.fqTranslator(hc, text)
	}
	go func() {
		var entries []fqDictEntry
		var result string
		var err error
		if trans {
			result, err = translate()
		} else {
			entries, err = fqDefine(hc, text)
		}
		a.post(func() {
			if a.fq != f || lk.gen != gen {
				return
			}
			lk.busy, lk.entries, lk.result = false, entries, result
			if err != nil {
				log.Printf("myfanqie: lookup: %v", err)
				lk.err = onOff(trans, "翻译失败，请检查网络后重试", "查询失败，请检查网络后重试")
			}
		})
	}()
}

// fqTranslator translates text, Chinese into English and the rest into
// Chinese, or into the language MyDouyin is shown in where that is another.
func (a *app) fqTranslator(hc *http.Client, text string) func() (string, error) {
	if r := []rune(text); len(r) > fqLookupTextRunes {
		text = string(r[:fqLookupTextRunes])
	}
	source, target := "en", a.ytCommentTarget()
	if uiLang() == langVietnamese {
		target = "vi"
	}
	if yt.IsChinese(text) {
		source = "zh-CN"
		if strings.HasPrefix(target, "zh") {
			target = "en"
		}
	}
	custom, useCustom := a.customTranslation()
	return func() (string, error) {
		svc := yt.New(yt.Config{HTTPClient: hc})
		var cues []yt.SubtitleCue
		for line := range strings.SplitSeq(text, "\n") {
			cues = append(cues, yt.SubtitleCue{Text: line})
		}
		var err error
		if useCustom {
			cues = ytCustomTranslate(svc, custom, cues, target)
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			cues, err = svc.TranslateSubtitlesFrom(ctx, cues, source, target)
		}
		var lines []string
		for _, cue := range cues {
			if s := strings.TrimSpace(cue.Translated); s != "" {
				lines = append(lines, s)
			}
		}
		if len(lines) == 0 {
			return "", cmp.Or(err, errors.New("no translation"))
		}
		return strings.Join(lines, "\n"), nil
	}
}

// fqDefine looks word up. One the dictionary lacks, as a name, is looked up
// character by character, for how to read it.
func fqDefine(hc *http.Client, word string) ([]fqDictEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	entries, err := fqDictWord(ctx, hc, word)
	chars := []rune(word)
	if err != nil || len(entries) > 0 || len(chars) == 1 {
		return entries, err
	}
	each, errs := make([][]fqDictEntry, len(chars)), make([]error, len(chars))
	var wg sync.WaitGroup
	for i, r := range chars {
		wg.Go(func() { each[i], errs[i] = fqDictWord(ctx, hc, string(r)) })
	}
	wg.Wait()
	for _, e := range each {
		entries = append(entries, e...)
	}
	if len(entries) == 0 {
		err = errors.Join(errs...)
	}
	return entries, err
}

// fqDictWord is word as 萌典 has it, none for a word it lacks.
func fqDictWord(ctx context.Context, hc *http.Client, word string) ([]fqDictEntry, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.moedict.tw/uni/"+url.PathEscape(hant.Convert(word)), nil)
	if err != nil {
		return nil, err
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("moedict: HTTP %d", res.StatusCode)
	}
	var d struct {
		Heteronyms []struct {
			Pinyin      string `json:"pinyin"`
			Definitions []struct {
				Type string `json:"type"`
				Def  string `json:"def"`
			} `json:"definitions"`
		} `json:"heteronyms"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&d); err != nil {
		return nil, fmt.Errorf("moedict: %w", err)
	}
	var out []fqDictEntry
	for _, h := range d.Heteronyms {
		e := fqDictEntry{word: word, pinyin: h.Pinyin}
		for _, def := range h.Definitions {
			if def.Def == "" {
				continue
			}
			sense := hant.Simplify(def.Def)
			if def.Type != "" {
				sense = "〔" + hant.Simplify(def.Type) + "〕" + sense
			}
			e.senses = append(e.senses, sense)
		}
		out = append(out, e)
	}
	return out, nil
}

// fqLookupCard shows what was looked up where the menu was opened, kept
// within the reader.
func (a *app) fqLookupCard(c *ui.Context, f *fqApp, rd *fqReaderState, rp fqReaderPalette, room ui.Rect, winW, winH float32) {
	lk := &f.lookup
	x, y := lk.x-room.X, lk.y-room.Y
	scrim := ui.ButtonBase(c.Key("fq-lookup-scrim")).Absolute().Top(0).Left(0).Right(0).Bottom(0).
		ZIndex(55).FocusRing(false).Label(tl("关闭查词"))
	if scrim.Clicked() {
		lk.text = ""
		return
	}
	w := min(fqLookupW, winW-24)
	maxH := min(float32(380), winH-24)
	card := ui.Column(c.Key("fq-lookup")).Absolute().Left(max(12, min(x, winW-w-12))).Width(w).MaxHeight(maxH).
		Radius(14).ZIndex(56).Clip().Background(rp.popover).Border(1, rp.hairline).Shadow(0, 14, 34, -8, rp.shadow)
	if y > winH/2 { // it grows away from the nearer edge, as an answer comes
		card.Bottom(max(12, min(winH-y+14, winH-maxH-12)))
	} else {
		card.Top(max(12, min(y+14, winH-maxH-12)))
	}
	card.Children(func() {
		ui.Row(c.Key("fq-lookup-head")).Shrink(0).Padding(12, 10, 8, 16).Gap(6).AlignItems(ui.Center).Children(func() {
			rawText(c, strings.ReplaceAll(lk.text, "\n", " ")).FontSize(onOff(lk.trans, float32(12.5), 17)).FontWeight(boldWeight(onOff(lk.trans, 500, 700))).
				TextColor(onOff(lk.trans, rp.muted, rp.strong)).SingleLine().Grow(1).Shrink(1).MinWidth(0)
			tab := func(key, label string, trans, live bool) {
				on := lk.trans == trans
				b := ui.ButtonBase(c.Key(key)).Height(26).PaddingX(9).Radius(7).Shrink(0).Center().FocusRing(false).Disabled(!live).Label(tl(label)).Selected(on)
				b.Background(onOff(on, rp.accent.Alpha(0.14), onOff(b.Hovered(), rp.hover, ui.Color{}))).Children(func() {
					ui.Text(c, tl(label)).FontSize(12).FontWeight(boldWeight(600)).TextColor(onOff(on, rp.accent, onOff(live, rp.text, rp.faint))).SingleLine()
				})
				if b.Clicked() && !on {
					a.fqLookUp(f, lk.text, trans)
				}
			}
			tab("fq-lookup-def", "释义", false, fqIsWord(lk.text))
			tab("fq-lookup-trans", "翻译", true, true)
			if iconButton(c.Key("fq-lookup-close"), iconClose, 12, rp.muted, "关闭").Clicked() {
				lk.text = ""
			}
		})
		ui.Box(c).Height(1).Shrink(0).Background(rp.hairline)
		ui.Scroll(c.Key(fmt.Sprintf("fq-lookup-body:%d", lk.gen))).Shrink(1).MinHeight(0).Padding(12, 16, 14, 16).Gap(12).Children(func() {
			switch {
			case lk.busy:
				ui.Text(c, tl(onOff(lk.trans, "翻译中…", "查询中…"))).FontSize(13).TextColor(rp.muted)
			case lk.err != "":
				ui.Text(c, tl(lk.err)).FontSize(13).TextColor(rp.muted)
				if ui.Button(c.Key("fq-lookup-retry"), tl("重试")).Clicked() {
					a.fqLookUp(f, lk.text, lk.trans)
				}
			case lk.trans:
				rawText(c, lk.result).FontSize(14).LineHeight(1.55).TextColor(rp.text).Selectable().SelectionColor(rp.accent.Alpha(0.28))
			case len(lk.entries) == 0:
				ui.Text(c, tl("词典里没有这个词，可以试试翻译")).FontSize(13).TextColor(rp.muted)
			default:
				for i, e := range lk.entries {
					ui.Column(c.Key(i)).Shrink(0).Gap(5).Selectable().SelectionColor(rp.accent.Alpha(0.28)).Children(func() {
						ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
							if e.word != lk.text {
								rawText(c, e.word).FontSize(15).FontWeight(boldWeight(700)).TextColor(rp.strong).SingleLine()
							}
							rawText(c, e.pinyin).FontSize(14).FontWeight(boldWeight(600)).TextColor(rp.accent).SingleLine()
						})
						for j, sense := range e.senses {
							if len(e.senses) > 1 {
								sense = fmt.Sprintf("%d. %s", j+1, sense)
							}
							rawText(c, rd.text(sense)).FontSize(13).LineHeight(1.5).TextColor(rp.text)
						}
					})
				}
				ui.Text(c, tl("释义来自萌典《重编国语辞典修订本》")).FontSize(11).TextColor(rp.faint)
			}
		})
	})
}
