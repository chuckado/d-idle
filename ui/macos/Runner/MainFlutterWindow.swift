import Cocoa
import FlutterMacOS

class MainFlutterWindow: NSWindow {
  override func awakeFromNib() {
    let flutterViewController = FlutterViewController()
    self.contentViewController = flutterViewController
    self.title = "d.idle"
    self.isRestorable = false
    // Minimum content size: 560 x 480, no maximum. ONE number shared with ui/linux/runner/my_application.cc
    // (kMinWidth/kMinHeight); keep both in step. Source: docs/research/ui-responsive-layout-2026-12-16.md
    // section 7 (Compact class note) and section 11 (card uiresp8). Tag U (opinion, to be tried at the uiresp9 matrix).
    self.contentMinSize = NSSize(width: 560, height: 480)

    RegisterGeneratedPlugins(registry: flutterViewController)

    super.awakeFromNib()
    // The nib and the saved frame set the size late: ask for 1280x800 of content once the run loop is up.
    DispatchQueue.main.asyncAfter(deadline: .now() + 0.3) {
      // test aid: D2_SIZE=WxH asks for another initial content size (the narrow screenshots), never below the minimum
      var w = 1280.0, h = 800.0
      if let v = ProcessInfo.processInfo.environment["D2_SIZE"] {
        let p = v.split(separator: "x").compactMap { Double($0) }
        if p.count == 2 { w = max(p[0], 560); h = max(p[1], 480) }
      }
      let f = self.frameRect(forContentRect: NSRect(x: 0, y: 0, width: w, height: h))
      NSLog("d2 window before: \(self.frame) screen \(String(describing: self.screen?.visibleFrame)) minSize \(self.minSize) maxSize \(self.maxSize)")
      self.setFrame(NSRect(x: 320, y: 120, width: f.width, height: f.height), display: true, animate: false)
      NSLog("d2 window after: \(self.frame)")
    }
    // test aid: D2_RESIZE=1 resizes the content through the window (what a drag of the edge ends in), 4 s, 5.5 s and 7 s after start
    if ProcessInfo.processInfo.environment["D2_RESIZE"] == "1" {
      for (i, sz) in [(4.0, NSSize(width: 1000, height: 640)), (5.5, NSSize(width: 1600, height: 900)), (7.0, NSSize(width: 1280, height: 800))] {
        DispatchQueue.main.asyncAfter(deadline: .now() + i) {
          self.setContentSize(sz)
          NSLog("d2 resize asked \(sz) frame now \(self.frame) content \(self.contentRect(forFrameRect: self.frame).size)")
        }
      }
    }
    // test aid: D2_FULLSCREEN=1 enters the native full screen 1 s after start (the window run checks Live in it)
    if ProcessInfo.processInfo.environment["D2_FULLSCREEN"] == "1" {
      DispatchQueue.main.asyncAfter(deadline: .now() + 1.0) { self.toggleFullScreen(nil) }
    }
    // test aid: D2_AUTOCLOSE=<seconds> runs the same path as the red close button (performClose); the app must then quit
    if let s = ProcessInfo.processInfo.environment["D2_AUTOCLOSE"], let secs = Double(s) {
      DispatchQueue.main.asyncAfter(deadline: .now() + secs) { self.performClose(nil) }
    }
  }
}
