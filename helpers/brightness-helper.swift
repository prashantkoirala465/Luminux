import Foundation
import CoreGraphics

// Tiny CLI helper using DisplayServices private framework
// Usage: brightness-helper get [displayID]
//        brightness-helper set [displayID] [0.0-1.0]
//        brightness-helper list

let ds = dlopen("/System/Library/PrivateFrameworks/DisplayServices.framework/DisplayServices", RTLD_NOW)

guard ds != nil else {
    fputs("error: cannot load DisplayServices framework\n", stderr)
    exit(1)
}

typealias GetBrightness = @convention(c) (UInt32, UnsafeMutablePointer<Float>) -> Int32
typealias SetBrightness = @convention(c) (UInt32, Float) -> Int32

let getBr = unsafeBitCast(dlsym(ds, "DisplayServicesGetBrightness"), to: GetBrightness.self)
let setBr = unsafeBitCast(dlsym(ds, "DisplayServicesSetBrightness"), to: SetBrightness.self)

let args = CommandLine.arguments

guard args.count >= 2 else {
    fputs("usage: brightness-helper get|set|list [args...]\n", stderr)
    exit(1)
}

switch args[1] {
case "list":
    // List all online displays with brightness
    var displayIDs = [CGDirectDisplayID](repeating: 0, count: 16)
    var count: UInt32 = 0
    CGGetOnlineDisplayList(16, &displayIDs, &count)

    for i in 0..<Int(count) {
        let id = displayIDs[i]
        var brightness: Float = -1
        let result = getBr(id, &brightness)
        let isBuiltin = CGDisplayIsBuiltin(id) != 0
        let isMain = CGDisplayIsMain(id) != 0
        // Output: id brightness builtin main
        if result == 0 {
            print("\(id) \(brightness) \(isBuiltin ? "builtin" : "external") \(isMain ? "main" : "")")
        } else {
            print("\(id) -1 \(isBuiltin ? "builtin" : "external") \(isMain ? "main" : "") error")
        }
    }

case "get":
    let displayID: UInt32
    if args.count >= 3, let id = UInt32(args[2]) {
        displayID = id
    } else {
        displayID = CGMainDisplayID()
    }
    var brightness: Float = 0
    let result = getBr(displayID, &brightness)
    if result == 0 {
        print(brightness)
    } else {
        fputs("error: cannot read brightness (code \(result))\n", stderr)
        exit(1)
    }

case "set":
    let displayID: UInt32
    let brightnessArg: String
    if args.count >= 4, let id = UInt32(args[2]) {
        displayID = id
        brightnessArg = args[3]
    } else if args.count >= 3 {
        displayID = CGMainDisplayID()
        brightnessArg = args[2]
    } else {
        fputs("usage: brightness-helper set [displayID] <0.0-1.0>\n", stderr)
        exit(1)
    }
    guard let value = Float(brightnessArg) else {
        fputs("error: invalid brightness value\n", stderr)
        exit(1)
    }
    let clamped = min(max(value, 0.0), 1.0)
    let result = setBr(displayID, clamped)
    if result != 0 {
        fputs("error: cannot set brightness (code \(result))\n", stderr)
        exit(1)
    }

default:
    fputs("usage: brightness-helper get|set|list [args...]\n", stderr)
    exit(1)
}
