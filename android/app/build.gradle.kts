plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

val repoRoot: File = rootDir.parentFile
val makeVersion = Regex("""^VERSION := v(\S+)""", RegexOption.MULTILINE).find(File(repoRoot, "Makefile").readText())?.groupValues?.get(1) ?: "0.0.0"
val appVersion = (findProperty("formnetVersion") as String?)?.takeIf { it.isNotBlank() } ?: makeVersion
val numbers = appVersion.substringBefore('-').split('.').map { it.toIntOrNull() ?: 0 } + listOf(0, 0, 0)
val staged = File(rootDir, "staged")
fun signing(name: String): String? = listOf("FORMAI_ANDROID_$name", "FORMPDF_ANDROID_$name").firstNotNullOfOrNull { key -> System.getenv(key)?.takeIf { it.isNotBlank() } }
val keystore = signing("KEYSTORE")?.takeIf { File(it).isFile }

android {
    namespace = "ai.nodemode.formnet"
    compileSdk = 35

    defaultConfig {
        applicationId = "ai.nodemode.formnet"
        minSdk = 34
        targetSdk = 35
        versionCode = numbers[0] * 1_000_000 + numbers[1] * 1_000 + numbers[2]
        versionName = appVersion
        ndk {
            abiFilters += listOf("arm64-v8a")
        }
    }

    signingConfigs {
        if (keystore != null) {
            create("release") {
                storeFile = File(keystore)
                storePassword = signing("KEYSTORE_PASSWORD")
                keyAlias = signing("KEY_ALIAS")
                keyPassword = signing("KEY_PASSWORD")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            signingConfig = signingConfigs.getByName(if (keystore != null) "release" else "debug")
        }
    }

    buildFeatures {
        buildConfig = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    sourceSets {
        getByName("main") {
            assets.srcDirs(File(staged, "assets"))
            jniLibs.srcDirs(File(staged, "jniLibs"))
        }
    }

    packaging {
        jniLibs {
            useLegacyPackaging = true
        }
    }
}

kotlin {
    compilerOptions {
        jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17)
    }
}

dependencies {
    implementation("androidx.appcompat:appcompat:1.7.1")
    implementation("androidx.activity:activity-ktx:1.10.1")
    implementation("androidx.webkit:webkit:1.14.0")
}
