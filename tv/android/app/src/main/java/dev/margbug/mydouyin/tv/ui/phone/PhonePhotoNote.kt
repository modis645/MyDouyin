package dev.margbug.mydouyin.tv.ui.phone

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.layout.wrapContentHeight
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.PagerState
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil3.compose.AsyncImage
import dev.margbug.mydouyin.tv.core.InteractAction
import dev.margbug.mydouyin.tv.image.downloadImages
import dev.margbug.mydouyin.tv.image.saveImagesLabel
import dev.margbug.mydouyin.tv.image.savedPost
import dev.margbug.mydouyin.tv.ui.AppViewModel
import dev.margbug.mydouyin.tv.ui.DynamicPostContent
import dev.margbug.mydouyin.tv.ui.DynamicPostUi
import dev.margbug.mydouyin.tv.ui.LocalImageLoader
import dev.margbug.mydouyin.tv.ui.designsystem.AvatarBadgeView
import dev.margbug.mydouyin.tv.ui.designsystem.GlassBackdrop
import dev.margbug.mydouyin.tv.ui.designsystem.LiquidGlass
import dev.margbug.mydouyin.tv.ui.designsystem.MyDouyinColors
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneHairlineDivider
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneIconButton
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneIcons
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneText
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneTypography
import dev.margbug.mydouyin.tv.ui.designsystem.noteTopic
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.doubleOrNull
import kotlinx.serialization.json.jsonPrimitive

private val NoteRed = Color(0xFFFF2442)
private val NoteStar = Color(0xFFFFB800)

private val NoteButton = 42.dp

