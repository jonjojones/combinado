// swift-tools-version: 6.0
// Pins the generator. Output is committed, so app builds run no third-party build plugin.
import PackageDescription

let package = Package(
    name: "openapi-swift",
    platforms: [.macOS(.v13)],
    dependencies: [
        .package(url: "https://github.com/apple/swift-openapi-generator", exact: "1.14.4"),
    ]
)
