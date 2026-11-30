// GX Playground Kotlin 薄宿主 —— 顶层构建脚本。
// AGP + Kotlin Android 插件通过 pluginManagement 解析（见 settings.gradle.kts）。
plugins {
    id("com.android.application") version "8.7.3" apply false
    id("org.jetbrains.kotlin.android") version "2.0.21" apply false
}

tasks.register("clean", Delete::class) {
    delete(layout.buildDirectory)
}
