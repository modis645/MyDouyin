package dev.margbug.mydouyin.tv.ui

import dev.margbug.mydouyin.tv.core.ModeInfo
import androidx.activity.ComponentActivity
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.hasScrollToIndexAction
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performSemanticsAction
import dev.margbug.mydouyin.tv.core.CoreJson
import dev.margbug.mydouyin.tv.core.Episode
import dev.margbug.mydouyin.tv.core.MediaCard
import dev.margbug.mydouyin.tv.core.Mode
import dev.margbug.mydouyin.tv.core.PlayRequest
import dev.margbug.mydouyin.tv.core.PlaySession
import dev.margbug.mydouyin.tv.ui.phone.PhoneSettingsScreen
import kotlinx.serialization.encodeToString
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/**
 * #2027, #2122: on a phone each platform goes on to the next by a switch of its own. One never touched stays as the
 * switch they all shared was left.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [35], qualifiers = "w390dp-h844dp-port-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class HongguoAutoplay2027Test {
    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()
    private val core = PhoneTestCore(compose)
    private val vms = mutableListOf<AppViewModel>()

    @Before fun start() {
        core.start()
        core.route = { req, body ->
            when (req.requestUrl!!.encodedPath) {
                "/api/v1/play" -> {
                    val r = CoreJson.decodeFromString<PlayRequest>(body)
                    PhoneTestCore.json(CoreJson.encodeToString(PlaySession(
                        "s-${r.id}-${r.episodeIndex}", r.source, r.id, streamUrl = core.server.url("/v.mp4").toString(), durationSec = 60,
                        isVertical = r.source == Mode.HONGGUO, currentEpisodeIndex = r.episodeIndex,
                        episodes = List(3) { Episode(index = it, id = "e$it", title = "第${it + 1}集") },
                    )))
                }
                "/api/v1/settings" -> if (req.method == "PUT") PhoneTestCore.json(body) else null
                "/v.mp4" -> PhoneTestCore.json("", 404)
                else -> null
            }
        }
    }

    @After fun stop() {
        compose.runMain { vms.forEach { it.playback.close() } }
        core.stop()
    }

    private fun ready(mode: Mode) = core.readyVm(mode).also { vms += it }

    private fun open(source: Mode, all: Boolean, hongguo: Boolean): AppViewModel {
        val vm = ready(source)
        compose.runMain {
            vm.setTouchRouting(true)
            vm.updateSettings { it.copy(autoplayNext = all) }
            vm.updateAutoplaysNext(Mode.HONGGUO, hongguo)
            vm.openCard(MediaCard(source, "v", "剧", totalEpisodes = 3))
        }
        core.await { !vm.playback.switching && vm.playback.session?.id == "v" && vm.settings.autoplayNext == all }
        compose.runMain { vm.onPlaybackEnded() }
        compose.idleMain()
        return vm
    }

    private fun episode(vm: AppViewModel) = vm.playback.session?.currentEpisodeIndex

    @Test fun with自动连播OffADramaStillGoesOn() {
        val vm = open(Mode.HONGGUO, all = false, hongguo = true)
        core.await { episode(vm) == 1 }
    }

    @Test fun itsOwnSwitchStopsTheDramaAlone() {
        val drama = open(Mode.HONGGUO, all = true, hongguo = false)
        assertFalse(drama.playback.switching)
        assertEquals(0, episode(drama))
        val video = open(Mode.BILI, all = true, hongguo = false)
        core.await { episode(video) == 1 }
    }

    @Test fun settingsHasASwitchForEachPlatformThatPlaysAndKeepsThem() {
        val film = Mode.of("film_plugin")
        val comic = Mode.of("comic_plugin")
        val vm = ready(Mode.DOUYIN)
        val builtIns = Mode.entries.map { ModeInfo(it) }
        core.setState(vm, "modes", builtIns + ModeInfo(film, label = "片片", isPlugin = true, group = "vod_drama") +
            ModeInfo(comic, label = "漫漫", isPlugin = true, group = "read_listen", capabilities = listOf("comic")))
        compose.runMain {
            vm.setTouchRouting(true)
            vm.updateSettings { it.copy(autoplayNext = false) } // an old user's switch for all, off; 红果's own is on
        }
        core.await { !vm.settings.autoplayNext }
        assertEquals(listOf(Mode.HONGGUO), (Mode.entries + film).filter(vm::autoplaysNext))

        compose.setContent { CompositionLocalProvider(LocalIsTv provides false) { PhoneSettingsScreen(vm) } }
        compose.onNode(hasScrollToIndexAction()).performScrollToNode(hasText("每个平台各自决定", substring = true))
        compose.saveUiCapture("2122-android-settings")
        compose.onNodeWithText("自动连播").performSemanticsAction(SemanticsActions.OnClick)
        compose.idleMain()
        compose.saveUiCapture("2122-android-autoplay")
        for (none in listOf("聚合直播", "漫漫")) compose.onNodeWithText(none).assertDoesNotExist()
        for (label in listOf("哔哩哔哩", "片片")) {
            compose.onNode(hasScrollToIndexAction()).performScrollToNode(hasText(label))
            compose.onNodeWithText(label).performSemanticsAction(SemanticsActions.OnClick)
        }
        compose.idleMain()
        fun on(of: AppViewModel) = (Mode.entries + film).filter(of::autoplaysNext).toSet()
        assertEquals(setOf(Mode.HONGGUO, Mode.BILI, film), on(vm))
        assertFalse("the old switch is what the rest still go by", vm.settings.autoplayNext)
        val relaunched = ready(Mode.HONGGUO)
        compose.runMain { relaunched.setTouchRouting(true) }
        assertEquals("kept across launches", setOf(Mode.HONGGUO, Mode.BILI, film), on(relaunched) - Mode.entries.filter { it != Mode.BILI && it != Mode.HONGGUO })
    }
}
