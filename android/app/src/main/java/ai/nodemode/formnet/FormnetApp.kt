package ai.nodemode.formnet

import android.app.Application

class FormnetApp : Application() {
    val engine: Engine by lazy { Engine(this) }
}
