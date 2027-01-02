package dev.margbug.mydouyin.tv.ui.phone

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil3.compose.AsyncImage
import dev.margbug.mydouyin.tv.core.InteractAction
import dev.margbug.mydouyin.tv.core.MediaCard
import dev.margbug.mydouyin.tv.core.Mode
import dev.margbug.mydouyin.tv.core.authorAvatarUrl
import dev.margbug.mydouyin.tv.image.downloadImages
import dev.margbug.mydouyin.tv.image.savedPost
import dev.margbug.mydouyin.tv.ui.AppViewModel
import dev.margbug.mydouyin.tv.ui.DynamicPostUi
import dev.margbug.mydouyin.tv.ui.LocalCoverUrl
import dev.margbug.mydouyin.tv.ui.LocalImageLoader
import dev.margbug.mydouyin.tv.ui.designsystem.AvatarBadgeView
import dev.margbug.mydouyin.tv.ui.designsystem.LocalMyDouyinColors
import dev.margbug.mydouyin.tv.ui.designsystem.MyDouyinColors
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneHairlineDivider
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneIcon
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneIconButton
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneIcons
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneText
import dev.margbug.mydouyin.tv.ui.designsystem.PhoneTypography
import dev.margbug.mydouyin.tv.ui.designsystem.noteActionInk
import dev.margbug.mydouyin.tv.ui.designsystem.noteAuthor
import dev.margbug.mydouyin.tv.ui.designsystem.noteLink
import dev.margbug.mydouyin.tv.ui.designsystem.onReadingPage
import dev.margbug.mydouyin.tv.ui.theme.LocalAccent
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.contentOrNull

private val LikePink = Color(0xFFF91880)
private val XBlue = Color(0xFF1D9BF0)

private fun JsonObject.str(key: String): String = (this[key] as? JsonPrimitive)?.contentOrNull?.trim().orEmpty()
private fun JsonObject.obj(key: String): JsonObject? = this[key] as? JsonObject

/** What a 推特 card carries beyond a title (iOS `XTimelinePostModel`). */
internal class Tweet(card: MediaCard) {
    private val extra = card.extra
    val handle = extra.str("authorHandle").ifEmpty { card.authorId }.let { if (it.isEmpty()) "" else "@" + it.removePrefix("@") }
    val name = card.author.trim().ifEmpty { handle }
    val verified = extra.str("authorVerified").isNotEmpty()
    val time = extra.str("pubTime")
    val text = extra.str("fullText").ifEmpty { card.title.trim() }
    val repostedBy = extra.str("repostedBy")
    val translation = extra.obj("translation")?.takeIf { it.str("text").let { t -> t.isNotEmpty() && t != text } }
    val quoted = extra.obj("quoted")?.takeIf { it.str("id").isNotEmpty() }
    val link = extra.obj("linkCard")?.takeIf { it.str("url").isNotEmpty() }
    val playable = extra.str("playable") == "true"
    val badge = card.badge
    val photos = (extra["media"] as? JsonArray)?.filterIsInstance<JsonObject>()?.filter { it.str("url").isNotEmpty() }?.take(4).orEmpty()
    val aspect = (photos.singleOrNull()?.let { p -> p.str("width").toFloatOrNull()?.div(p.str("height").toFloatOrNull()?.takeIf { it > 0 } ?: 0f) }
        ?.takeIf { it.isFinite() && it > 0 } ?: extra.str("posterAspect").toFloatOrNull()?.takeIf { it > 0 } ?: (16f / 9f)).coerceIn(0.75f, 1.91f)
    val replies = card.extraCount("commentCount") ?: 0
    val reposts = card.extraCount("repostCount") ?: 0
    val likes = card.extraCount("likeCount") ?: 0
    val views = card.extraCount("viewCount") ?: 0
    val bookmarks = card.extraCount("collectCount") ?: 0
}

/** The quoted post as a card of its own, to open. */
private fun quotedCard(source: Mode, q: JsonObject): MediaCard {
    val playable = q.str("playable") == "true"
    val keep = listOf("authorHandle", "authorVerified", "authorAvatar", "authorToken").mapNotNull { k -> q[k]?.let { k to it } }
    return MediaCard(
        source, q.str("id"), q.str("text").ifEmpty { q.str("authorName") }, author = q.str("authorName"), authorId = q.str("authorId"), cover = q.str("posterUrl"),
        extra = JsonObject(
            keep.toMap() + mapOf(
                "contentKind" to JsonPrimitive(if (playable) "" else "gallery"),
                "playable" to JsonPrimitive(playable),
                "fullText" to JsonPrimitive(q.str("text")),
                "pubTime" to JsonPrimitive(q.str("timeText")),
            ),
        ),
    )
}

