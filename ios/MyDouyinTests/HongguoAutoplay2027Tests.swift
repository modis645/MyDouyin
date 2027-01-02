import AVFoundation
import UIKit
import XCTest
@testable import MyDouyin

@MainActor
extension UIViewController {
    /// The row titled `title`, scrolled to the middle.
    func scrollToRow(_ title: String) -> UITableViewCell? {
        guard let table = view.shown(UITableView.self).first else { return nil }
        for section in 0..<table.numberOfSections {
            for index in 0..<table.numberOfRows(inSection: section) {
                table.scrollToRow(at: IndexPath(row: index, section: section), at: .middle, animated: false)
                table.layoutIfNeeded()
                if let cell = table.cellForRow(at: IndexPath(row: index, section: section)), cell.shows(title) { return cell }
            }
        }
        return nil
    }
}

/// #2027: 红果's dramas go on to the next episode by a switch of their own.
@MainActor
final class HongguoAutoplay2027Tests: XCTestCase {
    private var window: UIWindow?
    private var clip: URL?

    override func tearDown() async throws {
        if let clip { try? FileManager.default.removeItem(at: clip) }
        window?.isHidden = true
        window = nil
        MockURLProtocol.reset()
    }

    /// The episode on screen comes to its end.
    private func end(_ feed: ShortFeedViewController) async {
        await waitFor("an episode playing", in: window) { feed.isPlayingOnScreen }
        NotificationCenter.default.post(name: AVPlayerItem.didPlayToEndTimeNotification, object: feed.shownPlayer?.currentItem)
    }

