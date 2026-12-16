package ai.nodemode.formnet

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import android.util.Base64
import org.json.JSONObject
import java.io.ByteArrayOutputStream
import java.net.HttpURLConnection
import java.net.URL

object Files {
    private const val MAX_BYTES = 50L * 1024 * 1024
    const val MAX_TOTAL = 100L * 1024 * 1024
    const val MAX_FILES = 20

    fun displayName(context: Context, uri: Uri): String? = runCatching {
        context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { cursor ->
            if (cursor.moveToFirst()) cursor.getString(0) else null
        }
    }.getOrNull() ?: uri.lastPathSegment?.substringAfterLast('/')

    fun incoming(context: Context, uri: Uri, room: Long): JSONObject? = runCatching {
        val cap = minOf(MAX_BYTES, room)
        if (cap <= 0) return null
        val out = ByteArrayOutputStream()
        context.contentResolver.openInputStream(uri)?.use { input ->
            val buffer = ByteArray(64 * 1024)
            var total = 0L
            while (true) {
                val n = input.read(buffer)
                if (n < 0) break
                total += n
                if (total > cap) return null
                out.write(buffer, 0, n)
            }
        } ?: return null
        val name = displayName(context, uri)?.replace(Regex("[\\\\/:*?\"<>|]"), "_")?.take(120)?.ifBlank { null } ?: "Imported file"
        val mime = context.contentResolver.getType(uri).orEmpty()
        JSONObject().put("name", name).put("mime", mime).put("size", out.size()).put("data", Base64.encodeToString(out.toByteArray(), Base64.NO_WRAP))
    }.getOrNull()

    fun download(context: Context, from: String, to: Uri): Boolean = runCatching {
        val connection = URL(from).openConnection() as HttpURLConnection
        connection.instanceFollowRedirects = false
        connection.connectTimeout = 15000
        connection.readTimeout = 120000
        try {
            if (connection.responseCode !in 200..299) return false
            context.contentResolver.openOutputStream(to, "wt")?.use { out -> connection.inputStream.use { it.copyTo(out) } } != null
        } finally {
            connection.disconnect()
        }
    }.getOrDefault(false)
}
