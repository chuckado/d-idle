// Spawns the UI binary, times its cold start to the first on-screen window as the window server sees it, and can
// grab THAT window by id with screencapture -l (never the desktop). Build: swiftc -O wintool.swift -o wintool
// Usage: wintool launch OUT.png SHOT_DELAY_MS EXE [args...]   (SHOT_DELAY_MS < 0: no grab)
import Cocoa
import CoreGraphics

func windows(pid: pid_t) -> [[String: Any]] {
    let l = CGWindowListCopyWindowInfo([.optionAll], kCGNullWindowID) as? [[String: Any]] ?? []
    return l.filter { ($0[kCGWindowOwnerPID as String] as? Int32) == pid }
}

let a = CommandLine.arguments
guard a.count >= 5, a[1] == "launch" else { print("usage"); exit(2) }
let out = a[2], delay = Int(a[3]) ?? -1
let p = Process()
p.executableURL = URL(fileURLWithPath: a[4])
p.arguments = Array(a.dropFirst(5))
let t0 = DispatchTime.now()
func ms() -> Double { Double(DispatchTime.now().uptimeNanoseconds - t0.uptimeNanoseconds) / 1e6 }
try! p.run()
var seen = false
var delay_done = false
var wid: CGWindowID = 0
while p.isRunning {
    if !seen {
        for w in windows(pid: p.processIdentifier) {
            let b = w[kCGWindowBounds as String] as? [String: Any] ?? [:]
            let width = (b["Width"] as? Double) ?? 0, height = (b["Height"] as? Double) ?? 0
            let on = (w[kCGWindowIsOnscreen as String] as? Bool) ?? false
            if width >= 600 && height >= 400 {
                print(String(format: "WINDOW first_seen_ms=%.1f onscreen=%@ id=%d bounds=%.0fx%.0f layer=%@", ms(), on ? "yes" : "no", w[kCGWindowNumber as String] as? Int ?? -1, width, height, "\(w[kCGWindowLayer as String] ?? "?")"))
                if on { seen = true; wid = CGWindowID(w[kCGWindowNumber as String] as? Int ?? 0) }
                else if !seen { /* keep waiting for onscreen */ }
            }
        }
        if seen && delay >= 0 && !delay_done {
            usleep(UInt32(delay) * 1000)
            let c = Process()
            c.executableURL = URL(fileURLWithPath: "/usr/sbin/screencapture")
            c.arguments = ["-x", "-o", "-l", String(wid), out]
            try? c.run(); c.waitUntilExit()
            print("GRAB \(out) screencapture status=\(c.terminationStatus)")
            delay_done = true
        }
    }
    usleep(1000)
}
print("EXIT status=\(p.terminationStatus) after_ms=\(String(format: "%.0f", ms()))")
