// swift-tools-version: 6.0
import Foundation
import PackageDescription

let bridge: Target = ProcessInfo.processInfo.environment["SWIFT_TAILNET_LOCAL"] == "1"
    ? .binaryTarget(name: "CTailnet", path: "build/CTailnet.xcframework")
    : .binaryTarget(
        name: "CTailnet",
        url: "https://github.com/pardeike/swift-tailnet/releases/download/v0.1.0/CTailnet.xcframework.zip",
        checksum: "48fd0170921151138f2b8df6a026c1f91dbeeb0404437113c4b8f6385a4ac2d2"
    )

let package = Package(
    name: "SwiftTailnet",
    platforms: [.macOS(.v15), .iOS(.v18)],
    products: [.library(name: "SwiftTailnet", targets: ["SwiftTailnet"])],
    targets: [
        bridge,
        .target(name: "SwiftTailnet", dependencies: ["CTailnet"], linkerSettings: [
            .linkedLibrary("resolv"), .linkedFramework("Security"),
            .linkedFramework("CoreFoundation"), .linkedFramework("SystemConfiguration")
        ]),
        .testTarget(name: "SwiftTailnetTests", dependencies: ["SwiftTailnet"])
    ]
)
