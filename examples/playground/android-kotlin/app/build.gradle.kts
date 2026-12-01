plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

android {
    namespace = "com.gox.gxhost"
    compileSdk = 34

    defaultConfig {
        applicationId = "com.gox.gxhost"
        minSdk = 24
        targetSdk = 34
        versionCode = 1
        versionName = "1.0-kotlin-host"

        // 仅 arm64 提供 Go c-shared + Rust 静态库（与历史 APK 同构）。
        ndk {
            abiFilters += listOf("arm64-v8a")
        }
    }

    buildTypes {
        getByName("release") {
            isMinifyEnabled = false
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions {
        jvmTarget = "17"
    }

    // jniLibs 默认目录 app/src/main/jniLibs/<abi>/ 下的 libgoandroid.so 与
    // libc++_shared.so 由构建脚本（build.sh）从 Go c-shared 产物拷入。
    sourceSets {
        getByName("main") {
            jniLibs.srcDirs("src/main/jniLibs")
        }
    }
}

dependencies {
    // GameActivity（androidx.games:games-activity）：官方推荐的原生游戏 Activity
    // 宿主，替代已废弃的 NativeActivity。本例用 SurfaceView + JNI，GameActivity
    // 提供稳定的 native 生命周期与输入宿主能力；若其 native-app-glue 干扰
    // wgpu present，可退回普通 android.app.Activity（源码已做双形态兼容，见
    // GxHostActivity.kt 注释）。
    implementation("androidx.games:games-activity:2.0.1")
    implementation("androidx.core:core-ktx:1.13.1")
    implementation("androidx.appcompat:appcompat:1.7.0")
}
