import Foundation
import Testing
import SwiftTailnet

@Test func rejectsInvalidEndpoint() async {
    let client = TailnetClient(hostname: "phone", service: "test", peer: "server", port: 80, path: "@other/")
    await #expect(throws: URLError.self) { try await client.send(.get, as: Int.self) }
}

@Test func conflictHasNoBody() throws {
    let response = try JSONDecoder().decode(TailnetResponse<Int>.self, from: Data(#"{"phase":"connected","code":409}"#.utf8))
    #expect(response.phase == .connected && response.code == 409 && response.body == nil)
}