/** A photo note's four glass buttons, afloat over the page: back, who wrote it, 关注 and share. The gaps between them take no touch. */
@Composable
internal fun PhotoNoteBar(vm: AppViewModel, ui: DynamicPostUi, post: DynamicPostContent, backdrop: GlassBackdrop?, onShare: (String) -> Unit) {
    val tokens = MyDouyinColors.current
    Row(
        Modifier.fillMaxWidth().statusBarsPadding().padding(horizontal = 14.dp, vertical = 6.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        LiquidGlass(backdrop, NoteButton / 2, clear = true) {
            PhoneIconButton(PhoneIcons.ChevronLeft, "返回", vm::closeDynamicPost, size = NoteButton, iconSize = 24.dp, containerColor = Color.Transparent, borderColor = Color.Transparent)
        }
        val openAuthor = authorOpener(vm, ui, post)
        val name = post.author.ifEmpty { vm.modeInfo(ui.card.source).label }
        Box(Modifier.weight(1f)) {
            LiquidGlass(backdrop, NoteButton / 2, Modifier.widthIn(max = 190.dp), clear = true) {
                Row(
                    Modifier.height(NoteButton).then(if (openAuthor != null) Modifier.clickable(role = Role.Button, onClick = openAuthor) else Modifier)
                        .padding(start = 8.dp, end = 14.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(7.dp),
                ) {
                    AvatarBadgeView(name, url = vm.imageUrl(post.authorAvatar, ui.card.source), size = 26.dp)
                    PhoneText(name, style = PhoneTypography.label.copy(fontSize = 15.sp, fontWeight = FontWeight.Medium), maxLines = 1)
                }
            }
        }
        if (ui.actions.canFollow) {
            val followed = ui.actions.followed
            LiquidGlass(backdrop, NoteButton / 2, clear = true) {
                PhoneText(
                    if (followed) "已关注" else "关注",
                    // Tinted a little more, so that its red reads over any picture.
                    Modifier.background((if (tokens.isDark) Color.Black else Color.White).copy(alpha = 0.4f))
                        .height(NoteButton)
                        .semantics { selected = followed }
                        .clickable(role = Role.Button) { vm.interactWithNote(InteractAction.FOLLOW) }
                        .padding(horizontal = 16.dp).wrapContentHeight(),
                    style = PhoneTypography.label.copy(fontSize = 15.sp, fontWeight = FontWeight.SemiBold),
                    color = if (followed) tokens.textSecondary else NoteRed,
                    maxLines = 1,
                )
            }
        }
        val title = ui.body?.title.orEmpty().ifBlank { post.text }
        LiquidGlass(backdrop, NoteButton / 2, clear = true) {
            PhoneIconButton(
                PhoneIcons.ShareArrow, "分享笔记", { onShare(listOf(title, post.link).filter { it.isNotBlank() }.joinToString("\n")) },
                size = NoteButton, iconSize = 23.dp, containerColor = Color.Transparent, borderColor = Color.Transparent,
            )
        }
    }
}

/**
 * A photo note, starting under its floating buttons and scrolling behind them (#1484): the pictures to swipe
 * through, the text, then the comments, all in one scroll with the comment box, 点赞 and 收藏 pinned at the foot.
 */
@Composable
internal fun PhotoNoteContent(
    vm: AppViewModel,
    ui: DynamicPostUi,
    post: DynamicPostContent,
    images: List<String>,
    openImage: (Int) -> Unit,
    modifier: Modifier,
) {
    val pager = rememberPagerState(ui.selectedImageIndex) { images.size }
    // The full-screen gallery leaves the note at the picture it closed on.
    LaunchedEffect(ui.selectedImageIndex, images.size) {
        if (ui.selectedImageIndex in images.indices && pager.currentPage != ui.selectedImageIndex) pager.scrollToPage(ui.selectedImageIndex)
    }
    val rows = photoNoteRows(vm, ui, post, images, pager, openImage)
    val a = ui.actions
    val actions = buildList {
        if (a.canLike) add(LeadAction(actionCaption(a.likeCount, "点赞"), if (a.liked) PhoneIcons.HeartFilled else PhoneIcons.Heart, NoteRed.takeIf { a.liked }) { vm.interactWithNote(InteractAction.LIKE) })
        if (a.canCollect) add(LeadAction(actionCaption(a.favoriteCount, "收藏"), if (a.collected) PhoneIcons.StarFilled else PhoneIcons.Star, NoteStar.takeIf { a.collected }) { vm.interactWithNote(InteractAction.COLLECT) })
    }
    val top = WindowInsets.statusBars.asPaddingValues().calculateTopPadding() + NoteButton + 14.dp
    val core = vm.client
    if (core == null || "comments" !in vm.modeInfo(ui.card.source).capabilities) {
        LazyColumn(modifier.fillMaxWidth().navigationBarsPadding(), contentPadding = PaddingValues(top = top)) {
            rows.forEach { (key, content) -> item(key) { content() } }
            item("actions") { Row(Modifier.padding(16.dp), horizontalArrangement = Arrangement.spacedBy(16.dp)) { LeadActions(actions) } }
        }
        return
    }
    val scope = rememberCoroutineScope()
    val comments = remember(ui.card.source, ui.card.id, core) {
        vm.commentsController(core, scope, CommentTarget(ui.card.source, ui.card.id))
    }
    PhoneCommentsInlineContent(
        comments, core, modifier.navigationBarsPadding(), vm::startVerification,
        lead = CommentsLead(a.commentCount, rows, actions, top),
    )
}

private fun photoNoteRows(
    vm: AppViewModel,
    ui: DynamicPostUi,
    post: DynamicPostContent,
    images: List<String>,
    pager: PagerState,
    openImage: (Int) -> Unit,
): List<Pair<String, @Composable () -> Unit>> = buildList {
    val lines = ui.body?.blocks.orEmpty().filter { it.kind != "image" }.map { block -> cleanNoteText(block.runs.joinToString("") { it.text }) }
    val title = ui.body?.title.orEmpty().ifBlank { post.text }
    val text = lines.joinToString("\n")
    val searchTopic = { topic: String ->
        vm.closeDynamicPost()
        vm.searchFor(topic, ui.card.source)
    }
    if (images.isNotEmpty()) add("pictures" to { NotePictures(images, noteRatio(ui), pager, openImage) })
    add("text" to { NoteText(title, if (text == title) emptyList() else lines, topicsOutside(text, ui.tags), searchTopic) })
    add("meta" to {
        val context = LocalContext.current
        val place = ui.card.extra["location"]?.jsonPrimitive?.contentOrNull.orEmpty()
        Row(
            Modifier.padding(start = 16.dp, end = 16.dp, top = 12.dp, bottom = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            PhoneText(
                listOf(douyinCommentTime(post.pubTime), place).filter { it.isNotBlank() }.joinToString(" "),
                Modifier.weight(1f), style = PhoneTypography.meta, color = MyDouyinColors.current.textTertiary, maxLines = 1,
            )
            if (images.isNotEmpty()) QuietPill(saveImagesLabel(images.size)) { vm.downloadImages(images, vm.savedPost(ui.card)) }
            QuietPill("复制文字") {
                copyText(context, listOf(title, text).filter { it.isNotBlank() }.distinct().joinToString("\n"))
                vm.showToast("已复制笔记文字")
            }
        }
        PhoneHairlineDivider(Modifier.padding(horizontal = 16.dp))
    })
}

@Composable
private fun QuietPill(label: String, onClick: () -> Unit) {
    val tokens = MyDouyinColors.current
    PhoneText(
        label,
        Modifier.clip(CircleShape).border(1.dp, tokens.hairline, CircleShape).clickable(role = Role.Button, onClick = onClick).padding(horizontal = 10.dp, vertical = 5.dp),
        style = PhoneTypography.meta, color = tokens.textSecondary, maxLines = 1,
    )
}

/** The topics [text] does not already spell out as #topic. */
private fun topicsOutside(text: String, tags: List<String>): List<String> = tags.filter { "#${it.removePrefix("#")}" !in text }

/** The shape the note's pictures share, its first one's, within what leaves the text in sight; 3:4 until it is known. */
private fun noteRatio(ui: DynamicPostUi): Float {
    val first = ui.body?.blocks?.firstOrNull { it.kind == "image" }?.ratio?.takeIf { it > 0f }
    val poster = ui.card.extra["posterAspect"]?.jsonPrimitive?.doubleOrNull?.toFloat()?.takeIf { it > 0f }
    return (first ?: poster ?: 0.75f).coerceIn(0.75f, 16f / 9f)
}

/** The pictures' height at [width]: their own shape, but never so tall that the text falls off the [screen]. */
internal fun notePicturesHeight(width: Dp, screen: Dp, ratio: Float): Dp = minOf(width / ratio, screen * 0.62f)

@Composable
private fun NotePictures(images: List<String>, ratio: Float, pager: PagerState, onOpen: (Int) -> Unit) {
    val loader = LocalImageLoader.current
    val screen = LocalConfiguration.current.screenHeightDp.dp
    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        BoxWithConstraints(Modifier.fillMaxWidth().background(MyDouyinColors.current.well)) {
            HorizontalPager(pager, Modifier.fillMaxWidth().height(notePicturesHeight(maxWidth, screen, ratio)), beyondViewportPageCount = 1) { i ->
                Box(
                    Modifier.fillMaxSize()
                        .semantics { contentDescription = "笔记图片 ${i + 1}/${images.size}" }
                        .clickable(role = Role.Image) { onOpen(i) },
                ) {
                    if (loader != null) AsyncImage(
                        model = images.getOrNull(i), contentDescription = null, imageLoader = loader,
                        modifier = Modifier.fillMaxSize(), contentScale = ContentScale.Fit,
                    )
                }
            }
            if (images.size > 1) PhoneText(
                "${pager.currentPage + 1}/${images.size}",
                Modifier.align(Alignment.TopEnd).padding(12.dp).background(Color(0x80000000), CircleShape).padding(horizontal = 10.dp, vertical = 4.dp),
                style = PhoneTypography.meta, color = Color.White, maxLines = 1,
            )
        }
        if (images.size > 1) Row(Modifier.padding(top = 10.dp), horizontalArrangement = Arrangement.spacedBy(5.dp)) {
            repeat(images.size) { i ->
                Box(Modifier.size(5.dp).background(if (i == pager.currentPage) NoteRed else MyDouyinColors.current.hairlineStrong, CircleShape))
            }
        }
    }
}

private val NoteTopic = Regex("""(?<![A-Za-z0-9_&])#([^\s#\[\]，。！？、,.!?；;：:（）()【】「」“”"'@]+)""")

/** The title, the text a paragraph a line with its #topics to search, then the topics it leaves out. */
@Composable
private fun NoteText(title: String, lines: List<String>, topics: List<String>, onTopic: (String) -> Unit) {
    val tokens = MyDouyinColors.current
    val style = PhoneTypography.body.copy(fontSize = 15.sp, lineHeight = 24.sp, color = tokens.textPrimary)
    val link = TextLinkStyles(SpanStyle(color = tokens.noteTopic))
    fun linked(line: String) = buildAnnotatedString {
        append(line)
        NoteTopic.findAll(line).forEach { topic ->
            addLink(LinkAnnotation.Clickable("topic", link) { onTopic(topic.groupValues[1]) }, topic.range.first, topic.range.last + 1)
        }
    }
    SelectionContainer(Modifier.padding(start = 16.dp, end = 16.dp, top = 12.dp)) {
        Column(Modifier.fillMaxWidth(), verticalArrangement = Arrangement.spacedBy(6.dp)) {
            if (title.isNotBlank()) PhoneText(title, Modifier.padding(bottom = 2.dp), style = PhoneTypography.sectionTitle.copy(fontSize = 17.sp, lineHeight = 24.sp))
            lines.filter { it.isNotBlank() }.forEach { BasicText(linked(it), style = style) }
            if (topics.isNotEmpty()) BasicText(linked(topics.joinToString(" ") { "#${it.removePrefix("#")}" }), style = style)
        }
    }
}
