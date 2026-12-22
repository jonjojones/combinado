plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.plugin.compose")
}

fun setting(name: String): String = providers.gradleProperty(name).get()

android {
    namespace = "dev.local.agreements"
    compileSdk {
        version = release(37) { minorApiLevel = 1 }
    }

    defaultConfig {
        applicationId = setting("appId")
        minSdk = 26
        targetSdk = 36
        versionCode = 1
        versionName = "0.1.0"
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
        resValue("string", "app_name", setting("appDisplayName"))
    }

    buildFeatures {
        compose = true
        buildConfig = true
        resValues = true
    }

    buildTypes {
        debug {
            buildConfigField("String", "API_BASE_URL", "\"" + setting("apiBaseUrlDebug") + "\"")
            buildConfigField("String", "WEB_BASE_URL", "\"" + setting("webBaseUrlDebug") + "\"")
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            buildConfigField("String", "API_BASE_URL", "\"" + setting("apiBaseUrlRelease") + "\"")
            buildConfigField("String", "WEB_BASE_URL", "\"" + setting("webBaseUrlRelease") + "\"")
        }
    }

    sourceSets.named("main") {
        assets.directories.add("../../../packages/shared/strings")
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    lint {
        abortOnError = true
    }
}

tasks.withType<Test>().configureEach {
    // Tests read the shared copy and fixtures, so a change there must rerun them.
    inputs.dir(rootProject.layout.projectDirectory.dir("../../packages/shared"))
}

dependencies {
    implementation(project(":api-client"))

    implementation(platform("androidx.compose:compose-bom:2026.12.00"))
    implementation("androidx.compose.material3:material3")
    implementation("androidx.activity:activity-compose:1.13.0")
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.11.1")
    implementation("androidx.lifecycle:lifecycle-runtime-compose:2.11.1")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.11.0")

    testImplementation("junit:junit:4.13.2")

    androidTestImplementation(platform("androidx.compose:compose-bom:2026.12.00"))
    androidTestImplementation("androidx.compose.ui:ui-test-junit4")
    androidTestImplementation("androidx.test.ext:junit:1.3.0")
    androidTestImplementation("androidx.test:runner:1.7.0")
    debugImplementation("androidx.compose.ui:ui-test-manifest")
}
