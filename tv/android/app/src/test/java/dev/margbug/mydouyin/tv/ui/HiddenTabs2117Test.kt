package dev.margbug.mydouyin.tv.ui

import androidx.activity.ComponentActivity
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.semantics.SemanticsActions
import androidx.compose.ui.test.assertCountEquals
import androidx.compose.ui.test.hasScrollToIndexAction
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onAllNodesWithText
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performScrollToNode
import androidx.compose.ui.test.performSemanticsAction
import dev.margbug.mydouyin.tv.core.Mode
import dev.margbug.mydouyin.tv.ui.phone.ShellTab
import dev.margbug.mydouyin.tv.ui.phone.shellTabs
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/** #2117: 片库 and 我的 can each be taken out of the phone's dock and the tablet's sidebar. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [35], qualifiers = "w390dp-h844dp-port-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class HiddenTabs2117Test {
    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()
    private val core = PhoneTestCore(compose)
    private val vms = mutableListOf<AppViewModel>()

    @Before fun start() = core.start()

    @After fun stop() {
        compose.runMain { vms.forEach { it.playback.close() } }
        core.stop()
    }

    private fun hideBothFromSettings(capture: String) {
        val vm = core.readyVm(Mode.RENREN).also { vms += it }
        compose.setContent { CompositionLocalProvider(LocalIsTv provides false) { AppRoot(vm) } }
        compose.idleMain()
        compose.onAllNodesWithText("设置").fetchSemanticsNodes().let { assertEquals(1, it.size) }
        compose.onNodeWithText("设置").performSemanticsAction(SemanticsActions.OnClick)
        compose.idleMain()
        for (tab in listOf("片库", "我的")) {
            compose.onNode(hasScrollToIndexAction()).performScrollToNode(hasText("导航栏显示「$tab」"))
            compose.onNodeWithText("导航栏显示「$tab」").performSemanticsAction(SemanticsActions.OnClick)
            compose.idleMain()
            compose.onAllNodesWithText(tab).assertCountEquals(0)
        }
        compose.saveUiCapture(capture)
        assertEquals("settings stay open", Page.SETTINGS, vm.page)
        compose.runMain { vm.showPage(Page.HISTORY) } // a mydouyin://library link
        assertEquals(Page.FEED, vm.page)
        val kept = core.readyVm(Mode.RENREN).also { vms += it }
        assertEquals("kept across launches", listOf(ShellTab.DISCOVER, ShellTab.SEARCH, ShellTab.SETTINGS), kept.shellTabs())
    }

    @Test fun aPhoneLeavesThemOutOfTheDock() = hideBothFromSettings("2117-android-phone")

    @Test @Config(qualifiers = "w1280dp-h800dp-land-mdpi")
    fun aTabletLeavesThemOutOfTheSidebar() = hideBothFromSettings("2117-android-tablet")

    @Test fun hidingTheTabOnScreenGoesBackToDiscover() {
        val vm = core.readyVm(Mode.RENREN).also { vms += it }
        compose.runMain { vm.setTouchRouting(true); vm.showPage(Page.ME); vm.updateShellTabHidden(ShellTab.ME, true) }
        assertEquals(Page.FEED, vm.page)
    }
}
