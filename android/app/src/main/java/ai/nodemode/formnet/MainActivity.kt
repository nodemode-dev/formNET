package ai.nodemode.formnet

import android.annotation.SuppressLint
import android.content.ActivityNotFoundException
import android.content.ContentResolver
import android.content.Intent
import android.content.res.Configuration
import android.graphics.Color
import android.hardware.input.InputManager
import android.net.Uri
import android.os.Bundle
import android.view.InputDevice
import android.view.View
import android.view.ViewGroup
import android.webkit.JavascriptInterface
import android.webkit.RenderProcessGoneDetail
import android.webkit.URLUtil
import android.webkit.ValueCallback
import android.webkit.WebChromeClient
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.FrameLayout
import android.widget.TextView
import android.widget.Toast
import androidx.activity.OnBackPressedCallback
import androidx.activity.result.contract.ActivityResultContracts
import androidx.appcompat.app.AppCompatActivity
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.webkit.ScriptHandler
import androidx.webkit.WebViewCompat
import androidx.webkit.WebViewFeature
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.Executors

class MainActivity : AppCompatActivity() {
    private lateinit var root: FrameLayout
    private var web: WebView? = null
    private var origin: String? = null
    private var shown = false
    private var loaded = false
    private val incoming = mutableListOf<JSONObject>()
    private val io = Executors.newSingleThreadExecutor()
    private var choosing: ValueCallback<Array<Uri>>? = null
    private var saving: String? = null
    private var form = ""
    private var platform: ScriptHandler? = null
    private var session: ScriptHandler? = null
    private var asking: String? = null

    private val engine: Engine get() = (application as FormnetApp).engine

