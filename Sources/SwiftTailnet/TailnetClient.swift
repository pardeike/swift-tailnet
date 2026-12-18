import Foundation
import CTailnet

public struct TailnetResponse<Body: Decodable & Sendable>: Decodable, Sendable {
    public enum Phase: String, Decodable, Sendable {
        case off, starting, signIn, approval, connected, failed
    }

    public let phase: Phase
    /// Present only on an explicit login. Treat this URL as a secret.
    public let login: URL?
    /// Nil if the peer did not respond.
    public let code: Int?
    public let body: Body?
}

/// A JSON endpoint on a single same-owner peer. All endpoints in the process
/// share one node. Use a unique Keychain service dedicated to that node.
public struct TailnetClient: Sendable {
    public enum Operation: Sendable {
        case login, get, post(Data), logout
    }

    private let hostname: String
    private let service: String
    private let peer: String
    private let port: UInt16
    private let path: String

    public init(hostname: String, service: String, peer: String, port: UInt16, path: String) {
        self.hostname = hostname
        self.service = service
        self.peer = peer
        self.port = port
        self.path = path
    }

    /// Login also fetches the resource if the node is already signed in.
    public func send<T>(_ operation: Operation, as type: T.Type) async throws -> TailnetResponse<T> {
        try Task.checkCancellation()
        return try await Task.detached(priority: .userInitiated) {
            guard port > 0, path.hasPrefix("/"),
                  [hostname, service, peer, path].allSatisfy({ !$0.isEmpty && !$0.utf8.contains(0) })
            else { throw URLError(.badURL) }
            let command: String
            var body = ""
            switch operation {
            case .login: command = "login"
            case .get: command = "read"
            case .logout: command = "logout"
            case .post(let data):
                guard let text = String(data: data, encoding: .utf8), !text.utf8.contains(0),
                      !text.isEmpty else { throw URLError(.cannotDecodeContentData) }
                command = "save"
                body = text
            }
            var directory = URL.applicationSupportDirectory.appending(path: "SwiftTailnet/\(hostname)", directoryHint: .isDirectory)
            guard !hostname.contains("/"), hostname != ".", hostname != ".." else { throw URLError(.badURL) }
            try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true,
                                                     attributes: [.posixPermissions: 0o700])
            var values = URLResourceValues()
            values.isExcludedFromBackup = true
            try directory.setResourceValues(values)
            let raw = TailnetCall(directory.path, hostname, service, peer, port, path, command, body)
            defer { free(raw) }
            return try JSONDecoder().decode(TailnetResponse<T>.self, from: Data(String(cString: raw).utf8))
        }.value
    }
}
