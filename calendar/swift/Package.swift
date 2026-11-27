// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Calendar",
    platforms: [.macOS(.v12)],
    products: [.library(name: "Calendar", type: .dynamic, targets: ["Calendar"])],
    dependencies: [],
    targets: [
        .target(name: "Calendar"),
    ],
    swiftLanguageModes: [.v5]
)