/** Links, @handles, #topics and bare site addresses, as iOS `XTimelineTextFormatter` finds them. */
private val TweetLink = Regex(
    """(https?://[^\s<>"]+)|(?<![A-Za-z0-9_@.])((?:[A-Za-z0-9-]+\.)+(?:com|org|net|io|ai|dev|app|co|me|cn|gg|tv|xyz|sh|so|to|cc)\b(?:/[^\s<>",，。！？)）】\]]*)?)|(?<![A-Za-z0-9_])(@[A-Za-z0-9_]{1,30})|(?<![\p{L}\p{N}_])(#[\p{L}\p{N}_]+)""",
)

@Composable
private fun TweetText(vm: AppViewModel, source: Mode, text: String, style: TextStyle, maxLines: Int = Int.MAX_VALUE) {
    val tokens = MyDouyinColors.current
    val uri = LocalUriHandler.current
    val ink = TextLinkStyles(SpanStyle(color = tokens.noteLink))
    fun open(token: String) {
        if (token[0] != '@' && token[0] != '#') {
            runCatching { uri.openUri(if (token.startsWith("http")) token else "https://$token") }
            return
        }
        if (vm.dynamicPost != null) vm.closeDynamicPost()
        if (token[0] == '@') vm.openCreator(source, token.drop(1), name = token) else vm.searchFor(token, source)
    }
    val linked = buildAnnotatedString {
        append(text)
        TweetLink.findAll(text).forEach { m ->
            addLink(LinkAnnotation.Clickable("tweet", ink) { open(m.value) }, m.range.first, m.range.last + 1)
        }
    }
    BasicText(linked, style = style.copy(color = tokens.textPrimary), maxLines = maxLines, overflow = TextOverflow.Ellipsis)
}

/** A post in the 推特 list: who and when on one quiet line, then its text, translation, pictures and quoted post. */
@Composable
internal fun TweetCard(vm: AppViewModel, card: MediaCard, modifier: Modifier = Modifier) {
    val tokens = MyDouyinColors.current
    val tweet = remember(card) { Tweet(card) }
    Box(modifier.fillMaxWidth(), contentAlignment = Alignment.TopCenter) {
        Column(Modifier.widthIn(max = 640.dp)) {
            if (tweet.repostedBy.isNotEmpty()) Row(
                Modifier.padding(start = 42.dp, top = 12.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                PhoneIcon(PhoneIcons.Repost, null, Modifier.size(14.dp), tint = tokens.noteAuthor)
                PhoneText("${tweet.repostedBy} 已转帖", style = PhoneTypography.meta, color = tokens.noteAuthor, maxLines = 1)
            }
            Row(Modifier.padding(start = 16.dp, end = 16.dp, top = if (tweet.repostedBy.isEmpty()) 14.dp else 6.dp, bottom = 12.dp)) {
                AvatarBadgeView(
                    tweet.name, Modifier.clip(CircleShape).clickable(role = Role.Button) { vm.openCreator(card) },
                    url = vm.imageUrl(card.authorAvatarUrl, card.source), size = 40.dp,
                )
                Column(Modifier.padding(start = 10.dp).weight(1f), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Byline(tweet.name, tweet.verified, listOf(tweet.handle, tweet.time), 15f)
                        if (tweet.text.isNotEmpty()) TweetText(vm, card.source, tweet.text, PhoneTypography.body.copy(fontSize = 15.5.sp, lineHeight = 24.sp), maxLines = 12)
                    }
                    TweetAttachments(vm, card, tweet, translationLines = 6, onImage = null)
                    Row(Modifier.fillMaxWidth().padding(top = 2.dp), horizontalArrangement = Arrangement.SpaceBetween) {
                        Count(PhoneIcons.Comment, tweet.replies, "回复")
                        Count(PhoneIcons.Repost, tweet.reposts, "转帖")
                        Count(PhoneIcons.Heart, tweet.likes, "喜欢")
                        Count(PhoneIcons.Views, tweet.views, "查看次数")
                    }
                }
            }
            PhoneHairlineDivider(Modifier)
        }
    }
}

