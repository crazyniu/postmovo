package com.postmovo.app

import android.content.ContentValues
import android.content.Intent
import android.graphics.Bitmap
import android.media.MediaMetadataRetriever
import android.net.Uri
import android.os.Build
import android.os.Environment
import android.os.Handler
import android.os.Looper
import android.provider.MediaStore
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.IOException
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import kotlin.concurrent.thread

class MainActivity : FlutterActivity() {
    private var films: ExecutorService? = null

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "postmovo/phone").setMethodCallHandler { call, result ->
            when (call.method) {
                "keep" -> {
                    val path = call.argument<String>("path")!!
                    val name = call.argument<String>("name")!!
                    val mime = call.argument<String>("mime")!!
                    thread {
                        val done = try { keep(File(path), name, mime) } catch (_: Exception) { false }
                        Handler(Looper.getMainLooper()).post { result.success(done) }
                    }
                }
                "open" -> result.success(open(call.argument<String>("app")!!))
                else -> result.notImplemented()
            }
        }
        val worker = Executors.newSingleThreadExecutor().also { films = it }
        val screen = Handler(Looper.getMainLooper())
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "postmovo/film")
            .setMethodCallHandler { call, result ->
                if (call.method != "frame") return@setMethodCallHandler result.notImplemented()
                worker.execute {
                    val picture = try { frame(call) } catch (_: Exception) { null }
                    screen.post { result.success(picture) }
                }
            }
    }

    /** Puts a file among the phone's pictures. Before Android 10 that needs the right to all files,
     *  which the app does not ask for: there the file is shared instead. */
    private fun keep(file: File, name: String, mime: String): Boolean {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) return false
        val video = mime.startsWith("video/")
        val place = if (video) MediaStore.Video.Media.EXTERNAL_CONTENT_URI else MediaStore.Images.Media.EXTERNAL_CONTENT_URI
        val folder = if (video) Environment.DIRECTORY_MOVIES else Environment.DIRECTORY_PICTURES
        // Opened a second time, the page finds its pictures where it put them.
        contentResolver.query(
            place, arrayOf(MediaStore.MediaColumns._ID),
            "${MediaStore.MediaColumns.RELATIVE_PATH} = ? AND ${MediaStore.MediaColumns.DISPLAY_NAME} LIKE ?",
            arrayOf("$folder/PostMovo/", "$name%"), null,
        )?.use { if (it.count > 0) return true }
        val values = ContentValues().apply {
            put(MediaStore.MediaColumns.DISPLAY_NAME, name)
            put(MediaStore.MediaColumns.MIME_TYPE, mime)
            put(MediaStore.MediaColumns.RELATIVE_PATH, "$folder/PostMovo")
            put(MediaStore.MediaColumns.IS_PENDING, 1)
        }
        val item: Uri = contentResolver.insert(place, values) ?: return false
        try {
            val out = contentResolver.openOutputStream(item) ?: throw IOException("no place for the file")
            out.use { file.inputStream().use { from -> from.copyTo(it) } }
        } catch (e: IOException) {
            contentResolver.delete(item, null, null)
            throw e
        }
        values.clear()
        values.put(MediaStore.MediaColumns.IS_PENDING, 0)
        contentResolver.update(item, values, null, null)
        return true
    }

    private fun open(app: String): Boolean {
        val start = packageManager.getLaunchIntentForPackage(app) ?: return false
        startActivity(start.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
        return true
    }

    override fun cleanUpFlutterEngine(flutterEngine: FlutterEngine) {
        films?.shutdown()
        super.cleanUpFlutterEngine(flutterEngine)
    }

    /** One picture of a film as JPEG, upright, no larger than asked for. */
    private fun frame(call: MethodCall): ByteArray? {
        val film = call.argument<String>("film")!!
        val at = call.argument<Number>("at")!!.toLong() * 1000
        val size = call.argument<Int>("size")!!
        val reader = MediaMetadataRetriever()
        try {
            if (film.startsWith("/")) reader.setDataSource(film)
            else reader.setDataSource(film, call.argument<Map<String, String>>("headers") ?: emptyMap())
            val near = MediaMetadataRetriever.OPTION_CLOSEST
            val picture = (
                if (Build.VERSION.SDK_INT >= 27) reader.getScaledFrameAtTime(at, near, size, size)
                else reader.getFrameAtTime(at, near)
            ) ?: return null
            val out = ByteArrayOutputStream()
            picture.compress(Bitmap.CompressFormat.JPEG, 88, out)
            picture.recycle()
            return out.toByteArray()
        } finally {
            reader.release()
        }
    }
}
