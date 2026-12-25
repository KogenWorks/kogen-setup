import XCTest

private struct Command: Decodable {
    let id: Int
    let action: String
    let screen: String?
}

private struct Element: Encodable {
    let parent: Int
    let id: String
    let label: String
    let value: String
    let x: Double
    let y: Double
    let width: Double
    let height: Double
}

private struct Reply: Encodable {
    let id: Int
    var error: String?
    var elements: [Element] = []
}

final class ScreenDriverUITests: XCTestCase {
    private var issues: [String]?

    override func record(_ issue: XCTIssue) {
        if issues != nil {
            issues?.append(String(issue.compactDescription.prefix { $0 != "\n" }))
        } else {
            super.record(issue)
        }
    }

    @MainActor
    func testDrive() throws {
        let environment = ProcessInfo.processInfo.environment
        let control = try XCTUnwrap(environment["SCREEN_CONTROL_URL"].flatMap { URL(string: $0)?.host != nil ? $0 : nil })
        let next = try XCTUnwrap(URL(string: control + "/next"))
        let result = try XCTUnwrap(URL(string: control + "/result"))
        let app = XCUIApplication(bundleIdentifier: try XCTUnwrap(environment["SCREEN_APP_ID"]))
        var launched = false
        defer {
            if launched {
                app.terminate()
            }
        }

        while let (status, data) = send(URLRequest(url: next)) {
            if status == 204 {
                Thread.sleep(forTimeInterval: 0.1)
                continue
            }
            let command = try JSONDecoder().decode(Command.self, from: data)
            if command.action == "quit" { break }
            if command.action == "launch" { launched = true }
            issues = []
            var reply = perform(command, app)
            if let recorded = issues, !recorded.isEmpty {
                reply.error = recorded.joined(separator: "; ")
            }
            issues = nil
            var post = URLRequest(url: result)
            post.httpMethod = "POST"
            post.httpBody = try JSONEncoder().encode(reply)
            _ = send(post)
        }
    }

    @MainActor
    private func perform(_ command: Command, _ app: XCUIApplication) -> Reply {
        if command.action == "launch" {
            app.launchArguments = ["-screen", command.screen ?? ""]
            app.launch()
            return Reply(id: command.id)
        }
        do {
            var elements: [Element] = []
            walk(try app.snapshot(), parent: -1, into: &elements)
            return Reply(id: command.id, elements: elements)
        } catch {
            return Reply(id: command.id, error: String(describing: error))
        }
    }

    @MainActor
    private func walk(_ node: XCUIElementSnapshot, parent: Int, into elements: inout [Element]) {
        let index = elements.count
        let raw = node.frame
        let finite = raw.origin.x.isFinite && raw.origin.y.isFinite
            && raw.size.width.isFinite && raw.size.height.isFinite
        let frame = finite ? raw : .zero
        elements.append(Element(
            parent: parent,
            id: node.identifier,
            label: node.label,
            value: node.value.map { String(describing: $0) } ?? "",
            x: frame.origin.x,
            y: frame.origin.y,
            width: frame.size.width,
            height: frame.size.height
        ))
        for child in node.children {
            walk(child, parent: index, into: &elements)
        }
    }

    private func send(_ request: URLRequest) -> (Int, Data)? {
        let done = DispatchSemaphore(value: 0)
        nonisolated(unsafe) var response: (Int, Data)?
        URLSession.shared.dataTask(with: request) { data, reply, error in
            if error == nil, let http = reply as? HTTPURLResponse {
                response = (http.statusCode, data ?? Data())
            }
            done.signal()
        }.resume()
        done.wait()
        return response
    }
}
