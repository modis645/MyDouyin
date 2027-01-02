package dev.margbug.mydouyin.tv.player

import android.graphics.Bitmap
import androidx.activity.ComponentActivity
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shadow
import androidx.compose.ui.graphics.asAndroidBitmap
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.captureToImage
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.drawText
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import dev.margbug.mydouyin.tv.core.DanmakuStroke
import dev.margbug.mydouyin.tv.ui.saveUiCapture
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

/** #2115: at 50% over a bright picture a danmaku stays white with a dark edge, where its shadow used to grey it. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [35], qualifiers = "w390dp-h844dp-port-xxhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class DanmakuStroke2115Test {
    @get:Rule val compose = createAndroidComposeRule<ComponentActivity>()

    private val bright = Color(0xFFECEEFA)

    @Composable
    private fun Line(tag: String, text: String, before: Boolean = false, stroke: DanmakuStroke = DanmakuStroke.THICK) {
        val measurer = rememberTextMeasurer()
        val style = TextStyle(fontSize = 20.sp, fontWeight = FontWeight.Medium)
        Canvas(
            Modifier.fillMaxWidth().height(40.dp).background(bright).testTag(tag)
                .graphicsLayer { alpha = if (before) 1f else 0.5f },
        ) {
            val at = Offset(10.dp.toPx(), 4.dp.toPx())
            if (before) {
                drawText(measurer.measure(text, style), Color.White.copy(alpha = 0.5f), at, shadow = Shadow(Color.Black.copy(alpha = 0.85f), Offset(1.5f, 1.5f), 3f))
            } else {
                drawDanmaku(measurer.measure(text, style), Color.White, stroke, at)
            }
        }
    }

    private fun lumas(tag: String): List<Int> {
        val b = compose.onNodeWithTag(tag).captureToImage().asAndroidBitmap().copy(Bitmap.Config.ARGB_8888, false)
        return IntArray(b.width * b.height).also { b.getPixels(it, 0, b.width, 0, 0, b.width, b.height) }.map { (it shr 8) and 0xFF }
    }

    @Test fun halfOpaqueTextStaysWhiteInsideADarkEdge() {
        compose.setContent {
            Column(Modifier.background(bright)) {
                Line("before", "改前 怎么深入使用啊", before = true)
                DanmakuStroke.entries.forEach { Line(it.name, "${it.label} 怎么深入使用啊", stroke = it) }
            }
        }
        compose.saveUiCapture("2115-android-stroke")
        val picture = 0xEE
        val whiter = { tag: String -> lumas(tag).count { it > picture + 4 } }
        assertTrue("the shadow greyed the text itself", whiter("before") == 0)
        for (stroke in DanmakuStroke.entries - DanmakuStroke.NONE) {
            assertTrue("$stroke leaves the glyphs white", whiter(stroke.name) > 1_000)
            assertTrue("$stroke has a dark edge", lumas(stroke.name).count { it < 0xA0 } > 1_000)
        }
    }
}
