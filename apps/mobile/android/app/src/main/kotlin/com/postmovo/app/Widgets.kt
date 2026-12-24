package com.postmovo.app

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.content.Context
import android.content.SharedPreferences
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.BitmapShader
import android.graphics.Canvas
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.Shader
import android.net.Uri
import android.os.Bundle
import android.text.format.DateFormat
import android.view.View
import android.widget.RemoteViews
import es.antonborri.home_widget.HomeWidgetLaunchIntent
import es.antonborri.home_widget.HomeWidgetPlugin
import es.antonborri.home_widget.HomeWidgetProvider
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.util.Calendar
import java.util.Date

/** What the app left for the widgets (lib/features/widget/today_widget.dart). */
private class Left(data: SharedPreferences) {
    private val all = try { JSONObject(data.getString("today", null) ?: "{}") } catch (_: JSONException) { JSONObject() }
    private val words = all.optJSONObject("words") ?: JSONObject()
    val known = all.has("words")
    val signedOut = all.optBoolean("signed_out")

    fun word(key: String): String = words.optString(key)

    /** The rest of today, by the clock of this moment. What waits for the person stays. */
    fun coming(): List<JSONObject> {
        val now = System.currentTimeMillis()
        val end = Calendar.getInstance().apply {
            add(Calendar.DATE, 1); set(Calendar.HOUR_OF_DAY, 0); set(Calendar.MINUTE, 0); set(Calendar.SECOND, 0)
        }.timeInMillis
        val items = all.optJSONArray("items") ?: JSONArray()
        return (0 until items.length()).map(items::getJSONObject)
            .filter { (it.getLong("at") >= now || it.optBoolean("turn")) && it.getLong("at") < end }
    }
}

private fun door(context: Context, path: String): PendingIntent =
    HomeWidgetLaunchIntent.getActivity(context, MainActivity::class.java, Uri.parse("postmovo-widget://app$path"))

private fun JSONObject.text(key: String): String? = if (isNull(key)) null else optString(key).ifEmpty { null }

/** The next posts and free times of today. */
class TodayWidget : HomeWidgetProvider() {
    override fun onUpdate(context: Context, appWidgetManager: AppWidgetManager, appWidgetIds: IntArray, widgetData: SharedPreferences) {
        val left = Left(widgetData)
        for (id in appWidgetIds) {
            appWidgetManager.updateAppWidget(id, draw(context, left, appWidgetManager.getAppWidgetOptions(id)))
        }
    }

    override fun onAppWidgetOptionsChanged(context: Context, manager: AppWidgetManager, id: Int, options: Bundle) =
        manager.updateAppWidget(id, draw(context, Left(HomeWidgetPlugin.getData(context)), options))

    private fun draw(context: Context, left: Left, options: Bundle): RemoteViews {
        val views = RemoteViews(context.packageName, R.layout.widget_today)
        val items = left.coming()
        // The next post leads; a free time only when nothing is planned.
        val next = items.firstOrNull { !it.optBoolean("free") } ?: items.firstOrNull()
        val rest = items.filter { it !== next }
        views.setOnClickPendingIntent(R.id.widget_plus, door(context, "/compose"))
        views.setContentDescription(R.id.widget_plus, left.word("write"))
        views.removeAllViews(R.id.widget_marks)
        views.removeAllViews(R.id.widget_rows)
        if (next == null) {
            val out = left.signedOut || !left.known
            views.setTextViewText(R.id.widget_head, if (out) left.word("sign_in").ifEmpty { "PostMovo" } else left.word("none"))
            views.setTextViewText(R.id.widget_text, if (out) "" else left.word("none_text"))
            views.setViewVisibility(R.id.widget_text, if (out) View.GONE else View.VISIBLE)
            views.setViewVisibility(R.id.widget_plus, if (out) View.GONE else View.VISIBLE)
            views.setViewVisibility(R.id.widget_cover, View.GONE)
            views.setOnClickPendingIntent(R.id.widget_root, door(context, "/posts"))
            return views
        }
        views.setViewVisibility(R.id.widget_plus, View.VISIBLE)
        val time = clock(context, next)
        views.setTextViewText(
            R.id.widget_head,
            if (next.optBoolean("turn")) left.word("turn") else left.word("next").replace("{time}", time),
        )
        val words = if (next.optBoolean("free")) left.word("free") else next.optString("text")
        views.setTextViewText(R.id.widget_text, words)
        views.setViewVisibility(R.id.widget_text, if (words.isEmpty()) View.GONE else View.VISIBLE)
        views.setOnClickPendingIntent(R.id.widget_root, door(context, next.optString("path")))
        val wide = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MIN_WIDTH) >= 250
        val cover = if (wide) next.text("cover")?.let { rounded(context, it) } else null
        views.setViewVisibility(R.id.widget_cover, if (cover == null) View.GONE else View.VISIBLE)
        if (cover != null) views.setImageViewBitmap(R.id.widget_cover, cover)

