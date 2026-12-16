// AGP 9 compiles Kotlin itself; declaring the Kotlin plugins here pins the compiler to 2.5.0.
plugins {
    id("com.android.application") version "9.4.1" apply false
    id("org.jetbrains.kotlin.jvm") version "2.5.0" apply false
    id("org.jetbrains.kotlin.plugin.compose") version "2.5.0" apply false
    id("org.jetbrains.kotlin.plugin.serialization") version "2.5.0" apply false
    id("org.openapi.generator") version "7.28.0" apply false
}