    private val allow = registerForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        asking?.let { done(it, if (granted) "yes" else "") }
        asking = null
    }

    private val devices = object : InputManager.InputDeviceListener {
        override fun onInputDeviceAdded(deviceId: Int) = reform()
        override fun onInputDeviceRemoved(deviceId: Int) = reform()
        override fun onInputDeviceChanged(deviceId: Int) = reform()
    }

    private val chooser = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        val callback = choosing ?: return@registerForActivityResult
        choosing = null
        val data = result.data
        val clips = data?.clipData
        val picked = when {
            result.resultCode != RESULT_OK -> null
            clips != null -> Array(clips.itemCount) { clips.getItemAt(it).uri }
            data?.data != null -> arrayOf(data.data!!)
            else -> null
        }
        callback.onReceiveValue(picked)
    }

    private val saver = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        val from = saving ?: return@registerForActivityResult
        saving = null
        val uri = result.data?.data
        if (result.resultCode != RESULT_OK || uri == null) return@registerForActivityResult
        io.execute {
            val ok = Files.download(this, from, uri)
            if (!ok) runOnUiThread { Toast.makeText(this, R.string.save_failed, Toast.LENGTH_LONG).show() }
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        root = FrameLayout(this).apply { setBackgroundColor(Color.rgb(10, 10, 10)) }
        setContentView(root)
        ViewCompat.setOnApplyWindowInsetsListener(root) { view, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout() or WindowInsetsCompat.Type.ime())
            view.setPadding(bars.left, bars.top, bars.right, bars.bottom)
            WindowInsetsCompat.CONSUMED
        }
        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                moveTaskToBack(true)
            }
        })
        take(intent)
        if (!WebViewFeature.isFeatureSupported(WebViewFeature.DOCUMENT_START_SCRIPT)) {
            say(getString(R.string.webview_old))
            return
        }
        engine.onStopped = { say(getString(R.string.engine_stopped)) }
        engine.whenReady { result ->
            result.onSuccess { open(it) }.onFailure {
                say(if (it is Engine.StartError && it.plain) it.message.orEmpty() else getString(R.string.engine_failed, it.message ?: it.javaClass.simpleName))
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        take(intent)
    }

    override fun onConfigurationChanged(newConfig: Configuration) {
        super.onConfigurationChanged(newConfig)
        reform()
    }

    override fun onStart() {
        super.onStart()
        (getSystemService(INPUT_SERVICE) as InputManager).registerInputDeviceListener(devices, null)
        reform()
    }

    override fun onStop() {
        (getSystemService(INPUT_SERVICE) as InputManager).unregisterInputDeviceListener(devices)
        super.onStop()
    }

    override fun onDestroy() {
        engine.onStopped = null
        web?.let {
            root.removeView(it)
            it.destroy()
        }
        web = null
        super.onDestroy()
    }

    private fun pointer(): Boolean = InputDevice.getDeviceIds().any { id ->
        InputDevice.getDevice(id)?.let { !it.isVirtual && (it.supportsSource(InputDevice.SOURCE_MOUSE) || it.supportsSource(InputDevice.SOURCE_TOUCHPAD)) } == true
    }

    private fun formFactor(): String {
        val wide = resources.configuration.screenWidthDp
        return when {
            wide >= 1024 && pointer() -> "desktop"
            wide >= 600 -> "tablet"
            else -> "phone"
        }
    }

    private fun platformScript(): String = "window.__FORM_PLATFORM__ = Object.freeze({os: \"android\", form: \"$form\"});"

    private fun reform() {
        val now = formFactor()
        if (now == form) return
        form = now
        val view = web ?: return
        val here = origin ?: return
        platform?.remove()
        platform = WebViewCompat.addDocumentStartJavaScript(view, platformScript(), setOf(here))
        view.evaluateJavascript("${platformScript()}document.documentElement.setAttribute('data-form', '$form');window.dispatchEvent(new CustomEvent('form-platform'));", null)
    }

    private fun say(text: String) {
        web?.let {
            root.removeView(it)
            it.destroy()
        }
        web = null
        root.removeAllViews()
        root.addView(TextView(this).apply {
            setTextColor(Color.rgb(237, 237, 237))
            textSize = 16f
            setPadding(48, 48, 48, 48)
            this.text = text
        })
    }

    private fun take(intent: Intent?) {
        if (intent == null) return
        val uris: List<Uri> = when (intent.action) {
            Intent.ACTION_VIEW -> listOfNotNull(intent.data)
            Intent.ACTION_SEND -> listOfNotNull(intent.getParcelableExtra(Intent.EXTRA_STREAM, Uri::class.java))
            Intent.ACTION_SEND_MULTIPLE -> intent.getParcelableArrayListExtra(Intent.EXTRA_STREAM, Uri::class.java).orEmpty()
            else -> emptyList()
        }.filter { it.scheme == ContentResolver.SCHEME_CONTENT }
        if (uris.isEmpty()) return
        intent.action = Intent.ACTION_MAIN
        io.execute {
            val batch = "b${System.nanoTime()}"
            var used = 0L
            var taken = 0
            for (uri in uris.take(Files.MAX_FILES)) {
                val file = Files.incoming(this, uri, Files.MAX_TOTAL - used) ?: continue
                used += file.getLong("size")
                taken++
                file.put("batch", batch)
                runOnUiThread { deliver(file) }
            }
            runOnUiThread {
                deliver(JSONObject().put("batch", batch).put("end", true))
                when {
                    taken == 0 -> Toast.makeText(this, R.string.open_failed, Toast.LENGTH_LONG).show()
                    taken < uris.size -> Toast.makeText(this, getString(R.string.open_some, taken, uris.size), Toast.LENGTH_LONG).show()
                }
            }
        }
    }

    private fun deliver(item: JSONObject) {
        if (loaded) hand(item) else incoming.add(item)
    }

    private fun hand(item: JSONObject) {
        web?.evaluateJavascript("(window.__formnetQ=window.__formnetQ||[]).push($item);window.__formnetDrain&&window.__formnetDrain()", null)
    }

    private fun sessionScript(address: Engine.Address): String =
        "if (window.location.origin === ${JSONObject.quote(address.origin)}) { try { window.sessionStorage.setItem(\"formnet.token\", ${JSONObject.quote(address.token)}); window.sessionStorage.setItem(\"formnet.window\", ${JSONObject.quote(address.key)}); } catch (e) {} }"

    @SuppressLint("SetJavaScriptEnabled")
    private fun open(address: Engine.Address) {
        origin = address.origin
        val view = WebView(this)
        web = view
        view.setBackgroundColor(Color.rgb(10, 10, 10))
        view.visibility = View.INVISIBLE
        view.settings.apply {
            javaScriptEnabled = true
            domStorageEnabled = true
            allowFileAccess = false
            allowContentAccess = true
            setSupportMultipleWindows(false)
            setSupportZoom(false)
            builtInZoomControls = false
            displayZoomControls = false
            textZoom = 100
            mediaPlaybackRequiresUserGesture = true
            userAgentString = "$userAgentString FormNET-Android/${BuildConfig.VERSION_NAME}"
        }
        form = formFactor()
        session = WebViewCompat.addDocumentStartJavaScript(view, sessionScript(address), setOf(address.origin))
        platform = WebViewCompat.addDocumentStartJavaScript(view, platformScript(), setOf(address.origin))
        view.addJavascriptInterface(Bridge(), "FormnetAndroid")
        view.setDownloadListener { url, _, disposition, mime, _ ->
            if (!ours(Uri.parse(url))) return@setDownloadListener
            saving = url
            val ask = Intent(Intent.ACTION_CREATE_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE)
                .setType(mime.ifBlank { "application/octet-stream" })
                .putExtra(Intent.EXTRA_TITLE, URLUtil.guessFileName(url, disposition, mime))
            try {
                saver.launch(ask)
            } catch (_: ActivityNotFoundException) {
                saving = null
            }
        }
        view.webViewClient = object : WebViewClient() {
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                if (ours(request.url)) return false
                runCatching { startActivity(Intent(Intent.ACTION_VIEW, request.url).addCategory(Intent.CATEGORY_BROWSABLE)) }
                return true
            }

            override fun onPageFinished(view: WebView, url: String?) {
                if (!ours(Uri.parse(url ?: ""))) return
                loaded = true
                if (!shown) {
                    shown = true
                    view.visibility = View.VISIBLE
                }
                if (incoming.isNotEmpty()) {
                    incoming.forEach { hand(it) }
                    incoming.clear()
                }
            }

            override fun onRenderProcessGone(view: WebView, detail: RenderProcessGoneDetail): Boolean {
                root.removeView(view)
                view.destroy()
                web = null
                loaded = false
                shown = false
                recreate()
                return true
            }
        }
        view.webChromeClient = object : WebChromeClient() {
            override fun onShowFileChooser(view: WebView, callback: ValueCallback<Array<Uri>>, params: FileChooserParams): Boolean {
                choosing?.onReceiveValue(null)
                choosing = callback
                val types = params.acceptTypes.flatMap { it.split(',') }.map { it.trim() }.filter { it.contains('/') }
                val pick = Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).apply {
                    type = "*/*"
                    if (types.isNotEmpty()) putExtra(Intent.EXTRA_MIME_TYPES, (types + "application/octet-stream").distinct().toTypedArray())
                    putExtra(Intent.EXTRA_ALLOW_MULTIPLE, params.mode == FileChooserParams.MODE_OPEN_MULTIPLE)
                }
                return try {
                    chooser.launch(pick)
                    true
                } catch (_: ActivityNotFoundException) {
                    choosing = null
                    false
                }
            }
        }
        root.removeAllViews()
        root.addView(view, FrameLayout.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT))
        view.loadUrl("${address.origin}/")
    }

    private fun ours(uri: Uri): Boolean {
        val here = origin?.let { Uri.parse(it) } ?: return false
        return uri.scheme == "http" && uri.host == here.host && uri.port == here.port
    }

    private fun done(token: String, label: String) {
        web?.evaluateJavascript("window.__formnetAndroidDone && window.__formnetAndroidDone(${JSONObject.quote(token)}, ${JSONObject.quote(label)})", null)
    }

    private fun onOurs(token: String, action: () -> Unit) {
        runOnUiThread {
            val view = web
            if (view == null || !ours(Uri.parse(view.url ?: ""))) {
                done(token, "")
                return@runOnUiThread
            }
            action()
        }
    }

    inner class Bridge {
        @JavascriptInterface
        fun termuxState(token: String) = onOurs(token) {
            val installed = Termux.installed(this@MainActivity)
            done(token, JSONObject().put("installed", installed).put("permission", installed && Termux.permitted(this@MainActivity)).toString())
        }

        @JavascriptInterface
        fun termuxAllow(token: String) = onOurs(token) {
            asking?.let { done(it, "") }
            asking = token
            allow.launch(Termux.PERMISSION)
        }

        @JavascriptInterface
        fun termuxCheck(token: String) = onOurs(token) {
            Termux.probe(this@MainActivity) { state ->
                val found = state.found.map { it.program }
                done(token, JSONObject().put("ok", state.answered).put("found", JSONArray(found)).put("error", if (state.answered) "" else state.note).toString())
            }
        }

        @JavascriptInterface
        fun termuxRun(token: String, program: String) = onOurs(token) {
            val agent = Termux.AGENTS.firstOrNull { it.program == program }
            done(token, if (agent != null && Termux.start(this@MainActivity, agent.id)) "ok" else "")
        }
    }
}