        val marks = next.optJSONArray("networks") ?: JSONArray()
        for (i in 0 until marks.length()) {
            val mark = BitmapFactory.decodeFile(marks.getString(i)) ?: continue
            views.addView(R.id.widget_marks, RemoteViews(context.packageName, R.layout.widget_mark).apply {
                setImageViewBitmap(R.id.widget_mark, mark)
            })
        }
        val high = options.getInt(AppWidgetManager.OPTION_APPWIDGET_MAX_HEIGHT)
        val rows = when {
            high >= 220 -> 4
            high >= 155 -> 2
            high >= 140 -> 1
            else -> 0
        }
        for (item in rest.take(rows)) {
            views.addView(R.id.widget_rows, RemoteViews(context.packageName, R.layout.widget_row).apply {
                setTextViewText(R.id.widget_row_time, clock(context, item))
                setTextViewText(R.id.widget_row_text, if (item.optBoolean("free")) left.word("free") else item.optString("text"))
                setOnClickPendingIntent(R.id.widget_row, door(context, item.optString("path")))
            })
        }
        return views
    }

    private fun clock(context: Context, item: JSONObject): String =
        DateFormat.getTimeFormat(context).format(Date(item.getLong("at")))

    /** The picture cut to its place, with round corners. */
    private fun rounded(context: Context, path: String): Bitmap? {
        val from = BitmapFactory.decodeFile(path) ?: return null
        val dense = minOf(context.resources.displayMetrics.density, 2.5f)
        val width = (96 * dense).toInt()
        val height = (126 * dense).toInt()
        val scale = maxOf(width / from.width.toFloat(), height / from.height.toFloat())
        val to = Bitmap.createBitmap(width, height, Bitmap.Config.ARGB_8888)
        val paint = Paint(Paint.ANTI_ALIAS_FLAG or Paint.FILTER_BITMAP_FLAG).apply {
            shader = BitmapShader(from, Shader.TileMode.CLAMP, Shader.TileMode.CLAMP).apply {
                setLocalMatrix(Matrix().apply {
                    setScale(scale, scale)
                    postTranslate((width - from.width * scale) / 2, (height - from.height * scale) / 2)
                })
            }
        }
        Canvas(to).drawRoundRect(0f, 0f, width.toFloat(), height.toFloat(), 16 * dense, 16 * dense, paint)
        return to
    }
}

/** Three ways to start something new. */
class NewWidget : HomeWidgetProvider() {
    override fun onUpdate(context: Context, appWidgetManager: AppWidgetManager, appWidgetIds: IntArray, widgetData: SharedPreferences) {
        val views = draw(context, Left(widgetData))
        for (id in appWidgetIds) appWidgetManager.updateAppWidget(id, views)
    }

    private fun draw(context: Context, left: Left) = RemoteViews(context.packageName, R.layout.widget_new).apply {
        if (left.known) {
            setTextViewText(R.id.widget_idea_text, left.word("idea"))
            setTextViewText(R.id.widget_photo_text, left.word("photo"))
            setContentDescription(R.id.widget_plus, left.word("write"))
        }
        setOnClickPendingIntent(R.id.widget_plus, door(context, "/compose"))
        setOnClickPendingIntent(R.id.widget_root, door(context, "/compose"))
        setOnClickPendingIntent(R.id.widget_idea, door(context, "/ideas/new"))
        setOnClickPendingIntent(R.id.widget_photo, door(context, "/compose?from=photos"))
    }
}
