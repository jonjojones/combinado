# Native iOS and Android clients, web/API toolchain, and store requirements

Research date: 2026-12-16. Every link was accessed that day unless the line gives a publication or release date as well. Evidence labels used below:

- **[Verified]**: read in the primary source's raw page, API, registry, release or artifact.
- **[Extract]**: primary source read through an automated page extractor, so wording and detail may be imperfect.
- **[Search]**: only a search-result summary was seen. Weakest evidence.
- **[Vendor claim]**: the vendor's own performance or quality claim.
- **[Third party]**: community or other non-vendor source.
- **[Local]**: read-only inspection of the development Mac.

Everything under "Inferences" is the researcher's judgment. **No build, install, code generator, test or simulator boot was run. The version set and setup recipe are derived from documentation and metadata, not proven by execution.**

## 1. What trade-off does the decision for two native clients accept?

### Takeaway
The owner chose SwiftUI plus Jetpack Compose on 2026-12-16. It buys direct platform access and lean binaries, and costs two implementations, two test stacks and active work against drift.

### Cited Findings
- [Verified] Expo SDK 58 (announced 2026-10-15) ships React Native 0.88 and supports iOS 16.4+ and Android 7+ — [Expo versions](https://docs.expo.dev/versions/latest/), [SDK 58](https://expo.dev/changelog/sdk-58).
- [Verified] Expo can also produce installed apps with native UI, including SwiftUI and Compose components, so "installed native app" alone did not require two codebases — [Expo UI](https://docs.expo.dev/versions/latest/sdk/ui/).
- [Third party, weak] A 2026-12-05 benchmark (emulator, small samples, one author, Compose Multiplatform rather than plain Compose) measured arm64 APKs of 1.26 MB for Compose, 21.51 MB for Expo and 15.93 MB for Flutter; memory of 22.6, 48.6 and 64.8 MB; cold start of 262, 232 and 400 ms. Expo started fastest there — [mobile-stack-benchmark](https://github.com/dunca/mobile-stack-benchmark).
- [Verified] The CocoaPods trunk has been read-only since 2026-12-02; existing builds keep working — [CocoaPods announcement](https://blog.cocoapods.org/CocoaPods-Specs-Repo/).

### Inferences
- Gains: day-one platform APIs, first-party accessibility and tooling, no React Native/Expo upgrade train, smaller Android app.
- Costs: roughly 1.5–2x client UI effort (unsourced estimate), drift risk, two CI stacks, no TypeScript sharing with web, no over-the-air JavaScript fixes.
- CocoaPods and Watchman are not needed for this stack. Use Swift Package Manager.

### Gaps
- No credible comparison on physical 2–4 GB Android phones was found, and no measured data on the effort multiplier.

## 2. Which versions should be pinned, what is missing on this Mac, and how is it set up?

### Takeaway
Upgrade Xcode to 27.3 before downloading a simulator runtime. On Android, do not combine the newest of everything: use AGP 9.4.1, Gradle 9.8.1, Kotlin 2.5.0, JDK 21 and compileSdk 37.1.

### Cited Findings

#### Apple
- [Extract] Xcode 27–27.3 need macOS 26.6+, support deployment targets iOS 15–27, debug on iOS 17+, and include Swift 6.4 — [Xcode support](https://developer.apple.com/support/xcode/).
- [Third party] Xcode 27.3 (27C47) was released 2026-12-14; 27.1 on 2026-10-15 — [Xcode Releases data](https://xcodereleases.com/data.json).
- [Third party, reproduced by a second user] The iOS 27.1 simulator runtime supports only iPhone Duo. A 2026-11-06 comment says 27.0 covers the other iPhones and 27.3 returns to one image for all — [runner-images issue 15000](https://github.com/actions/runner-images/issues/15000) (opened 2026-10-20, open).

#### Android
- [Verified] AGP 9.5.3 is the latest stable, 9.6.0-rc01 exists, 9.4.1 is the latest 9.4 — [Google Maven](https://dl.google.com/dl/android/maven2/com/android/tools/build/gradle/maven-metadata.xml).
- [Verified] Gradle 9.9.4 is current (2026-12-10); 9.8.1 was released 2026-10-07 — [Gradle versions](https://services.gradle.org/versions/all).
- [Verified] Kotlin 2.5.0 was released 2026-12-02 — [Maven Central](https://repo1.maven.org/maven2/org/jetbrains/kotlin/kotlin-gradle-plugin/maven-metadata.xml).
- [Extract] **Kotlin 2.5.0 is fully supported only with Gradle 8.14–9.8.1 and AGP 8.8.2–9.4.1** — [Kotlin Gradle compatibility](https://kotlinlang.org/docs/gradle-configure-project.html).
- [Verified] AGP 9.4 needs Gradle 9.6.0+, JDK 17+ and build-tools 36.0.0 — [AGP 9.4 notes](https://developer.android.com/build/releases/agp-9-4-0-release-notes).
- [Verified] API 37.1 needs AGP 9.3.1+ — [About AGP](https://developer.android.com/build/releases/about-agp).
- [Verified] Compose BOM 2026.12.00 (2026-12-02) maps UI to 1.13.1 and Material 3 to 1.5.0 — [BOM POM](https://dl.google.com/dl/android/maven2/androidx/compose/compose-bom/2026.12.00/compose-bom-2026.12.00.pom).
- [Verified] **Compose UI 1.13.x requires compileSdk 37 with minor level 1 (37.1)**, minSdk 24 and AGP 9.1.0+ — [AAR metadata](https://dl.google.com/dl/android/maven2/androidx/compose/ui/ui-android/1.13.1/ui-android-1.13.1.aar), [Compose UI notes](https://developer.android.com/jetpack/androidx/releases/compose-ui).
- [Verified] **Robolectric needs JDK 21 to run tests against SDK 36**, and its 4.18.1 source sets Java 21 as the minimum for SDK 36 and 37 — [4.16 notes](https://github.com/robolectric/robolectric/releases/tag/robolectric-4.16), [4.18.1 SDK table, lines 78–79](https://github.com/robolectric/robolectric/blob/robolectric-4.18.1/robolectric/src/main/java/org/robolectric/plugins/DefaultSdkProvider.java).
- [Verified] The SDK repository publishes `platforms;android-37.1`, `build-tools;36.0.0` and `platform-tools` — [repository manifest](https://dl.google.com/android/repository/repository2-3.xml).
- [Verified] System images include API 36 `google_apis` arm64. API 37.1 in that repository exists only as `google_apis_ps16k` — [image manifest](https://dl.google.com/android/repository/sys-img/google_apis/sys-img2-3.xml).
- [Verified] Homebrew casks: [zulu@21](https://formulae.brew.sh/api/cask/zulu@21.json) 21.0.13.1, [android-commandlinetools](https://formulae.brew.sh/api/cask/android-commandlinetools.json) 15859902, [android-studio](https://formulae.brew.sh/api/cask/android-studio.json) 2026.2.3.6.

#### Web, API and database
- [Verified] Next.js 16.5.2 (2026-12-15) needs Node 20.9+ — [npm](https://registry.npmjs.org/next). 16.x is Active LTS and 15.x support ends 2027-01-31 — [support policy](https://nextjs.org/support-policy). Advisories of 2026-11-19 were fixed in 16.4.5 — [advisories](https://github.com/advisories?query=next).
- [Verified] React is 19.3.1 — [npm](https://registry.npmjs.org/react).
- [Verified] TypeScript 7.0.2 is latest, but eslint-config-next 16.5.2 has a peer range below 6.1.0; 6.0.3 was released 2026-04-16 — [TypeScript](https://registry.npmjs.org/typescript), [eslint-config-next](https://registry.npmjs.org/eslint-config-next).
- [Verified] Node 24.24.0 is an LTS security release (2026-12-07); several security releases follow 24.14.0 — [Node releases](https://nodejs.org/dist/index.json).
- [Verified] pnpm is 12.29.0, with 10.34.10 as latest 10.x — [npm](https://registry.npmjs.org/pnpm). 10 and 11 are supported until 2027-04-30 — [security policy](https://github.com/pnpm/pnpm/blob/main/SECURITY.md). 10.30.3 has high-severity advisories fixed in 10.34.4/10.34.5 — [advisories](https://github.com/advisories?query=pnpm).
- [Verified] Go 1.27.5 (2026-12-08) has security fixes, including encoding/json, mime/multipart and net/http — [Go history](https://go.dev/doc/devel/release).
- [Verified] PostgreSQL 19.0 was released 2026-11-19; 18.7 is supported until 2030-11-14; 16.16 until 2028-11-09 — [versions](https://www.postgresql.org/versions.json).

#### This Mac
Read-only check at 2026-12-16 09:10 -03. Setup is being done separately, so this is a snapshot. Requirements are linked above.

| Item | [Local] state | Action |
|---|---|---|
| macOS | 27.2 arm64, 32 GiB RAM, ~99 GiB free | OK |
| Xcode | 27.1 (27A9275), Swift 6.4 | Upgrade to 27.3 |
| iOS runtime | Only 18.0 (22A3351) | Add 27.3, keep 18.0 |
| XcodeGen, SwiftLint | Absent | Install XcodeGen; SwiftLint optional |
| swift-format | Bundled with Xcode | OK |
| JDK | None | Install 21 |
| Android SDK, sdkmanager, emulator | None | Install |
| adb | Present at /opt/homebrew/bin/adb (platform-tools cask only) | Avoid two versions on PATH |
| Node | 24.14.0 | 24.24.0 |
| pnpm | 10.30.3 (as reported, not executed) | 10.34.10 minimum, or 12.x |
| Go | 1.27.4 | 1.27.5 |
| psql / Docker CLI | 16.15 / 29.9.3 | Use a PostgreSQL 18 container |
| CocoaPods, Watchman | Absent | Not needed |

### Inferences

#### Recommended pins

| Area | Pin | Reason |
|---|---|---|
| Xcode / Swift | 27.3 / bundled toolchain | Avoids the 27.1 runtime problem |
| iOS deployment target | 18.0 | Share data in section 3 |
| AGP / Gradle / Kotlin | 9.4.1 / 9.8.1 / 2.5.0 | Newest set inside Kotlin's tested range |
| JDK | 21 | AGP accepts 17, but Robolectric on SDK 36/37 does not |
| compileSdk / targetSdk / minSdk | 37.1 / 36 / 26 | Compose, Play policy, Brazilian share |
| Compose BOM | 2026.12.00 | Current stable |
| Node / TypeScript / Next.js | 24.24.0 / 6.0.3 / 16.5.2 | Security patch and lint peer range |
| pnpm | 10.34.10, or 12.x for the new workspace | Security; 10.x ends April 2027 |
| Go / PostgreSQL | 1.27.5 / 18.7 | Patched; mature major |

Do not take AGP 9.5.3, Gradle 9.9.4 or Gradle 9.8.2 until Kotlin lists them as supported.

#### Setup recipe (proposed, not executed)
```sh
# 1. Apple: install Xcode 27.3 from the App Store or developer.apple.com first
sudo xcodebuild -license accept
xcodebuild -runFirstLaunch
xcodebuild -downloadPlatform iOS
xcrun simctl list runtimes            # expect 27.3 and the existing 18.0
brew install xcodegen

# 2. Android
brew install --cask zulu@21
export JAVA_HOME=$(/usr/libexec/java_home -v 21)
brew install --cask android-commandlinetools   # android-studio is optional
export ANDROID_HOME=/opt/homebrew/share/android-commandlinetools
sdkmanager --licenses                          # a person accepts the licenses
sdkmanager "platform-tools" "platforms;android-37.1" "build-tools;36.0.0" "emulator" \
  "system-images;android-36;google_apis;arm64-v8a" \
  "system-images;android-37.1;google_apis_ps16k;arm64-v8a"
export PATH="$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:$PATH"

# 3. Web and API
nvm install 24.24.0
# update pnpm to 10.34.10 (or 12.x) and Go to 1.27.5 with the method that installed them
docker pull postgres:18.7
```
- Commit a Gradle 9.8.1 wrapper with its distribution checksum. Creating it the first time needs Android Studio or a one-time Gradle install.
- Use pg_dump from the container, because the local PostgreSQL 16 client cannot dump an 18 server.
- A physical iPhone is needed for App Attest, realistic push and VoiceOver checks. A low-end physical Android phone is needed for performance checks.

### Gaps
- The pinned set has never been built together. Compatibility of KSP and Hilt with it was not checked.
- Whether an Xcode 27 build runs on the installed iOS 18.0 simulator was not tested.
- The contents of the 27.3 runtime image rest on a community comment.

## 3. What should the iOS stack be?

### Takeaway
Target iOS 18.0 with SwiftUI and Observation, generate the project with XcodeGen, and use platform frameworks directly.

### Cited Findings

#### Share and minimum version
StatCounter Brazil, mobile web traffic, versions at or above N. Sums are the researcher's, from [StatCounter CSV](https://gs.statcounter.com/chart.php?statType_hidden=ios_version&region_hidden=BR&granularity=monthly&device_hidden=mobile&multi-device=true&fromMonthYear=2026-06&toMonthYear=2026-11&csv=1).

| Month 2026 | 15+ | 16+ | 17+ | 18+ | 26+ | 27+ |
|---|---:|---:|---:|---:|---:|---:|
| September | 99.35 | 98.50 | 95.94 | 94.68 | 78.87 | 6.65 |
| October | 99.64 | 99.00 | 96.92 | 95.63 | 80.45 | 20.53 |
| November | 99.59 | 98.77 | 96.48 | 95.49 | 80.91 | 40.22 |

- [Extract] Apple reported 79% of all iPhones worldwide on iOS 26 as of 2026-06-07 — [App Store support](https://developer.apple.com/support/app-store/).
- [Verified] Observation is iOS 17+ and updates views only for properties they read — [migration guide](https://developer.apple.com/documentation/swiftui/migrating-from-the-observable-object-protocol-to-the-observable-macro).

#### Project generation
- [Verified] XcodeGen 2.49.1 (2026-12-10) supports Xcode 27 project formats and synced folders. Its support for the new JSON project format is experimental — [release](https://github.com/yonaskolb/XcodeGen/releases), [spec](https://github.com/yonaskolb/XcodeGen/blob/2.49.1/Docs/ProjectSpec.md).
- [Verified; vendor claim on readability] Xcode 27.2 adds a JSON `.xcproj` format that Apple calls more merge-friendly and easier for coding agents to edit, and that opens in earlier Xcode 27 versions — [27.2 notes](https://developer.apple.com/documentation/xcode-release-notes/xcode-27_2-release-notes).
- [Verified] Tuist is 4.220.0 — [Homebrew](https://formulae.brew.sh/api/cask/tuist.json).
- [Verified] Xcode 27 ships an MCP server and tools for editing String Catalogs, and lets agents boot simulators, install and take screenshots — [Xcode 27 notes](https://developer.apple.com/documentation/xcode-release-notes/xcode-27-release-notes).

#### Platform services
- [Verified] Keychain: use the most restrictive accessibility that works; `ThisDeviceOnly` items do not migrate to another device — [Apple](https://developer.apple.com/documentation/security/restricting-keychain-item-accessibility).
- [Verified] Keychain items can survive reinstall under the same bundle ID, though this is not guaranteed — [Expo SecureStore notes on iOS behavior](https://docs.expo.dev/versions/latest/sdk/securestore/).
- [Verified] Passkeys need an associated domain with `webcredentials` — [Apple](https://developer.apple.com/documentation/authenticationservices/supporting-passkeys).
- [Verified] Universal links need an association file over HTTPS without redirects, one per subdomain, fetched through Apple's CDN — [Apple](https://developer.apple.com/documentation/xcode/supporting-associated-domains).
- [Verified] Associated Domains, Push and App Attest need the paid program — [capabilities](https://developer.apple.com/help/account/reference/supported-capabilities-ios/).
- [Extract] APNs requires the HTTP/2 provider API since 2021-03-31 — [upcoming requirements](https://developer.apple.com/news/upcoming-requirements/).
- [Verified] App Attest needs an availability check with graceful fallback, a server challenge and a key per user per device — [establishing integrity](https://developer.apple.com/documentation/devicecheck/establishing-your-app-s-integrity). TestFlight uses the production environment and onboarding should stay under 100 requests/s — [preparing](https://developer.apple.com/documentation/devicecheck/preparing-to-use-the-app-attest-service).
- [Verified] Live Activities run at most 8 hours active plus up to 4 more on the Lock Screen — [ActivityKit](https://developer.apple.com/documentation/activitykit/displaying-live-data-with-live-activities).

#### Tools
- [Verified] swift-snapshot-testing 1.19.7 (2026-10-21) — [releases](https://github.com/pointfreeco/swift-snapshot-testing/releases). SwiftLint 0.65.1 (2026-08-21) — [releases](https://github.com/realm/SwiftLint/releases).

### Inferences
- **Deployment target 18.0.** It gives up about 1 point against 17, can be tested on the installed runtime, and makes Observation unconditional. Gate iOS 26+ APIs by availability.
- **Project:** commit `project.yml` and `Package.resolved`, use synced folders and local Swift packages, and gitignore the generated project. Reconsider the native JSON format once 27.3 is the baseline. Tuist is not justified until there are many modules.
- **Architecture:** `@Observable` feature models, NavigationStack, repository protocols over the generated client, an actor for session refresh, Swift 6 language mode. No third-party architecture framework.
- **Credentials:** Keychain, device-only. Clear on first launch after install and revoke on the server. Keep invitation secrets and agreement text out of logs.
- **Sign-in:** passkeys as an option with OTP fallback. Neither is identity verification or acceptance of an agreement.
- **Push:** the Go API can call APNs directly with token authentication, so no Firebase on iOS. Payloads carry opaque IDs and neutral text.
- **App Attest:** a later abuse signal, never a hard gate.

| Integration | Verdict |
|---|---|
| Universal links, ShareLink | Build with invitations |
| Photo and document pickers (no library permission) | Build with evidence |
| Share extension for receipt PDF/image | Build with evidence; needs an App Group |
| WidgetKit "next due", redacted | Later |
| App Intents to start a draft or open pending items | Later; never accept or amend |
| Live Activities | Skip; agreements last days or months |

### Gaps
- StatCounter measures web page views, not devices; June–August 2026 data was noisy.
- Apple's SwiftUI accessibility page could not be extracted.
- App Attest and push behavior were not tested.

## 4. What should the Android stack be?

### Takeaway
Use Compose with Navigation 3, ViewModel/StateFlow and repositories, on minSdk 26. Store tokens with DataStore, Tink and Keystore, because security-crypto is deprecated.

### Cited Findings

#### Share
StatCounter Brazil, mobile and tablet web traffic, versions at or above N. Sums are the researcher's, from [StatCounter CSV](https://gs.statcounter.com/chart.php?statType_hidden=android_version&region_hidden=BR&granularity=monthly&device_hidden=mobile%2Btablet&multi-device=true&fromMonthYear=2026-06&toMonthYear=2026-11&csv=1).

| Month 2026 | 7+ | 8+ (API 26) | 9+ (API 28) | 10+ | 11+ | 12+ | 16+ |
|---|---:|---:|---:|---:|---:|---:|---:|
| September | 99.64 | 99.19 | 98.54 | 97.62 | 94.86 | 89.75 | 37.13 |
| October | 99.77 | 99.45 | 99.00 | 98.27 | 95.79 | 91.32 | 41.48 |
| November | 99.67 | 99.31 | 98.40 | 97.13 | 94.86 | 89.89 | 38.21 |

- [Verified] Android/iOS split of Brazilian mobile traffic: September 79.22/20.76, October 73.81/26.19, November 88.31/11.69. The November swing looks anomalous — [StatCounter CSV](https://gs.statcounter.com/chart.php?statType_hidden=os&region_hidden=BR&granularity=monthly&device_hidden=mobile&multi-device=true&fromMonthYear=2026-06&toMonthYear=2026-11&csv=1).

#### Build
- [Verified] AGP 9 has built-in Kotlin, so no `kotlin-android` plugin. AGP 9.0–9.5 defaults to Kotlin plugin 2.2.10, so the version must be raised deliberately. kapt is incompatible; use KSP — [built-in Kotlin](https://developer.android.com/build/migrate-to-built-in-kotlin).
- [Verified] Minor SDK levels use `compileSdk { version = release(N) { minorApiLevel = M } }` (documented example is 36.1) — [SDK setup](https://developer.android.com/about/versions/16/qpr2/setup-sdk).

#### Architecture and libraries
- [Verified] Google strongly recommends UI and data layers, repositories, unidirectional data flow, ViewModel with lifecycle-aware collection, a single activity with Navigation 3, constructor injection, fakes over mocks, R8 full mode and startup/baseline profiles — [recommendations](https://developer.android.com/topic/architecture/recommendations).
- [Verified] Navigation 3 is 1.2.2 — [Maven](https://dl.google.com/dl/android/maven2/androidx/navigation3/navigation3-runtime/maven-metadata.xml). Lifecycle is 2.11.1 — [Maven](https://dl.google.com/dl/android/maven2/androidx/lifecycle/lifecycle-runtime-compose/maven-metadata.xml). Activity Compose is 1.13.0 — [Maven](https://dl.google.com/dl/android/maven2/androidx/activity/activity-compose/maven-metadata.xml).
- [Verified] OkHttp 5.5.1 — [Maven](https://repo1.maven.org/maven2/com/squareup/okhttp3/okhttp/maven-metadata.xml). Retrofit 3.0.0 — [Maven](https://repo1.maven.org/maven2/com/squareup/retrofit2/retrofit/maven-metadata.xml). kotlinx.serialization 1.13.0 — [Maven](https://repo1.maven.org/maven2/org/jetbrains/kotlinx/kotlinx-serialization-json/maven-metadata.xml). Coroutines 1.11.0 — [Maven](https://repo1.maven.org/maven2/org/jetbrains/kotlinx/kotlinx-coroutines-core/maven-metadata.xml).
- [Search; vendor claim] Baseline Profiles improve first launch by about 30% — [Google codelab](https://developer.android.com/codelabs/android-baseline-profiles-improve).

#### Platform services
- [Verified] Keystore keys are non-exportable. StrongBox is API 28+ and Google says most apps do not need it — [Keystore](https://developer.android.com/privacy-and-security/keystore).
- [Verified] All security-crypto APIs are deprecated in favor of Keystore — [notes](https://developer.android.com/jetpack/androidx/releases/security). DataStore has a Tink module for encryption — [DataStore](https://developer.android.com/jetpack/androidx/releases/datastore), current [1.3.0](https://dl.google.com/dl/android/maven2/androidx/datastore/datastore-tink/maven-metadata.xml). Tink is [1.24.0](https://repo1.maven.org/maven2/com/google/crypto/tink/tink-android/maven-metadata.xml).
- [Verified] Passkeys through Credential Manager need Android 9 (API 28) — [passkeys](https://developer.android.com/identity/passkeys); library [1.6.0](https://dl.google.com/dl/android/maven2/androidx/credentials/credentials/maven-metadata.xml).
- [Verified] App Links need assetlinks.json with the signing certificate fingerprint and autoVerify — [App Links](https://developer.android.com/training/app-links/about).
- [Verified] FCM needs Google Play on the device and runtime notification permission on Android 13+; Analytics is optional — [get started](https://firebase.google.com/docs/cloud-messaging/android/get-started). **FCM is moving from registration tokens to Firebase Installation IDs**; Instance ID may shut down as early as 2027-09-29 — [manage tokens](https://firebase.google.com/docs/cloud-messaging/manage-tokens). Messaging is [26.0.3](https://dl.google.com/dl/android/maven2/com/google/firebase/firebase-messaging/maven-metadata.xml).
- [Verified] Play Integrity allows 10,000 requests/day by default and should not be the only signal; request hashes reach Google in cleartext — [overview](https://developer.android.com/google/play/integrity/overview).
- [Verified] Live Updates are for ongoing, user-started, time-sensitive activities and unsuitable for alerts or upcoming events — [guidance](https://developer.android.com/develop/ui/views/notifications/live-update).
- [Verified] Apps targeting Android 15+ must support 16 KB pages; from 2027-02-01 non-compliant updates cannot be released — [page sizes](https://developer.android.com/guide/practices/page-sizes).
- [Verified] Compose supplies semantics APIs and automated accessibility checks — [accessibility](https://developer.android.com/develop/ui/compose/accessibility).

### Inferences
- **minSdk 26:** about 99.3% of traffic, with notification channels and java.time built in. Gate passkeys at 28 with OTP fallback.
- **compileSdk:** `release(37) { minorApiLevel = 1 }`, by analogy with the documented example. **targetSdk 36** for launch; move to 37 after behavior-change testing.
- **Build:** version catalog, committed wrapper, Compose and serialization plugins at 2.5.0 to align Kotlin.
- **Injection:** manual at first; add Hilt when the graph justifies it.
- **Tokens:** DataStore with a Tink keyset wrapped by Keystore, excluded from backup because restored ciphertext cannot be decrypted.
- **App Links:** use the Play App Signing fingerprint, plus separate internal-build fingerprints as needed.
- **FCM:** start on installation IDs and leave Analytics out. FCM and Play Integrity each need a Google cloud project, so both need owner approval under the project's vendor rule.
- **16 KB:** Kotlin-only code is fine, but Compose's graphics-path dependency ships native libraries, so check the final bundle.
- Plan for roughly 75–80% Android users, and do not trust November alone.

| Integration | Verdict |
|---|---|
| App Links, system share sheet | Build with invitations |
| Photo Picker, Storage Access Framework | Build with evidence, after resolving the loan-app photo ban in section 7 |
| ACTION_SEND target for receipts | Build with evidence |
| Glance widget (redacted), app shortcuts | Later |
| Live Updates, AppFunctions | Skip |

### Gaps
- No performance measurement on a low-end device.
- StatCounter is a traffic measure and June 2026 was unreliable.

## 5. How should one OpenAPI contract generate Swift, Kotlin, TypeScript and Go, and what are the pnpm pitfalls?

### Takeaway
Write the contract in OpenAPI 3.0.3 with a conservative schema subset. Use Apple's generator, OpenAPI Generator, Orval and oapi-codegen, and run a four-language smoke test before freezing conventions.

### Cited Findings
- [Verified] The latest OpenAPI is 3.2.1 (2026-09-10) — [releases](https://github.com/OAI/OpenAPI-Specification/releases).

| Language | Tool, latest | Spec support |
|---|---|---|
| Swift | [swift-openapi-generator](https://github.com/apple/swift-openapi-generator) 1.14.4 (2026-11-05) [Verified] | Focused on 3.0.3 and 3.1.0; 3.2 preliminary |
| Kotlin | [OpenAPI Generator](https://github.com/OpenAPITools/openapi-generator) 7.28.0 (2026-11-26) [Verified] | 3.0; 3.1 is beta |
| TypeScript | [Orval](https://github.com/orval-labs/orval) 8.53.0 (2026-12-11) [Verified] | OpenAPI 3 |
| Go | [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) 2.9.0 (2026-11-21) [Verified] | 3.0 and 3.1; some 3.2 |

- [Verified] Swift generation ignores security, length/range/pattern limits, defaults and readOnly/writeOnly. `date` and `uuid` stay strings. `nullable` works only in 3.0 — [supported features](https://github.com/apple/swift-openapi-generator/blob/main/Sources/swift-openapi-generator/Documentation.docc/Articles/Supported-OpenAPI-features.md).
- [Verified] The Kotlin generator is stable and supports Retrofit, coroutines and kotlinx.serialization, but its feature table marks allOf, anyOf, oneOf and polymorphism unsupported; unknown-enum fallback has serializer-specific caveats — [generator doc](https://github.com/OpenAPITools/openapi-generator/blob/v7.28.0/docs/generators/kotlin.md). Version 7.29 is scheduled for 2026-12-18 with breaking changes — [repository](https://github.com/OpenAPITools/openapi-generator).
- [Verified] Fabrikt 30.0.0 (2026-12-08) is an alternative; with kotlinx models its client is Ktor, and its OkHttp client requires Jackson — [Fabrikt](https://github.com/cjbooms/fabrikt). It builds on a parser that supports only 3.0, with partial 3.1 handling added on top — [dependencies](https://github.com/cjbooms/fabrikt/blob/30.0.0/gradle/libs.versions.toml), [parser](https://github.com/RepreZen/KaiZen-OpenApi-Parser).
- [Verified] **openapi-typescript (7.13.0) and openapi-fetch have been in maintenance mode since 2026-11-29** and no longer receive updates — [repository](https://github.com/openapi-ts/openapi-typescript).
- [Verified] Orval had critical code-execution advisories on 2026-09-03, fixed in 8.21.0 — [advisories](https://github.com/advisories?query=orval). It needs Node 22.18+ — [npm](https://registry.npmjs.org/orval).
- [Verified] @hey-api/openapi-ts 0.99.0 (2026-06-22) is a pre-1.0 alternative — [npm](https://registry.npmjs.org/@hey-api/openapi-ts).
- [Verified] oapi-codegen needs Go 1.26+, has a standard-library server and strict mode, and needs request-validation middleware for full validation — [README](https://github.com/oapi-codegen/oapi-codegen). ogen 1.27.0 (2026-12-02) is an alternative with generated validation — [ogen](https://github.com/ogen-go/ogen).
- [Verified] Supporting Go tools: [pgx](https://proxy.golang.org/github.com/jackc/pgx/v5/@latest) 5.13.0, [sqlc](https://proxy.golang.org/github.com/sqlc-dev/sqlc/@latest) 1.31.1, [goose](https://proxy.golang.org/github.com/pressly/goose/v3/@latest) 3.30.2.
- [Verified] Contract linters: [Redocly CLI](https://registry.npmjs.org/@redocly/cli) 2.94.0, [Spectral](https://registry.npmjs.org/@stoplight/spectral-cli) 6.17.1.
- [Verified] create-next-app defaults to writing an AGENTS.md and enabling "Agent feedback" — [installation](https://nextjs.org/docs/app/getting-started/installation).
- [Verified] pnpm 11.29 and 12.x contain behavior changes, including running scripts with /bin/sh from 12.26 — [pnpm blog](https://pnpm.io/blog).

### Inferences
- **Why 3.0.3:** it is the only version that is non-beta or first-class across all four chosen tools. 3.1 adds little for this API and adds Kotlin risk.
- **Generation:** Swift via the CLI with committed output or the build plugin; Kotlin via `jvm-retrofit2`, kotlinx.serialization and coroutines; TypeScript via Orval's fetch client; Go via std-http plus strict server with validation middleware. Pin exact versions, feed Orval only the local trusted spec, and review generated diffs.
- **Schema subset:** no oneOf/anyOf/allOf composition; money as int64 centavos plus currency; explicit date and timestamp formats; no readOnly; `nullable` on inline fields; extensible strings where enums may grow; evidence by presigned upload instead of multipart.
- The server validates everything. Generated clients do not.
- **pnpm:** Metro, hoisting and duplicate-React pitfalls disappear without React Native. What remains: pin `packageManager`, commit the lockfile, install frozen in CI, approve dependency build scripts individually, and keep the Swift and Gradle projects outside the workspace.
- Run create-next-app away from the repository root so it cannot overwrite the project's AGENTS.md, and disable agent feedback.

### Gaps
- No generator was run, so the subset is predicted from documentation.
- OpenAPI Generator also needs Java, which is not installed here yet.

## 6. How do two clients stay in parity, how are they tested, and what does CI cost?

### Takeaway
Share contracts, fixtures, tokens and strings as data, and keep rules on the server. macOS is about ten times the price of Linux on GitHub Actions and will dominate CI cost.

### Cited Findings
- [Extract] The Design Tokens format 2025.10 (2025-10-28) is a stable Community Group report, not a W3C standard — [specification](https://www.designtokens.org/tr/2025.10/format/).
- [Verified] Style Dictionary 5.8.0 (2026-11-03) needs Node 22+ and has SwiftUI-usable Swift and Compose output formats — [repository](https://github.com/style-dictionary/style-dictionary).
- [Verified] Portuguese plurals: `one` covers 0 and 1, `many` covers exact millions, and pt_PT differs — [CLDR](https://github.com/unicode-org/cldr/blob/main/common/supplemental/plurals.xml).
- [Verified] Android per-app languages need generated locale config and work natively on 13+ — [app languages](https://developer.android.com/guide/topics/resources/app-languages).
- [Verified] Compose UI tests use ui-test-junit4 — [testing](https://developer.android.com/develop/ui/compose/testing). Screenshot and JVM tools: [Roborazzi](https://repo1.maven.org/maven2/io/github/takahirom/roborazzi/roborazzi/maven-metadata.xml) 1.82.0, [Robolectric](https://repo1.maven.org/maven2/org/robolectric/robolectric/maven-metadata.xml) 4.18.1, [Turbine](https://repo1.maven.org/maven2/app/cash/turbine/turbine/maven-metadata.xml) 1.2.1.
- [Verified] Maestro CLI is 2.14.0 (2026-12-14) — [releases](https://github.com/mobile-dev-inc/maestro/releases).
- [Verified] GitHub Actions per minute: Linux x64 2-core $0.006, Linux arm $0.005, macOS $0.062, rounded up per job — [runner pricing](https://docs.github.com/en/billing/reference/actions-runner-pricing).
- [Extract] Private-repository usage includes $12/month on Free and $18 on Pro/Team — [Actions billing](https://docs.github.com/en/billing/concepts/product-billing/github-actions).
- [Extract] Xcode Cloud includes 25 hours/month; 100 hours cost $49.99, 250 cost $99.99, 1,000 cost $399.99 — [Xcode Cloud](https://developer.apple.com/xcode-cloud/get-started/).

### Inferences

#### Parity
- Put language-neutral fixtures in the shared package: golden API JSON decoded by all four languages, plus vectors for money and date formatting, state to allowed actions, and deep-link parsing.
- The server returns allowed actions and the plain-language summary. It alone canonicalizes and hashes versions.
- Keep one pt-BR string source that generates String Catalog and strings.xml, and test plurals at 0, 1, 2 and 1,000,000.
- Keep tokens in the 2025.10 format and generate with Style Dictionary. Let navigation and controls follow each platform.
- Use a per-PR parity checklist, the same Maestro flows with shared test IDs, and a minimum-client-version response from the API.

#### Tests
- iOS: Swift Testing, XCUITest with accessibility audit, a few snapshots, and a run on 18.0 plus the current OS.
- Android: JUnit, Turbine, Compose tests, Roborazzi, and API 26 plus current emulators, with Macrobenchmark on a physical low-end phone.
- Go: authorization tests on every endpoint and tests that acceptance binds one exact version.

#### Cost
- $12 buys 2,000 Linux minutes or about 193 macOS minutes.
- Example: 100 PR runs/month, each 20 Linux minutes ($0.12) plus 15 macOS minutes ($0.93), is **$105/month before the included credit**, about 89% of it macOS.
- Run iOS jobs only on iOS, contract or shared-file changes, and consider Xcode Cloud's included hours (100 such 15-minute runs use 25 hours, exactly the allowance). Paid CI needs owner approval.

### Gaps
- Full Style Dictionary support for the 2025.10 format was not verified.
- Build durations in the cost example are assumptions.

## 7. What do the stores require, and what are the review risks?

### Takeaway
Confirm that both developer accounts are organization accounts, since a CNPJ alone does not prove it. A recorder that moves no money does not clearly meet the 'provides personal loans' test, but has no exemption and could be caught as an 'accessory loan or credit app', which would bar photo access. The other large risk is Brazil's age-signal regime, where Google's mandatory sharing starts in January 2027.

### Cited Findings

#### Accounts, fees, testers, verification
- [Extract] Apple costs USD 99/year. An organization needs a legal entity, D-U-N-S number, website and domain email; an individual's legal name is shown as seller — [enrollment](https://developer.apple.com/programs/enroll/). Conversion to organization is by request — [account updates](https://developer.apple.com/help/account/membership/updating-your-account-information/).
- [Extract] Google Play costs USD 25 once, with identity verification — [registration](https://support.google.com/googleplay/android-developer/answer/6112435).
- [Verified] **Play requires an organization account for financial products and services**, and organizations need D-U-N-S — [account types](https://support.google.com/googleplay/android-developer/answer/13634885).
- [Extract] The 12-tester, 14-consecutive-day closed test applies only to personal accounts created after 2023-11-13 — [testing requirement](https://support.google.com/googleplay/android-developer/answer/14151465).
- [Verified] **Android developer verification has been enforced in Brazil since 2026-09-30** for participating stores on certified Android 8+. adb installs are exempt and Play registers most apps automatically — [overview](https://developer.android.com/developer-verification), [FAQ](https://developer.android.com/developer-verification/guides/faq).

#### Build requirements
- [Extract] App Store uploads need Xcode 26+ and the iOS 26 SDK since 2026-04-28; privacy manifests with approved API reasons apply since 2024-05-01; the new age-rating questionnaire since 2026-01-31 — [upcoming requirements](https://developer.apple.com/news/upcoming-requirements/).
- [Verified] Play requires target API 36 for new apps and updates since 2026-08-31; the extension ended 2026-11-01 — [target SDK](https://developer.android.com/google/play/requirements/target-sdk), [policy](https://support.google.com/googleplay/android-developer/answer/11926878).

#### Privacy forms and deletion
- [Extract] Apple privacy labels count data kept off-device beyond real-time use; categories include phone number, other financial info (which includes debts), photos, user content and device ID — [details](https://developer.apple.com/app-store/app-privacy-details/).
- [Verified] Play Data safety and a privacy policy are required for published apps, including closed testing — [Data safety](https://support.google.com/googleplay/android-developer/answer/10787469).
- [Verified] Play requires both an in-app deletion path and a web link, deletion of associated data and disclosure of retention — [deletion](https://support.google.com/googleplay/android-developer/answer/13327111).
- [Extract] Apple requires in-app deletion (5.1.1(v)) — [guidelines](https://developer.apple.com/app-store/review/guidelines/).
- [Verified] Play App content also covers ads, target audience and reviewer login details — [App content](https://support.google.com/googleplay/android-developer/answer/9859455).

#### Financial and review rules
- [Extract] App Review Guidelines, updated 2026-10-16 — [guidelines](https://developer.apple.com/app-store/review/guidelines/):
  - 1.2: user-generated content needs filtering, reporting, blocking and contact.
  - 2.1(a): reviewers need a working account and a live backend.
  - 2.3.1: claims must be accurate.
  - 3.1.1: digital features need in-app purchase.
  - 3.2.1(viii): financial trading, investing or money-management apps are submitted by the licensed institution.
  - 3.2.2(ix): loan apps are capped at 36% APR and cannot require full repayment within 60 days.
  - 4.2: more than a repackaged website.
  - 5.1.1(ix): regulated or sensitive services are submitted by a legal entity.
  - 5.1.2(i): disclose and get permission before sharing with third-party AI.

##### Google Play Financial Services, exact wording
All quotes are [Verified] from the raw [policy page](https://support.google.com/googleplay/android-developer/answer/9876821?hl=en).
- General scope: "For the purposes of this policy, we consider financial products and services to be those related to the management or investment of money and cryptocurrencies, including personalized advice."
- **Personal-loan definition:** "We define personal loans as lending money from one individual, organization, or entity to an individual consumer on a nonrecurring basis, not for the purpose of financing purchase of a fixed asset or education."
- Examples: "Personal loans, payday loans, peer-to-peer loans, title loans".
- Apps covered by category and disclosure duties: "Apps that provide personal loans, including but not limited to apps which offer loans directly, lead generators, and those who connect consumers with third-party lenders".
- **60 days, full policy:** "We do not allow apps that promote personal loans which require repayment in full in 60 days or less from the date the loan is issued (we refer to these as "short-term personal loans")." The summary also says "Loans must not require full repayment in 60 days or less from the date the loan is issued."
- **Accessory apps:** "Personal loan apps, apps with the primary purpose of facilitating access to personal loans (for example, lead generators or facilitators) or lines of credit, accessory loan or credit apps (loan calculators, loan guides, etc.), and Earned Wage Access (EWA) apps are prohibited from accessing sensitive data, such as photos and contacts." Banned permissions include READ_MEDIA_IMAGES, READ_EXTERNAL_STORAGE, READ_CONTACTS, READ_PHONE_NUMBERS and ACCESS_FINE_LOCATION.
- All targets: "If your app contains or promotes financial products and services, you must comply with state and local regulations for any region or country that your app targets".
- **Brazil:** there is no Brazil section in either the English or [pt-BR policy](https://support.google.com/googleplay/android-developer/answer/9876821?hl=pt-BR). Listed countries are the US, India, Indonesia, Philippines, Nigeria, Kenya, Pakistan and Thailand.

##### Financial features declaration, exact wording
All quotes are [Verified] from the raw [declaration page](https://support.google.com/googleplay/android-developer/answer/13849271?hl=en).
- "All developers that have an app published on Google Play must complete the Financial features declaration, including apps on closed testing, open testing, or production tracks."
- "Even developers with apps that do not offer any financial features must complete this form and certify that no financial features are offered through the app."
- Relevant options: "Personal loan direct lender", "Loan facilitator", "Purchase agreements", "Financial advice", "Other", and "My app doesn't provide any financial features" (apostrophe normalized).
- "If your app includes personal loan-related features (for example, your app's declared features include Personal loan direct lender or Loan facilitator), you're required to upload further documentation. For all countries/regions, you must specify information about the lenders you are engaged with and how they relate to your business." (apostrophes normalized)

##### Apple equivalent, exact wording
All quotes are [Verified] from the raw [guidelines](https://developer.apple.com/app-store/review/guidelines/), updated 2026-10-16.
- 3.2.1(viii): "Apps used for financial trading, investing, or money management should be submitted by the financial institution performing such services and must have necessary licensing and permissions in the locations where you make them available."
- 3.2.2(ix): "Apps offering personal loans must clearly and conspicuously disclose all loan terms, including but not limited to equivalent maximum Annual Percentage Rate (APR) and payment due date. Loan apps may not charge a maximum APR higher than 36%, including costs and fees, and may not require repayment in full in 60 days or less."
- 5.1.1(ix): "Apps that provide services in highly regulated fields (such as banking and financial services, healthcare, gambling, legal cannabis use, air travel and crypto exchanges) or that require sensitive user information should be submitted by a legal entity that provides the services, and not by an individual developer."
- Apple's page has no Brazil-specific loan rule.

##### Brazil regulation and other Brazil store requirements
- [Verified] CMN Resolution 5.050/2022, consolidated text at [Banco Central](https://www.bcb.gov.br/api/conteudo/app/normativos/exibenormativo?p1=RESOLU%C3%87%C3%83O%20CMN&p2=5050):
  - Art. 2, II defines "plataforma eletrônica: sistema eletrônico que conecta credores e devedores por meio de sítio na internet ou de aplicativo".
  - Art. 16: "As operações de empréstimo e de financiamento entre pessoas por meio de plataforma eletrônica são operações de intermediação financeira em que recursos financeiros coletados dos credores são direcionados aos devedores, após negociação em plataforma eletrônica, nos termos desta Resolução."
  - Art. 17: "As operações de que trata o art. 16 somente podem ser realizadas por sociedades de empréstimo entre pessoas." Arts. 11 and 13 make these financial institutions that need Banco Central authorization.
- [Verified] Merchants selling on Play in Brazil must supply business and officer information for payouts, including CNPJ for Brazilian businesses; a ClassInd rating comes through the content questionnaire — [country requirements](https://support.google.com/googleplay/android-developer/answer/6223646?hl=en).

##### Policy changes pending
- [Verified] 2026-12-09: new Play product requirements, including memory-usage rules, with compliance by 2027-02-15. 2026-10-29: contacts and local-network permissions restricted — [announcements](https://support.google.com/googleplay/android-developer/announcements/13412212?hl=en).

#### Age signals and Brazil's Digital ECA
- [Extract] Law 15.211/2025 covers products directed at minors or likely to be accessed by them. Art. 12 makes stores and operating systems provide age signals, Art. 13 limits age data to that purpose, and Art. 14 requires providers to be able to receive signals while remaining responsible for safeguards — [law](https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2025/lei/L15211.htm).
- [Search] It is in force since 2026-03-17 and regulated by Decree 12.880 of 2026-03-18 — [decree](https://www.planalto.gov.br/ccivil_03/_ato2023-2026/2026/decreto/d12880.htm).
- [Verified] **From January 2027 Play Age Signals returns age information on a mandatory basis in Brazil**, and minors are blocked from 18+ rated apps — [regional protections](https://developer.android.com/distribute/age-appropriate-experiences/regional-protections).
- [Verified] Google says developers of apps aimed at or likely accessed by minors must by law ingest age-range data, and the developer decides applicability — [Play help](https://support.google.com/googleplay/android-developer/answer/6223646).
- [Verified] Play Age Signals is beta and limited to age-appropriateness uses, never analytics — [overview](https://developer.android.com/google/play/age-signals/overview). Version 0.0.6 (November 2026) adds applicable-feature reporting — [notes](https://developer.android.com/google/play/age-signals/release-notes).
- [Extract] Apple shares an age category in Brazil when the user or guardian agrees and blocks 18+ downloads without adult confirmation; developers may have separate duties — [Apple, 2026-02-24](https://developer.apple.com/news/?id=f5zj08ey). Where law requires it, 18+ apps verify through the API with the iOS 26.2 SDK or later; accounts on iOS 18 and earlier are unaffected — [Apple Brazil](https://developer.apple.com/br/support/age-assurance/).
- [Verified] The Declared Age Range API is iOS 26+ and needs an entitlement — [documentation](https://developer.apple.com/documentation/declaredagerange).
- [Search, unconfirmed] A forum post reports the eligibility check returning false in Brazil — [forum](https://developer.apple.com/forums/thread/828152).

### Inferences

#### Is a recorder of informal loans that moves no money caught?
This is a reading of the text, not a Google, Apple or legal determination.

| Test | Assessment | Confidence |
|---|---|---|
| The recorded transaction is a "personal loan" | **Yes, it can be.** A one-off loan between individuals fits the definition literally, whether or not interest is charged | High |
| The app "provides" personal loans | **Probably not**, if it neither lends, matches, brokers, markets loans nor moves funds. The list is "not limited to", so this is not a safe harbor | Medium |
| Primary purpose is facilitating access to loans | **Probably not** for a general agreement recorder. Likely yes if users can request a loan from or discover lenders | Medium |
| Accessory loan or credit app | **Plausibly yes**, especially with loan templates, interest calculation, loan guides or loan-led listing copy. This is the most likely hook | Low to medium; the term is open-ended |
| 60-day ban | Aimed at apps that promote or provide loans. If the app is classed that way, ordinary "pay me back next month" records would conflict | Medium |
| Apple 3.2.2(ix) | Probably not, because the app offers no loans | Medium |
| Apple 3.2.1(viii) / 5.1.1(ix) | Possible if review reads it as money management | Low to medium |
| Brazil SEP regime | Appears outside Art. 16 if no funds are collected or directed. The Art. 2 "connects creditors and debtors" wording is broad, so counsel must confirm | Medium |

- **Photo-evidence conflict:** if classed as an accessory loan app, the ban is on accessing photos, not only on the listed permissions. Photo Picker avoids the permissions but is not shown to avoid the ban. Settle this before building image evidence on loan agreements.
- **Declaration:** do not tick "Personal loan direct lender" or "Loan facilitator" as a precaution, since that would misdescribe the app and trigger lender documentation. Equally, do not assume "no financial features" is accurate. "Other" with a plain record-only description looks most candid if money tracking ships. Ask Play support and counsel before the first closed test.
- **Safest launch shape:** general agreements first, no loan template, interest or fee calculation, matching, scoring, collection or loan-led marketing. Whether to ship loan records at launch is an owner decision.

#### Account actions
1. In each console, check the account type, legal seller name, D-U-N-S and verification status. The owner's statement that accounts and a CNPJ exist does not show that the accounts belong to the company.
2. If the Play account is personal and newer than 2023-11-13, the tester rule applies. Because the app may be judged financial, move to an organization account either way.
3. In Play Console, confirm developer verification and package registration.

#### Review risks, highest first

| Risk | Mitigation |
|---|---|
| Read as an accessory loan, lending or facilitation app | See the assessment above; state "records only, moves no money"; get written guidance from Play support and counsel |
| Read as money management or a regulated service | Submit as the company; explain the record-only scope in review notes |
| Age-signal non-compliance | Legal decision on "likely access" before release; an AgeSignalProvider interface on both clients that handles no signal, including iOS 18–25; adults-only terms alone do not remove the duty |
| Reviewer cannot pass OTP or the two-party flow | Dedicated review accounts, a prepared invitation, a live backend |
| Invitations or evidence used for harassment (1.2) | Report, block, revoke, contact channel |
| Privacy labels inconsistent | One data inventory feeding both stores and the policy; audit SDK manifests |
| Overclaiming legal force or security | No "legally binding", "tamper-proof" or "verified identity" wording |
| Paid digital features outside IAP | Decide monetization before adding any purchase flow |
| AI drafting | Approved privacy assessment and explicit consent before any text is sent |

### Gaps
- Neither account's type or status was seen.
- The law text was read only through an extractor; two direct downloads failed. ANPD's final "likely access" guidance, expected from November 2026, was not confirmed as published — [ANPD, Search only](https://www.gov.br/anpd/pt-br/assuntos/eca-digital/eca-digital-english).
- Not researched: Brazil-specific in-app-payment rules, trademark, Apple's local fee.
- Store classification and age-law applicability need counsel and are not settled here.
- The shared web-search budget ran out during part of the research. Two searches were replaced by StatCounter's own CSV exports, so coverage of secondary commentary is thinner.
- UNVERIFIED: how Google applies "accessory loan or credit apps" to record keepers, and whether Photo Picker is acceptable for such apps. No official guidance was seen.
- UNVERIFIED: details of the 2026-12-09 memory requirements and of any change visible only behind "Read more" or on the Policy Deadlines page, which returned no readable table.
- UNVERIFIED: other Brazilian law on private lending (interest limits, consumer law, collection) was not researched.
