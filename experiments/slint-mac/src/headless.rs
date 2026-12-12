// Headless render: Slint's software renderer into a buffer, then PNG. No display, no GPU.
use crate::{fill, AppWindow, Opts};
use slint::platform::software_renderer::{MinimalSoftwareWindow, PremultipliedRgbaColor, RepaintBufferType};
use slint::platform::{Platform, WindowAdapter, WindowEvent};
use slint::ComponentHandle;
use std::rc::Rc;

struct P(Rc<MinimalSoftwareWindow>);
impl Platform for P {
    fn create_window_adapter(&self) -> Result<Rc<dyn WindowAdapter>, slint::PlatformError> {
        Ok(self.0.clone())
    }
}

// SCALE=2 renders the Retina case: a 2560x1600 buffer with the scale factor told to the window.
fn sc() -> f32 {
    std::env::var("SCALE").ok().and_then(|x| x.parse().ok()).unwrap_or(1.0)
}

#[allow(non_snake_case)]
pub fn render(o: &Opts) {
    let t0 = std::time::Instant::now();
    let scf = sc();
    let (W, H) = ((1280.0 * scf) as u32, (800.0 * scf) as u32);
    let w = MinimalSoftwareWindow::new(RepaintBufferType::NewBuffer);
    slint::platform::set_platform(Box::new(P(w.clone()))).unwrap();
    let ui = AppWindow::new().unwrap();
    let fill_t = fill(&ui, o);
    ui.show().unwrap();
    w.dispatch_event(WindowEvent::ScaleFactorChanged { scale_factor: scf });
    w.set_size(slint::PhysicalSize::new(W, H));
    let mut buf = vec![PremultipliedRgbaColor::default(); (W * H) as usize];
    // first frame: lays out and instantiates only the visible ListView rows
    let t1 = std::time::Instant::now();
    w.draw_if_needed(|r| {
        r.render(&mut buf, W as usize);
    });
    let first = t1.elapsed();
    if let Some((x, y)) = o.hover {
        w.dispatch_event(WindowEvent::PointerMoved { position: slint::LogicalPosition::new(x, y) });
        slint::platform::update_timers_and_animations();
        w.request_redraw();
        w.draw_if_needed(|r| {
            r.render(&mut buf, W as usize);
        });
    }
    if o.view == 1 && std::env::var("BENCH_SCROLL").is_ok() {
        // scroll the grid one row per frame and time full-frame repaints (NewBuffer: every pixel redrawn)
        let n = 300;
        let mut ms = Vec::new();
        let t = std::time::Instant::now();
        for k in 0..n {
            ui.set_vault_start_y(((o.start_row + k) * 106) as f32);
            let tf = std::time::Instant::now();
            w.request_redraw();
            w.draw_if_needed(|r| {
                r.render(&mut buf, W as usize);
            });
            ms.push(tf.elapsed().as_secs_f64() * 1e3);
        }
        ms.sort_by(|a, b| a.partial_cmp(b).unwrap());
        eprintln!("scroll_frames={n} avg_frame_ms={:.2} p50={:.2} p95={:.2} max={:.2}", t.elapsed().as_secs_f64() * 1e3 / n as f64, ms[n / 2], ms[n * 95 / 100], ms[n - 1]);
    }
    let total = t0.elapsed();
    if let Some(out) = &o.out {
        let mut img = image::RgbImage::new(W, H);
        for (i, p) in buf.iter().enumerate() {
            img.put_pixel(i as u32 % W, i as u32 / W, image::Rgb([p.red, p.green, p.blue]));
        }
        img.save(out).unwrap();
    }
    eprintln!(
        "view={} fill_ms={:.2} first_frame_ms={:.2} total_ms={:.2}",
        o.view,
        fill_t.as_secs_f64() * 1e3,
        first.as_secs_f64() * 1e3,
        total.as_secs_f64() * 1e3
    );
    drop(ui);
}
