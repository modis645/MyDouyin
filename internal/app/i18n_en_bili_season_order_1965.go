package app

var enTextBiliSeasonOrder1965 = map[string]string{
	"检测到本合集顺序与发布时间不一致，是否按发布时间重排？":                              "This collection is not in order of publish time. Sort it by publish time?",
	"只在本机按从早到晚重排，连播也按新顺序；之后可在「选集」里随时切回原序。不想再问可在「设置 → 哔哩哔哩」关闭。": "Sorted oldest first on this device only, and autoplay follows. You can switch back any time in the episode list. To stop being asked, turn it off in Settings → Bilibili.",
	"合集顺序错乱时询问重排":   "Ask to sort collections out of order",
	"合集顺序错乱时询问重排开关": "Ask to sort collections out of order switch",
	"合集的发布时间来回跳时，询问是否按发布时间重排，每个合集只问一次；关闭后保持原序，仍可在「选集」里切换": "When a collection jumps back and forth in publish time, ask once whether to sort it. Off keeps Bilibili's order; you can still switch in the episode list",
	"否，保持原序":      "No, keep the order",
	"是，重排":        "Yes, sort",
	"合集按发布时间排列":   "Collection by publish time",
	"合集按 B 站原序排列": "Collection in Bilibili's order",
	"恢复原序":        "Original order",
	"按发布时间":       "By publish time",
	"现在按发布时间从早到晚排列，点击恢复 B 站的顺序": "Sorted by publish time, oldest first. Click for Bilibili's order",
	"现在是 B 站的顺序，点击按发布时间从早到晚排列":  "In Bilibili's order. Click to sort by publish time, oldest first",
}

func init() { enText = mergeEnText(enText, enTextBiliSeasonOrder1965) }
