import Foundation
import ImageIO

func fail(_ message: String, status: Int32 = 1) -> Never {
    FileHandle.standardError.write(Data((message + "\n").utf8))
    exit(status)
}

func load(_ path: String) -> CGImage {
    let pngEnd = Data([0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130])
    guard let data = FileManager.default.contents(atPath: path),
          !data.starts(with: [137, 80, 78, 71]) || data.suffix(pngEnd.count) == pngEnd,
          let source = CGImageSourceCreateWithData(data as CFData, nil),
          let image = CGImageSourceCreateImageAtIndex(source, 0, nil),
          CGImageSourceGetStatusAtIndex(source, 0) == .statusComplete
    else { fail("Cannot read image: \(path)") }
    return image
}

func canvas(width: Int, height: Int) -> CGContext {
    guard let context = CGContext(
        data: nil, width: width, height: height, bitsPerComponent: 8, bytesPerRow: width * 4,
        space: CGColorSpace(name: CGColorSpace.sRGB)!,
        bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
    else { fail("Cannot draw a \(width)x\(height) image") }
    return context
}

func isBlack(_ image: CGImage) -> Bool {
    let context = canvas(width: image.width, height: image.height)
    context.draw(image, in: CGRect(x: 0, y: 0, width: image.width, height: image.height))
    let pixels = context.data!.assumingMemoryBound(to: UInt8.self)
    return stride(from: 0, to: image.width * image.height * 4, by: 4)
        .allSatisfy { pixels[$0] == 0 && pixels[$0 + 1] == 0 && pixels[$0 + 2] == 0 }
}

let arguments = Array(CommandLine.arguments.dropFirst())
let picture = load(arguments[0])
if arguments.count == 1 { exit(0) }

let capture = load(arguments[1])
if isBlack(capture) { fail("The screen is black: \(arguments[1])", status: 2) }

let gap = 16
let left = max(1, Int((Double(picture.width) * Double(capture.height) / Double(picture.height)).rounded()))
let context = canvas(width: left + gap + capture.width, height: capture.height)
context.setFillColor(CGColor(srgbRed: 128 / 255, green: 128 / 255, blue: 128 / 255, alpha: 1))
context.fill(CGRect(x: 0, y: 0, width: context.width, height: context.height))
context.interpolationQuality = .high
context.draw(picture, in: CGRect(x: 0, y: 0, width: left, height: capture.height))
context.draw(capture, in: CGRect(x: left + gap, y: 0, width: capture.width, height: capture.height))

let output = URL(fileURLWithPath: arguments[2]) as CFURL
guard let side = context.makeImage(),
      let destination = CGImageDestinationCreateWithURL(output, "public.png" as CFString, 1, nil)
else { fail("Cannot write \(arguments[2])") }
CGImageDestinationAddImage(destination, side, nil)
guard CGImageDestinationFinalize(destination) else { fail("Cannot write \(arguments[2])") }
