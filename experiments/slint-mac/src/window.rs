// Real window (winit + the renderer picked by SLINT_BACKEND) and the scripted bench that runs inside it (--bench).
use crate::{api, fill, hero_from, window_t0, AppWindow, Opts};
use slint::platform::WindowEvent;
use slint::{ComponentHandle, Timer, TimerMode};
use std::rc::Rc;
use std::sync::Mutex;
use std::time::{Duration, Instant};
use slint::winit_030::{winit, CustomApplicationHandler, EventResult};

// Every winit RedrawRequested (one per painted frame: Slint renders in its handler right after this one returns).
static REDRAWS: Mutex<Vec<Instant>> = Mutex::new(Vec::new());
struct FrameLog;
impl CustomApplicationHandler for FrameLog {
    fn window_event(
        &mut self,
        _el: &winit::event_loop::ActiveEventLoop,
        _id: winit::window::WindowId,
        _w: Option<&winit::window::Window>,
        _sw: Option<&slint::Window>,
        event: &winit::event::WindowEvent,
    ) -> EventResult {
        match event {
            winit::event::WindowEvent::RedrawRequested => {
                let mut v = REDRAWS.lock().unwrap();
                if v.is_empty() {
                    eprintln!("STARTUP first_redraw_ms={:.1}", window_t0().elapsed().as_secs_f64() * 1e3);
                }
                v.push(Instant::now());
            }
            winit::event::WindowEvent::Resized(s) => eprintln!("WINIT resized {}x{} at {:.0} ms", s.width, s.height, window_t0().elapsed().as_secs_f64() * 1e3),
            winit::event::WindowEvent::Occluded(o) => eprintln!("WINIT occluded={o} at {:.0} ms", window_t0().elapsed().as_secs_f64() * 1e3),
            winit::event::WindowEvent::ScaleFactorChanged { scale_factor, .. } => eprintln!("WINIT scale_factor {scale_factor}"),
            _ => {}
        }
        EventResult::Propagate
    }
}

#[repr(C)]
#[derive(Default)]
struct Rusage {
    utime: [i64; 2],
    stime: [i64; 2],
    rest: [i64; 14],
}
extern "C" {
    fn getrusage(who: i32, r: *mut Rusage) -> i32;
}

// User + system CPU seconds of this process (V: struct layout of the macOS and Linux rusage, tv_usec padded to 8).
fn cpu_secs() -> f64 {
    let mut r = Rusage::default();
    unsafe { getrusage(0, &mut r) };
    let t = |a: [i64; 2]| a[0] as f64 + (a[1] & 0xffff_ffff) as f64 / 1e6;
    t(r.utime) + t(r.stime)
}

fn rss_mb() -> f64 {
    let out = std::process::Command::new("ps").args(["-o", "rss=", "-p", &std::process::id().to_string()]).output();
    out.ok().and_then(|o| String::from_utf8_lossy(&o.stdout).trim().parse::<f64>().ok()).unwrap_or(0.0) / 1024.0
}

fn snapshot(ui: &AppWindow, path: &str) {
    match ui.window().take_snapshot() {
        Ok(b) => {
            let (w, h) = (b.width(), b.height());
            let mut img = image::RgbaImage::new(w, h);
            for (i, p) in b.as_slice().iter().enumerate() {
                img.put_pixel(i as u32 % w, i as u32 / w, image::Rgba([p.r, p.g, p.b, p.a]));
            }
            img.save(path).unwrap();
            eprintln!("SNAP {path} {w}x{h}");
        }
        Err(e) => eprintln!("SNAP {path} failed: {e:?}"),
    }
}

fn pct(v: &mut Vec<f64>, p: f64) -> f64 {
    v.sort_by(|a, b| a.partial_cmp(b).unwrap());
    if v.is_empty() { 0.0 } else { v[((v.len() as f64 - 1.0) * p).round() as usize] }
}

