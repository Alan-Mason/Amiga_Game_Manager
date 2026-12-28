// Prints the text in a picture: swift test/read.swift picture.png (Mac only)
import AppKit
import Vision

let picture = NSImage(contentsOfFile: CommandLine.arguments[1])!.cgImage(forProposedRect: nil, context: nil, hints: nil)!
let request = VNRecognizeTextRequest()
request.recognitionLevel = .accurate
try VNImageRequestHandler(cgImage: picture).perform([request])
print("\(picture.width)x\(picture.height)")
for line in request.results ?? [] { print(line.topCandidates(1).first?.string ?? "") }
