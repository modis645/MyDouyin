package dev.margbug.mydouyin.tv.ui

import androidx.activity.ComponentActivity
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import dev.margbug.mydouyin.tv.core.*
import dev.margbug.mydouyin.tv.remote.RemoteState
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/** 推特 on a phone reads as posts: whole text, translation and quoted post, in the list and on a post's own page. */
@OptIn(ExperimentalTestApi::class)
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [35], qualifiers = "w390dp-h844dp-port-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class TweetReadingTest {
    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()

    private val quoted = """{"id":"q1","authorId":"swyx","authorName":"Shawn","authorHandle":"@swyx","authorVerified":"blue","timeText":"5 天前",
        "text":"几乎所有的 Agent 都在做这件事，但手机端交互还是一片空白。"}"""

    private val post = """{"source":"twitter","id":"t1","title":"Worth a read from @OpenAI","author":"小互","authorId":"xiaohu","badge":"",
        "extra":{"contentKind":"gallery","authorHandle":"@xiaohu","authorVerified":"blue","authorToken":"42","pubTime":"38 分钟前",
          "fullText":"Worth a read from @OpenAI\n\nHow ChatGPT Intelligent UI works: the model writes Markdown + JSX instead of raw HTML. #AI https://openai.com/ui",
          "translation":{"text":"推荐你们看看 @OpenAI 的这篇文章\n\nChatGPT Intelligent UI 的做法：不让模型写 HTML，改用 Markdown + JSX。","provider":"Grok"},
          "quoted":$quoted,"likeCount":97,"commentCount":6,"repostCount":19,"viewCount":10420,"collectCount":14}}"""

    private val second = """{"source":"twitter","id":"t2","title":"新玩具","author":"astaxie","authorId":"astaxie",
        "extra":{"contentKind":"gallery","authorHandle":"@astaxie","pubTime":"1 小时前",
          "fullText":"我的新玩具，OnePlus Pad 装上了触控版本的 macOS。\n日常写代码、看文档完全够用，续航也比想象中好。",
          "likeCount":5,"commentCount":1,"viewCount":590}}"""

    @Test fun aPostShowsItsTextTranslationAndQuoteInTheListAndOnItsPage() {
        val core = PhoneTestCore(compose)
        val source = Mode.of("twitter")
        core.start()
        core.route = { req, _ ->
            when (req.requestUrl!!.encodedPath) {
                "/api/v1/modes/twitter/channels" -> PhoneTestCore.json("""{"channels":[{"id":"home","title":"主页","kind":"grid"}]}""")
                "/api/v1/modes/twitter/feed" -> PhoneTestCore.json("""{"items":[$post,$second]}""")
                "/api/v1/modes/twitter/detail" ->
                    PhoneTestCore.json("""{"card":${if (req.requestUrl!!.queryParameter("id") == "t1") post else """{"source":"twitter","id":"q1","title":"q","author":"Shawn","extra":{"contentKind":"gallery"}}"""},"canCollect":true,"canFollow":true}""")
                "/api/v1/modes/twitter/comments" -> PhoneTestCore.json(
                    """{"items":[
                      {"id":"c1","author":"Taher","text":"这个方案的思路很清楚，流式渲染的体验应该会好很多。","timeText":"7 分钟前","likeCount":31,"replyCount":1,
                       "replies":[{"id":"r1","author":"小互","replyTo":"Taher","text":"对，实测首屏快了不少。","timeText":"3 分钟前","likeCount":2}]},
                      {"id":"c2","author":"Faizan","text":"Finally, no more raw HTML.","timeText":"6 分钟前","likeCount":5}],"canPost":true}""",
                )
                else -> null
            }
        }
        val vm = core.readyVm(source)
        core.setState(vm, "modes", listOf(ModeInfo(source, label = "推特", layout = "timeline", isPlugin = true, capabilities = listOf("detail", "comments", "comment_post", "interact"))))
        try {
            compose.setContent { CompositionLocalProvider(LocalIsTv provides false) { AppRoot(vm) } }
            core.await { vm.feeds["twitter/home"]?.load is Load.Ready }
            compose.saveUiCapture("android_x_timeline_light")
            compose.onNodeWithText("How ChatGPT Intelligent UI works", substring = true).assertIsDisplayed()
            compose.onNodeWithText("改用 Markdown + JSX", substring = true).assertIsDisplayed()
            compose.onNodeWithText("手机端交互还是一片空白", substring = true).assertIsDisplayed()

            compose.onNodeWithText("@xiaohu", substring = true).performTouchInput { click(topRight + Offset(-60f, 50f)) } // clear of its links
            fun onPage(what: SemanticsMatcher) = compose.onAllNodes(what).onLast() // the list stays under the page
            core.await { vm.dynamicPost?.actions?.canLike == true }
            compose.saveUiCapture("android_x_detail_light")
            onPage(hasText("How ChatGPT Intelligent UI works", substring = true)).assertIsDisplayed()
            onPage(hasText("改用 Markdown + JSX", substring = true)).assertIsDisplayed()

            core.await { core.paths().any { it.endsWith("/comments") } }
            onPage(hasScrollToNodeAction()).performScrollToNode(hasText("Finally, no more raw HTML."))
            compose.saveUiCapture("android_x_replies_light")
            onPage(hasScrollToNodeAction()).performScrollToNode(hasText("手机端交互还是一片空白", substring = true))
            onPage(hasText("手机端交互还是一片空白", substring = true)).performClick()
            core.await { vm.dynamicPost?.card?.id == "q1" }
            assertEquals("Shawn", vm.dynamicPost?.card?.author)
            onPage(hasContentDescription("返回")).performClick() // to the post that quotes it, then out
            core.await { vm.dynamicPost?.card?.id == "t1" }
            onPage(hasContentDescription("返回")).performClick()
            core.await { vm.remote is RemoteState.Browse }
        } finally {
            core.stop()
        }
    }
}
