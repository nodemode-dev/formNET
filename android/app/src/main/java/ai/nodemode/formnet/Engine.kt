package ai.nodemode.formnet

import android.content.Context
import android.os.Handler
import android.os.Looper
import java.io.File
import java.security.SecureRandom
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit

class Engine(private val context: Context) {
    data class Address(val origin: String, val token: String, val key: String)

    class StartError(message: String, val plain: Boolean) : Exception(message)

    private val program = File(context.applicationInfo.nativeLibraryDir, "libformnet_server.so")
    val data: File = File(context.filesDir, "formnet").apply { mkdirs() }
    private val worker = Executors.newSingleThreadExecutor { task -> Thread(task, "formnet-engine").apply { isDaemon = true } }
    private val main = Handler(Looper.getMainLooper())
    private val waiting = mutableListOf<(Result<Address>) -> Unit>()
    private var outcome: Result<Address>? = null
    private var starting = false
    private var process: Process? = null
    var onStopped: (() -> Unit)? = null

    private fun hex(bytes: ByteArray): ByteArray {
        val digits = "0123456789abcdef".toByteArray()
        val out = ByteArray(bytes.size * 2 + 1)
        bytes.forEachIndexed { i, b ->
            out[i * 2] = digits[(b.toInt() shr 4) and 15]
            out[i * 2 + 1] = digits[b.toInt() and 15]
        }
        out[out.size - 1] = '\n'.code.toByte()
        return out
    }

    private fun launch(): Address {
        if (!program.canExecute()) throw StartError("its server program is missing from this build", false)
        val raw = try {
            FormSecretKey.load(context, ALIAS)
        } catch (e: SecretKeyError) {
            throw StartError(e.message ?: "", true)
        }
        val line = hex(raw)
        raw.fill(0)
        val token = ByteArray(24).also { SecureRandom().nextBytes(it) }.joinToString("") { "%02x".format(it) }
        val builder = ProcessBuilder(program.absolutePath, "serve")
        builder.environment().apply {
            put("FORMNET_DESKTOP", "1")
            put("FORMNET_KEY_PIPE", "1")
            put("FORMNET_TOKEN", token)
            put("FORMNET_DATA", data.absolutePath)
            put("FORMNET_ADDR", "127.0.0.1:8760")
            put("FORMNET_PROXY_ADDR", "127.0.0.1:8761")
            put("HOME", context.filesDir.absolutePath)
            put("TMPDIR", context.cacheDir.absolutePath)
        }
        builder.directory(context.filesDir)
        builder.redirectErrorStream(true)
        val started = try {
            builder.start()
        } catch (e: Exception) {
            line.fill(0)
            throw e
        }
        process = started
        try {
            started.outputStream.write(line)
            started.outputStream.flush()
        } catch (e: java.io.IOException) {
            started.destroy()
            throw StartError("its server closed before it took its data key", false)
        } finally {
            line.fill(0)
        }
        val lines = started.inputStream.bufferedReader()
        var key = ""
        var origin = ""
        val tail = ArrayDeque<String>()
        val reader = Executors.newSingleThreadExecutor()
        val found = reader.submit<Unit> {
            while (origin.isEmpty()) {
                val text = (lines.readLine() ?: break).trim()
                when {
                    text.startsWith(KEY_LINE) -> key = text.removePrefix(KEY_LINE).trim()
                    text.startsWith(READY) -> origin = "http://127.0.0.1:" + text.removePrefix(READY).trim().trimEnd('/')
                    else -> {
                        if (!text.contains("token=")) tail.addLast(text)
                        if (tail.size > 6) tail.removeFirst()
                    }
                }
            }
        }
        runCatching { found.get(90, TimeUnit.SECONDS) }
        reader.shutdownNow()
        if (origin.isEmpty() || key.length < 32) {
            started.destroy()
            throw StartError(tail.lastOrNull { it.isNotEmpty() } ?: "it gave no address", false)
        }
        if (!started.isAlive) throw StartError("its server stopped as it started", false)
        EngineProvider.publish(origin, key)
        worker.execute {
            runCatching { while (lines.readLine() != null) Unit }
            runCatching { started.waitFor() }
            EngineProvider.clear()
            main.post {
                if (process === started) {
                    process = null
                    outcome = null
                    onStopped?.invoke()
                }
            }
        }
        return Address(origin, token, key)
    }

    fun whenReady(done: (Result<Address>) -> Unit) {
        outcome?.let { done(it); return }
        waiting.add(done)
        if (starting) return
        starting = true
        Thread({
            val launched = runCatching { launch() }
            val ran = process
            launched.onFailure { EngineProvider.clear() }
            main.post {
                val result = if (launched.isSuccess && (process !== ran || ran?.isAlive != true)) {
                    EngineProvider.clear()
                    Result.failure(StartError("its server stopped as it started", false))
                } else launched
                outcome = result.takeIf { it.isSuccess }
                starting = false
                val calls = waiting.toList()
                waiting.clear()
                calls.forEach { it(result) }
            }
        }, "formnet-start").apply { isDaemon = true }.start()
    }

    companion object {
        private const val ALIAS = "formnet-secrets"
        private const val KEY_LINE = "formnet window key "
        private const val READY = "formnet desktop ready http://127.0.0.1:"
    }
}