@Composable
private fun Byline(name: String, verified: Boolean, notes: List<String>, size: Float) {
    val tokens = MyDouyinColors.current
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
        PhoneText(
            name, Modifier.weight(1f, fill = false), maxLines = 1, color = tokens.textPrimary,
            style = PhoneTypography.label.copy(fontSize = size.sp, lineHeight = (size + 5).sp, fontWeight = FontWeight.SemiBold),
        )
        if (verified) Box(Modifier.size((size - 1).dp).background(XBlue, CircleShape), contentAlignment = Alignment.Center) {
            PhoneIcon(PhoneIcons.Check, "已认证", Modifier.size((size - 5).dp), tint = Color.White)
        }
        val note = notes.filter { it.isNotEmpty() }.joinToString(" · ")
        if (note.isNotEmpty()) PhoneText(note, style = PhoneTypography.caption.copy(fontSize = (size - 1.5f).sp), color = tokens.noteAuthor, maxLines = 1)
    }
}

@Composable
private fun Count(icon: ImageVector, count: Long, label: String) {
    val ink = MyDouyinColors.current.noteActionInk
    Row(Modifier.semantics { contentDescription = label }, verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp)) {
        PhoneIcon(icon, null, Modifier.size(17.dp), tint = ink)
        if (count > 0) PhoneText(compactCount(count), style = PhoneTypography.tabularMeta(13.sp, FontWeight.Normal), color = ink, maxLines = 1)
    }
}

/** What goes under a post's text. [onImage] opens its pictures; without it a tap on them is the post's own. */
@Composable
private fun TweetAttachments(vm: AppViewModel, card: MediaCard, tweet: Tweet, translationLines: Int, onImage: ((Int) -> Unit)?) {
    val tokens = MyDouyinColors.current
    tweet.translation?.let { tr ->
        Column(
            Modifier.fillMaxWidth().background(tokens.well, RoundedCornerShape(10.dp)).padding(horizontal = 12.dp, vertical = 10.dp),
            verticalArrangement = Arrangement.spacedBy(5.dp),
        ) {
            PhoneText("由 ${tr.str("provider").ifEmpty { "Grok" }} 翻译", style = PhoneTypography.meta, color = tokens.noteAuthor, maxLines = 1)
            TweetText(vm, card.source, tr.str("text"), PhoneTypography.body.copy(fontSize = 15.sp, lineHeight = 24.sp), translationLines)
        }
    }
    TweetPictures(vm, card, tweet, onImage)
    tweet.link?.let { link ->
        val uri = LocalUriHandler.current
        Column(
            Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).border(1.dp, tokens.hairlineStrong, RoundedCornerShape(12.dp))
                .clickable(role = Role.Button) { runCatching { uri.openUri(link.str("url")) } },
        ) {
            val thumb = link.str("thumbUrl")
            if (thumb.isNotEmpty()) Picture(vm.imageUrl(thumb, card.source), Modifier.fillMaxWidth().aspectRatio(1.91f))
            Column(Modifier.padding(horizontal = 12.dp, vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                PhoneText(link.str("domain"), style = PhoneTypography.meta, color = tokens.noteAuthor, maxLines = 1)
                PhoneText(link.str("title").ifEmpty { link.str("description") }, style = PhoneTypography.label.copy(lineHeight = 20.sp), color = tokens.textPrimary, maxLines = 2)
            }
        }
    }
    tweet.quoted?.let { q ->
        Column(
            Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp)).border(1.dp, tokens.hairlineStrong, RoundedCornerShape(12.dp))
                .clickable(role = Role.Button) {
                    val quoted = quotedCard(card.source, q)
                    if (q.str("playable") == "true" && vm.dynamicPost != null) vm.closeDynamicPost() // it plays in the swipe player
                    vm.openCard(quoted)
                }.padding(12.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                AvatarBadgeView(q.str("authorName"), url = vm.imageUrl(q.str("authorAvatar"), card.source), size = 20.dp)
                Byline(q.str("authorName"), q.str("authorVerified").isNotEmpty(), listOf(q.str("authorHandle"), q.str("timeText")), 14f)
            }
            if (q.str("text").isNotEmpty()) PhoneText(q.str("text"), style = PhoneTypography.body.copy(fontSize = 14.5.sp, lineHeight = 22.sp), color = tokens.textPrimary, maxLines = 5)
            val poster = q.str("posterUrl")
            if (poster.isNotEmpty()) Box(contentAlignment = Alignment.Center) {
                Picture(vm.imageUrl(poster, card.source), Modifier.fillMaxWidth().aspectRatio(1.91f).clip(RoundedCornerShape(8.dp)))
                if (q.str("playable") == "true") PlayKey()
            }
        }
    }
}