    private func openDrama(_ harness: DouyinHarness) async throws -> ShortFeedViewController {
        MockURLProtocol.route("/api/v1/settings", 200, Data("{}".utf8))
        let file = try await DouyinHarness.clip()
        clip = file
        MockURLProtocol.route("/api/v1/play", 200, Data(#"{"sessionId":"s","source":"hongguo","id":"a","streamUrl":"\#(file.absoluteString)","streamType":"progressive","danmaku":{},"actions":{}}"#.utf8))
        let episodes = (0..<4).map { EpisodeItem(index: $0, id: "ep-\($0)", title: "第\($0 + 1)集", durationSec: 60, isCurrent: $0 == 0, badge: "") }
        let card = harness.drama("a")
        let detail = MediaDetailData(
            card: card, seriesTitle: card.title, seriesMeta: "", studioName: "", description: "", year: "", area: "", tags: [],
            actors: [], castMembers: [], seasons: [], activeSeasonIndex: 0, originalNovelCard: nil,
            routes: [MediaRoute(id: "route-0", name: "选集", qualityHint: "1080P", episodes: episodes)],
            resumeRouteId: "route-0", resumeEpisodeIndex: 0, resumePositionSec: 0,
            collected: false, followed: false, related: [], comments: []
        )
        let feed = ShortFeedViewController(items: [card], kind: .dramaBinge(card: card, detail: detail, startEpisode: 0), embedded: false, store: harness.store, router: harness.router)
        window = harness.show(feed)
        return feed
    }

    func test连播OffLeavesTheDramaGoingOn() async throws {
        let harness = try DouyinHarness()
        harness.store.settings.autoplayNext = false
        let feed = try await openDrama(harness)
        await end(feed)
        await waitFor("the next episode", in: window) { feed.currentPageIndex == 1 }
    }

    func testItsOwnSwitchKeepsTheDramaOnTheEpisode() async throws {
        let harness = try DouyinHarness()
        XCTAssertTrue(harness.store.settings.dramaAutoplayNext, "on until turned off")
        harness.store.settings.dramaAutoplayNext = false
        XCTAssertTrue(harness.store.settings.autoplayNext, "连播 is left as it was")
        let feed = try await openDrama(harness)
        await end(feed)
        try await Task.sleepCompat(milliseconds: 500)
        XCTAssertEqual(feed.currentPageIndex, 0)

        let relaunched = AppStore(repository: MockMediaRepository.shared, defaults: try XCTUnwrap(UserDefaults(suiteName: "DouyinHarness")))
        XCTAssertFalse(relaunched.settings.dramaAutoplayNext)
    }

    /// 离线 episodes play in the long player.
    func testDownloadedEpisodesFollowTheSameSwitch() async throws {
        let harness = try DouyinHarness()
        let file = try await DouyinHarness.clip()
        clip = file
        let items = ["a", "b"].enumerated().map {
            CoreDownloadItem(jobId: $1, source: "hongguo", id: "show", title: "剧", episodeIndex: $0, mediaType: "video", streamType: "progressive", status: "completed", filePath: file.path)
        }
        MockURLProtocol.route("/api/v1/downloads", 200, try JSONEncoder().encode(CoreDownloadsResponse(items: items)))
        await harness.store.refreshDownloads()
        let player = LongPlayerViewController(card: harness.repository.offlineCard(items[0]), episodeIndex: 0, multiLive: false, store: harness.store, router: harness.router, offlineDownload: items[0])
        player.loadViewIfNeeded()
        harness.store.settings.autoplayNext = false
        harness.store.settings.dramaAutoplayNext = false
        player.playbackEnded()
        XCTAssertEqual(player.playingCard.extra["offlineJobId"], .string("a"))
        harness.store.settings.dramaAutoplayNext = true
        player.playbackEnded()
        XCTAssertEqual(player.playingCard.extra["offlineJobId"], .string("b"))
    }

    /// #2122: a switch for each platform that plays, a plugin's too. One never touched stays as the old switch for all
    /// left it, and 红果's as its own did.
    func testSettingsHasASwitchForEachPlatformThatPlays() async throws {
        let harness = try DouyinHarness()
        addTeardownBlock { ModeRegistry.shared.reset() }
        let plugins = #"[{"id":"film_plugin","label":"片片","group":"vod_drama","isPlugin":true},{"id":"comic_plugin","label":"漫漫","group":"read_listen","isPlugin":true,"capabilities":["comic"]}]"#
        ModeRegistry.shared.update(plugins: try CoreJSON.decoder().decode([CoreModeInfo].self, from: Data(plugins.utf8))) { _ in nil }
        harness.store.settings.autoplayNext = false
        func on(_ settings: AppSettings) -> Set<String> {
            Set(ModeRegistry.shared.allModes.filter { $0.hasAutoplay && settings.autoplaysNext(in: $0) }.map(\.rawValue))
        }
        XCTAssertEqual(on(harness.store.settings), ["hongguo"])

        let page = AutoplaySettingsViewController(store: harness.store)
        window = harness.show(UINavigationController(rootViewController: page))
        window.map(putOnScreen)
        await saveScreen(window, "2122-ios-autoplay")
        XCTAssertNil(page.scrollToRow("漫漫"))
        XCTAssertNil(page.scrollToRow("聚合直播"))
        for label in ["哔哩哔哩", "片片"] {
            let toggle = try XCTUnwrap(page.scrollToRow(label)?.shown(UISwitch.self).first)
            toggle.isOn = true
            toggle.sendActions(for: .valueChanged)
        }
        XCTAssertEqual(on(harness.store.settings), ["hongguo", "bili", "film_plugin"])
        XCTAssertFalse(harness.store.settings.autoplayNext, "the old switch is what the rest still go by")
        try await Task.sleepCompat(milliseconds: 500)
        let relaunched = AppStore(repository: MockMediaRepository.shared, defaults: try XCTUnwrap(UserDefaults(suiteName: "DouyinHarness")))
        XCTAssertEqual(relaunched.settings.autoplaySources, ["bili": true, "film_plugin": true])
    }

    /// #2115: at 50% over a bright picture every 描边 keeps the text white inside a dark edge.
    func testDanmakuStrokesOverABrightPicture() async throws {
        let bright = UIColor(red: 0.925, green: 0.933, blue: 0.98, alpha: 1)
        let host = UIViewController()
        host.view.backgroundColor = bright
        for (row, stroke) in DanmakuStroke.allCases.enumerated() {
            let overlay = DanmakuOverlayView(frame: CGRect(x: 0, y: 120 + CGFloat(row) * 50, width: 390, height: 44))
            overlay.fontScale = 1.4
            overlay.stroke = stroke
            overlay.alpha = 0.5
            overlay.scheduler.add([try CoreJSON.decoder().decode(CoreDanmakuItem.self, from: Data(#"{"timeSec":1,"text":"\#(stroke.label) 怎么深入使用啊","mode":5}"#.utf8))])
            overlay.clock = { 1 }
            host.view.addSubview(overlay)
            overlay.layoutIfNeeded()
            overlay.step(hostTime: 1)
            XCTAssertEqual(overlay.subviews.count, 1)
        }
        window = UIWindow(frame: CGRect(x: 0, y: 0, width: 390, height: 844))
        window?.rootViewController = host
        window.map(putOnScreen)
        await saveScreen(window, "2115-ios-stroke")
        let page = DanmakuSubtitleSettingsViewController(store: try DouyinHarness().store)
        window?.rootViewController = UINavigationController(rootViewController: page)
        await saveScreen(window, "2115-ios-settings")
        XCTAssertNotNil(page.scrollToRow("重墨"))
    }
}
