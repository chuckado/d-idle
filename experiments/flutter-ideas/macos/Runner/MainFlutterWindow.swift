import Cocoa
import FlutterMacOS

/// The main window, plus the idle mode of the Flutter side (lib/win.dart): a frameless always-on-top corner window.
/// Window facts are read back through `state` so a test can check them without a screenshot of the desktop.
class MainFlutterWindow: NSWindow {
  private var savedFrame: NSRect?
  private var savedStyle: NSWindow.StyleMask?
  private var idle = false
  private var expanded = false
  private var idleW: CGFloat = 400, h0: CGFloat = 56, h1: CGFloat = 356
  private var corner = UserDefaults.standard.string(forKey: "idle.corner") ?? "br"
  private let margin: CGFloat = 12

  override var canBecomeKey: Bool { true }
  override var canBecomeMain: Bool { true }

  override func awakeFromNib() {
    let flutterViewController = FlutterViewController()
    self.contentViewController = flutterViewController
    self.title = "d.idle"
    self.isRestorable = false
    RegisterGeneratedPlugins(registry: flutterViewController)
    super.awakeFromNib()

    let ch = FlutterMethodChannel(name: "d2/window", binaryMessenger: flutterViewController.engine.binaryMessenger)
    ch.setMethodCallHandler { [weak self] call, result in
      guard let self = self else { return }
      let a = call.arguments as? [String: Any] ?? [:]
      switch call.method {
      case "idle":
        if a["on"] as? Bool == true {
          self.idleW = CGFloat(a["w"] as? Double ?? 400)
          self.h0 = CGFloat(a["h0"] as? Double ?? 56)
          self.h1 = CGFloat(a["h1"] as? Double ?? 356)
          self.enterIdle(expanded: a["expanded"] as? Bool ?? false)
        } else {
          self.exitIdle()
        }
        result(self.state())
      case "expand":
        self.setExpanded(a["expanded"] as? Bool ?? false)
        result(self.state())
      case "dock":
        self.corner = (a["corner"] as? String) == "bl" ? "bl" : "br"
        UserDefaults.standard.set(self.corner, forKey: "idle.corner")
        UserDefaults.standard.removeObject(forKey: "idle.anchor")
        self.setFrame(self.dockedFrame(height: self.expanded ? self.h1 : self.h0), display: true, animate: true)
        result(self.state())
      case "drag":
        if let e = NSApp.currentEvent { self.performDrag(with: e) }
        result(nil)
      case "moveTo": // test aid: what a drag ends in
        self.setFrameOrigin(NSPoint(x: a["x"] as? Double ?? 0, y: a["y"] as? Double ?? 0))
        result(self.state())
      case "state":
        result(self.state())
      default:
        result(FlutterMethodNotImplemented)
      }
    }
    // remember where the user dropped the idle window: the anchor is the corner it is docked to (bottom-right or bottom-left point)
    NotificationCenter.default.addObserver(forName: NSWindow.didMoveNotification, object: self, queue: .main) { [weak self] _ in
      guard let self = self, self.idle else { return }
      let x = self.corner == "br" ? self.frame.maxX : self.frame.minX
      UserDefaults.standard.set([x, self.frame.minY], forKey: "idle.anchor")
    }

    DispatchQueue.main.asyncAfter(deadline: .now() + 0.3) {
      if self.idle { return }
      let f = self.frameRect(forContentRect: NSRect(x: 0, y: 0, width: 1280, height: 800))
      self.setFrame(NSRect(x: 320, y: 120, width: f.width, height: f.height), display: true, animate: false)
    }
  }

  private var screenFrame: NSRect { (self.screen ?? NSScreen.main)?.visibleFrame ?? NSRect(x: 0, y: 0, width: 1440, height: 900) }

  /// The frame of the docked window: the saved anchor when it still lies on a screen, else the bottom corner of the visible area.
  private func dockedFrame(height: CGFloat) -> NSRect {
    var ax = corner == "br" ? screenFrame.maxX - margin : screenFrame.minX + margin
    var ay = screenFrame.minY + margin
    if let s = UserDefaults.standard.array(forKey: "idle.anchor") as? [Double], s.count == 2,
       NSScreen.screens.contains(where: { $0.frame.contains(NSPoint(x: s[0], y: s[1] + 1)) }) {
      ax = s[0]; ay = s[1]
    }
    return NSRect(x: corner == "br" ? ax - idleW : ax, y: ay, width: idleW, height: height)
  }

  private func enterIdle(expanded e: Bool) {
    if !idle { savedFrame = frame; savedStyle = styleMask }
    idle = true
    expanded = e
    styleMask = [.borderless]
    isOpaque = false
    backgroundColor = .clear
    hasShadow = true
    level = .floating
    collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary, .stationary]
    contentView?.wantsLayer = true
    contentView?.layer?.cornerRadius = 10
    contentView?.layer?.masksToBounds = true
    setFrame(dockedFrame(height: e ? h1 : h0), display: true, animate: false)
    makeKeyAndOrderFront(nil)
  }

  private func exitIdle() {
    idle = false
    styleMask = savedStyle ?? [.titled, .closable, .miniaturizable, .resizable]
    isOpaque = true
    backgroundColor = .windowBackgroundColor
    level = .normal
    collectionBehavior = []
    contentView?.layer?.cornerRadius = 0
    if let f = savedFrame { setFrame(f, display: true, animate: false) }
    makeKeyAndOrderFront(nil)
  }

  /// Grows or shrinks upward from the docked bottom edge; the anchored side stays where it was.
  private func setExpanded(_ e: Bool) {
    expanded = e
    let h = e ? h1 : h0
    let x = corner == "br" ? frame.maxX - idleW : frame.minX
    setFrame(NSRect(x: x, y: frame.minY, width: idleW, height: h), display: true, animate: true)
  }

  private func state() -> [String: Any] {
    [
      "idle": idle, "expanded": expanded, "corner": corner,
      "frame": "\(Int(frame.minX)),\(Int(frame.minY)) \(Int(frame.width))x\(Int(frame.height))",
      "screen": "\(Int(screenFrame.minX)),\(Int(screenFrame.minY)) \(Int(screenFrame.width))x\(Int(screenFrame.height))",
      "level": level.rawValue, "collectionBehavior": collectionBehavior.rawValue,
      "joinsAllSpaces": collectionBehavior.contains(.canJoinAllSpaces),
      "styleMask": styleMask.rawValue, "borderless": styleMask.contains(.borderless) || !styleMask.contains(.titled),
      "onActiveSpace": isOnActiveSpace, "visible": isVisible,
      "anchor": UserDefaults.standard.array(forKey: "idle.anchor") ?? [],
    ]
  }
}