@Composable
private fun TweetPictures(vm: AppViewModel, card: MediaCard, tweet: Tweet, onImage: ((Int) -> Unit)?) {
    val urls = tweetPictures(vm, card, tweet).ifEmpty { listOf(LocalCoverUrl.current(card)).filter { it.isNotBlank() } }
    if (urls.isEmpty()) return
    @Composable fun tile(i: Int, modifier: Modifier) = Picture(
        urls[i],
        modifier.then(if (onImage == null) Modifier else Modifier.semantics { contentDescription = "图片 ${i + 1}/${urls.size}" }.clickable(role = Role.Image) { onImage(i) }),
    )
    Box(Modifier.fillMaxWidth().aspectRatio(if (urls.size == 1) tweet.aspect else 1.5f).clip(RoundedCornerShape(12.dp)), contentAlignment = Alignment.Center) {
        if (urls.size == 1) tile(0, Modifier.fillMaxSize())
        // Two columns: the first takes the odd one out of three whole.
        else Row(horizontalArrangement = Arrangement.spacedBy(2.dp)) {
            val columns = when (urls.size) {
                2 -> listOf(listOf(0), listOf(1))
                3 -> listOf(listOf(0), listOf(1, 2))
                else -> listOf(listOf(0, 2), listOf(1, 3))
            }
            columns.forEach { column ->
                Column(Modifier.weight(1f).fillMaxHeight(), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                    column.forEach { tile(it, Modifier.weight(1f).fillMaxWidth()) }
                }
            }
        }
        if (tweet.playable) {
            PlayKey()
            if (tweet.badge.isNotEmpty()) PhoneText(
                tweet.badge, Modifier.align(Alignment.BottomStart).padding(10.dp).background(Color(0xB3000000), RoundedCornerShape(5.dp)).padding(horizontal = 7.dp, vertical = 3.dp),
                style = PhoneTypography.meta, color = Color.White, maxLines = 1,
            )
        }
    }
}

private fun tweetPictures(vm: AppViewModel, card: MediaCard, tweet: Tweet): List<String> =
    tweet.photos.map { vm.imageUrl(it.str("url"), card.source) }

@Composable
private fun Picture(url: String, modifier: Modifier) {
    val loader = LocalImageLoader.current
    Box(modifier.background(MyDouyinColors.current.well)) {
        if (loader != null) AsyncImage(url, null, loader, Modifier.fillMaxSize(), contentScale = ContentScale.Crop)
    }
}

@Composable
private fun PlayKey() = Box(Modifier.size(46.dp).background(Color(0x99000000), CircleShape), contentAlignment = Alignment.Center) {
    PhoneIcon(PhoneIcons.Play, "视频", Modifier.size(20.dp), tint = Color.White)
}