pub fn run(o: Opts) {
    let t0 = window_t0();
    let renderer = std::env::var("SLINT_RENDERER").unwrap_or_else(|_| "software".into());
    slint::BackendSelector::new()
        .backend_name("winit".into())
        .renderer_name(renderer)
        .with_winit_custom_application_handler(FrameLog)
        .select()
        .unwrap();
    let ui = AppWindow::new().unwrap();
    let t_new = t0.elapsed();
    let fill_t = fill(&ui, &o);
    let t_fill = t0.elapsed();
    if let Some(a) = o.api.clone() {
        let weak = ui.as_weak();
        let a2 = a.clone();
        api::follow_events(a, move |seq| {
            // re-read the hero off the UI thread, hand the parsed JSON to the event loop
            if let Ok(h) = api::get_json(&a2, "/api/hero") {
                let _ = weak.upgrade_in_event_loop(move |ui| {
                    ui.set_hero(hero_from(&h));
                    eprintln!("SSE change seq={seq} applied at {:.0} ms", window_t0().elapsed().as_secs_f64() * 1e3);
                });
            }
        });
    }
    // winit RedrawRequested only fires for the first frame on macOS (frames come from the display link); the rendering notifier
    // sees every painted frame where the renderer supports it.
    match ui.window().set_rendering_notifier(|state, _| {
        if matches!(state, slint::RenderingState::AfterRendering) {
            REDRAWS.lock().unwrap().push(Instant::now());
        }
    }) {
        Ok(()) => eprintln!("NOTIFIER ok"),
        Err(e) => eprintln!("NOTIFIER unsupported: {e:?}"),
    }
    ui.show().unwrap();
    let t_show = t0.elapsed();
    eprintln!(
        "STARTUP new_ms={:.1} fill_ms={:.1} (model build {:.1}) show_returned_ms={:.1} backend={}",
        t_new.as_secs_f64() * 1e3,
        t_fill.as_secs_f64() * 1e3,
        fill_t.as_secs_f64() * 1e3,
        t_show.as_secs_f64() * 1e3,
        std::env::var("SLINT_RENDERER").unwrap_or_else(|_| "software".into())
    );
    let first = Rc::new(Timer::default());
    first.start(TimerMode::SingleShot, Duration::from_millis(0), move || {
        eprintln!("STARTUP first_event_loop_tick_ms={:.1}", window_t0().elapsed().as_secs_f64() * 1e3);
    });
    std::mem::forget(first);
    if o.bench {
        bench(&ui, &o);
    }
    if o.quit_ms > 0 {
        let w = ui.as_weak();
        after(o.quit_ms, move || {
            eprintln!("RSS at_quit_mb={:.1}", rss_mb());
            w.upgrade().unwrap().window().dispatch_event(WindowEvent::CloseRequested);
        });
    }
    ui.run().unwrap();
    eprintln!("EXIT event loop returned at {:.0} ms", t0.elapsed().as_secs_f64() * 1e3);
}

fn after(ms: u64, f: impl FnOnce() + 'static) {
    Timer::single_shot(Duration::from_millis(ms), f);
}

fn bench(ui: &AppWindow, o: &Opts) {
    let w = ui.as_weak();
    std::env::set_var("SNAP_DIR", &o.snap_dir);
    let dir = o.snap_dir.clone();
    let scale = ui.window().scale_factor();
    let start_row = o.start_row;
    eprintln!("BENCH scale_factor={scale}");
    after(1500, move || {
        let ui = w.upgrade().unwrap();
        eprintln!("BENCH window size={:?} scale={}", ui.window().size(), ui.window().scale_factor());
        eprintln!("RSS after_start_mb={:.1}", rss_mb());
        snapshot(&ui, &format!("{dir}/live.png"));
        ui.set_view(1);
        ui.set_vault_start_y(start_row as f32 * 106.0);
        let w2 = w.clone();
        after(500, move || {
            let ui = w2.upgrade().unwrap();
            // the same hover as the bake-off still: pointer over a cell of the scrolled grid
            ui.window().dispatch_event(WindowEvent::PointerMoved { position: slint::LogicalPosition::new(807.0, 450.0) });
            let w3 = w2.clone();
            after(500, move || {
                let ui = w3.upgrade().unwrap();
                snapshot(&ui, &format!("{}/vault.png", dir_of(&ui)));
                ui.window().dispatch_event(WindowEvent::PointerExited);
                ui.set_view(2);
                let w4 = w3.clone();
                after(500, move || {
                    let ui = w4.upgrade().unwrap();
                    snapshot(&ui, &format!("{}/quests.png", dir_of(&ui)));
                    ui.set_view(1);
                    resize_steps(ui.as_weak(), vec![(1000, 640), (1600, 900), (1280, 800)], move |w| scroll(w, start_row));
                });
            });
        });
    });
}

// The snapshot directory rides on the window title-free path: kept in an env var so closures stay small.
fn dir_of(_ui: &AppWindow) -> String {
    std::env::var("SNAP_DIR").unwrap_or_else(|_| ".".into())
}

// Resizes the real window through the toolkit (Window::set_size), waits for the new size and a repaint, snapshots each step.
// What the window server did with the size is read back from ui.window().size() (the winit Resized path), not assumed.
fn resize_steps(w: slint::Weak<AppWindow>, mut steps: Vec<(u32, u32)>, done: impl FnOnce(slint::Weak<AppWindow>) + 'static) {
    if steps.is_empty() {
        done(w);
        return;
    }
    let (sw, sh) = steps.remove(0);
    let ui = w.upgrade().unwrap();
    let t = Instant::now();
    ui.window().set_size(slint::PhysicalSize::new(sw, sh));
    after(600, move || {
        let ui = w.upgrade().unwrap();
        let sz = ui.window().size();
        eprintln!("RESIZE asked={sw}x{sh} got={}x{} after_ms={:.0}", sz.width, sz.height, t.elapsed().as_secs_f64() * 1e3);
        snapshot(&ui, &format!("{}/resize-{sw}x{sh}.png", dir_of(&ui)));
        resize_steps(w, steps, done);
    });
}

// 5 s scripted scroll of the 2000-item grid at 600 logical px/s, a new offset on every event-loop turn (1 ms timer).
// Samples are the intervals between the painted frames (RedrawRequested) inside that window.
fn scroll(w: slint::Weak<AppWindow>, start_row: usize) {
    let base = start_row as f32 * 106.0;
    let t = Instant::now();
    let timer = Rc::new(Timer::default());
    let (w2, tm) = (w.clone(), timer.clone());
    timer.start(TimerMode::Repeated, Duration::from_millis(1), move || {
        let el = t.elapsed().as_secs_f64();
        if let Some(ui) = w2.upgrade() {
            if el >= 5.0 {
                tm.stop();
                let st: Vec<Instant> = REDRAWS.lock().unwrap().iter().copied().filter(|x| *x >= t).collect();
                let mut v: Vec<f64> = st.windows(2).map(|p| p[1].duration_since(p[0]).as_secs_f64() * 1e3).collect();
                let n = v.len();
                let mean = v.iter().sum::<f64>() / n.max(1) as f64;
                let (p50, p95, p99) = (pct(&mut v, 0.5), pct(&mut v, 0.95), pct(&mut v, 0.99));
                let max = v.last().copied().unwrap_or(0.0);
                eprintln!("SCROLL frames={} mean_ms={mean:.2} p50_ms={p50:.2} p95_ms={p95:.2} p99_ms={p99:.2} max_ms={max:.2} fps_mean={:.1}", n + 1, 1000.0 / mean);
                eprintln!("RSS after_scroll_mb={:.1}", rss_mb());
                snapshot_scroll(&ui, start_row);
                idle(ui.as_weak());
                return;
            }
            ui.set_vault_start_y(base + (el * 600.0) as f32);
        }
    });
    std::mem::forget(timer);
}

// A locked or covered window gets no RedrawRequested (seen on the lab Mac: one paint, then none), so the paced numbers above
// are empty there. This measures what the window's own renderer costs per scrolled frame: set the offset, take_snapshot()
// (full render into a buffer plus the copy out), 300 frames.
fn snapshot_scroll(ui: &AppWindow, start_row: usize) {
    let mut ms = Vec::new();
    for k in 0..300 {
        ui.set_vault_start_y(((start_row + k) * 106) as f32);
        let t = Instant::now();
        let b = ui.window().take_snapshot();
        ms.push(t.elapsed().as_secs_f64() * 1e3);
        drop(b);
    }
    let mean = ms.iter().sum::<f64>() / ms.len() as f64;
    let (p50, p95, p99) = (pct(&mut ms, 0.5), pct(&mut ms, 0.95), pct(&mut ms, 0.99));
    eprintln!("SNAPSCROLL frames=300 mean_ms={mean:.2} p50_ms={p50:.2} p95_ms={p95:.2} p99_ms={p99:.2} max_ms={:.2} size={:?}", ms.last().unwrap(), ui.window().size());
}

fn idle(w: slint::Weak<AppWindow>) {
    let ui = w.upgrade().unwrap();
    ui.set_view(0);
    let c0 = cpu_secs();
    let t0 = Instant::now();
    after(10_000, move || {
        let ui = w.upgrade().unwrap();
        let busy = cpu_secs() - c0;
        eprintln!("IDLE live_view cpu_s={busy:.3} over_s={:.1} cpu_pct={:.2}", t0.elapsed().as_secs_f64(), busy / t0.elapsed().as_secs_f64() * 100.0);
        eprintln!("RSS idle_end_mb={:.1}", rss_mb());
        eprintln!("CLOSE dispatching CloseRequested (the close button path)");
        ui.window().dispatch_event(WindowEvent::CloseRequested);
    });
}