/** A post's own page: the post whole, then the replies to it, in one scroll over the reply box. */
@Composable
internal fun PhoneTweetPage(vm: AppViewModel, ui: DynamicPostUi) {
    val tokens = MyDouyinColors.current.onReadingPage()
    val card = ui.card
    val tweet = remember(card) { Tweet(card) }
    val context = LocalContext.current
    val cover = LocalCoverUrl.current(card)
    val images = tweetPictures(vm, card, tweet).ifEmpty { listOf(cover).filter { it.isNotBlank() } }
    BackHandler(onBack = vm::backFromDynamicPost)
    CompositionLocalProvider(LocalMyDouyinColors provides tokens, LocalAccent provides tokens.noteLink) {
        Box(Modifier.fillMaxSize().background(tokens.canvas).pointerInput(Unit) { detectTapGestures {} }) {
            Column(Modifier.fillMaxSize().statusBarsPadding()) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                    PhoneIconButton(PhoneIcons.ChevronLeft, "返回", vm::backFromDynamicPost, iconSize = 24.dp, containerColor = Color.Transparent, borderColor = Color.Transparent)
                    PhoneText("帖子", Modifier.padding(start = 4.dp), style = PhoneTypography.sectionTitle.copy(fontSize = 17.sp), color = tokens.textPrimary)
                    Spacer(Modifier.weight(1f))
                    PhoneIconButton(
                        PhoneIcons.ShareArrow, "分享帖子",
                        { sharePlainText(context, "${tweet.text}\nhttps://x.com/${tweet.handle.removePrefix("@").ifEmpty { "i" }}/status/${card.id}") },
                        iconSize = 22.dp, containerColor = Color.Transparent, borderColor = Color.Transparent,
                    )
                }
                val post: @Composable () -> Unit = {
                    FocalTweet(vm, ui, tweet) { i ->
                        vm.selectDynamicPostImage(i, images.size)
                        vm.setDynamicPostFullscreen(true)
                    }
                }
                val a = ui.actions
                val actions = buildList {
                    if (a.canLike) add(LeadAction(actionCaption(a.likeCount, "喜欢"), if (a.liked) PhoneIcons.HeartFilled else PhoneIcons.Heart, LikePink.takeIf { a.liked }) { vm.interactWithNote(InteractAction.LIKE) })
                    if (a.canCollect) add(LeadAction(actionCaption(a.favoriteCount, "书签"), PhoneIcons.Bookmark, XBlue.takeIf { a.collected }) { vm.interactWithNote(InteractAction.COLLECT) })
                }
                val core = vm.client
                if (core == null || "comments" !in vm.modeInfo(card.source).capabilities) {
                    LazyColumn(Modifier.weight(1f).navigationBarsPadding()) {
                        item { post() }
                        item { Row(Modifier.padding(16.dp), horizontalArrangement = Arrangement.spacedBy(16.dp)) { LeadActions(actions) } }
                    }
                } else {
                    val scope = rememberCoroutineScope()
                    val comments = remember(card.source, card.id, core) { vm.commentsController(core, scope, CommentTarget(card.source, card.id)) }
                    PhoneCommentsInlineContent(
                        comments, core, Modifier.weight(1f).navigationBarsPadding(), vm::startVerification,
                        lead = CommentsLead(tweet.replies, listOf("post" to post), actions),
                    )
                }
            }
            if (ui.fullscreenImage && images.isNotEmpty()) PhoneImageGallery(
                images = images,
                initialIndex = ui.selectedImageIndex.coerceIn(0, images.lastIndex),
                core = vm.client,
                onDismiss = { vm.setDynamicPostFullscreen(false) },
                onPageChange = { vm.selectDynamicPostImage(it, images.size) },
                onSaveImages = { vm.downloadImages(it, vm.savedPost(card), images) },
            )
        }
    }
}

@Composable
private fun FocalTweet(vm: AppViewModel, ui: DynamicPostUi, tweet: Tweet, onImage: (Int) -> Unit) {
    val tokens = MyDouyinColors.current
    val card = ui.card
    Column {
        Column(Modifier.padding(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 14.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Row(
                    Modifier.weight(1f).clickable(role = Role.Button) {
                        vm.closeDynamicPost()
                        vm.openCreator(card)
                    },
                    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    AvatarBadgeView(tweet.name, url = vm.imageUrl(card.authorAvatarUrl, card.source), size = 42.dp)
                    Column(verticalArrangement = Arrangement.spacedBy(1.dp)) {
                        Byline(tweet.name, tweet.verified, emptyList(), 15.5f)
                        PhoneText(tweet.handle, style = PhoneTypography.caption.copy(fontSize = 13.5.sp), color = tokens.noteAuthor, maxLines = 1)
                    }
                }
                if (ui.actions.canFollow) {
                    val followed = ui.actions.followed
                    PhoneText(
                        if (followed) "已关注" else "关注",
                        Modifier.clip(CircleShape)
                            .then(if (followed) Modifier.border(1.dp, tokens.hairlineStrong, CircleShape) else Modifier.background(tokens.textPrimary))
                            .clickable(role = Role.Button) { vm.interactWithNote(InteractAction.FOLLOW) }
                            .padding(horizontal = 16.dp, vertical = 7.dp),
                        style = PhoneTypography.label.copy(fontSize = 13.5.sp, fontWeight = FontWeight.SemiBold),
                        color = if (followed) tokens.textPrimary else tokens.canvas, maxLines = 1,
                    )
                }
            }
            if (tweet.text.isNotEmpty()) SelectionContainer { TweetText(vm, card.source, tweet.text, PhoneTypography.body.copy(fontSize = 16.sp, lineHeight = 26.sp)) }
            TweetAttachments(vm, card, tweet, translationLines = Int.MAX_VALUE, onImage = onImage)
            val stats = listOf(tweet.views to "次查看", tweet.reposts to "转帖", tweet.likes to "喜欢", tweet.bookmarks to "书签")
                .filter { it.first > 0 }.map { "${compactCount(it.first)} ${it.second}" }
            val line = (listOf(tweet.time) + stats).filter { it.isNotEmpty() }.joinToString(" · ")
            if (line.isNotEmpty()) PhoneText(line, style = PhoneTypography.caption.copy(lineHeight = 20.sp), color = tokens.noteAuthor)
        }
        PhoneHairlineDivider(Modifier)
    }
}
