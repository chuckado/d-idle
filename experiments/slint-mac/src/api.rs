// Client of the bot's local JSON API (std only): GET snapshots and the SSE change stream.
// Wire facts (V, internal/watch/http_view.go): GET /api/hero and /api/vault are JSON snapshots; GET /api/events sends
// "retry: 2000 / event: hello / data: {schema,seq}" once, then "event: change / id: N / data: {schema,seq}" per change and
// ": keepalive" comments. The event carries no payload: the client re-reads what it shows.
use serde_json::Value;
use std::io::{BufRead, BufReader, Read, Write};
use std::net::TcpStream;

pub fn get_json(addr: &str, path: &str) -> std::io::Result<Value> {
    let mut s = TcpStream::connect(addr)?;
    // HTTP/1.0: the server closes after the reply, so the body needs no chunk decoding.
    write!(s, "GET {path} HTTP/1.0\r\nHost: {addr}\r\nAccept: application/json\r\n\r\n")?;
    let mut raw = Vec::new();
    s.read_to_end(&mut raw)?;
    let cut = raw.windows(4).position(|w| w == b"\r\n\r\n").ok_or_else(|| err("no header end"))?;
    let head = String::from_utf8_lossy(&raw[..cut]);
    if !head.starts_with("HTTP/1.0 200") && !head.starts_with("HTTP/1.1 200") {
        return Err(err(&format!("{path}: {}", head.lines().next().unwrap_or(""))));
    }
    serde_json::from_slice(&raw[cut + 4..]).map_err(|e| err(&e.to_string()))
}

fn err(m: &str) -> std::io::Error {
    std::io::Error::new(std::io::ErrorKind::InvalidData, m.to_string())
}

// The vault page size is capped at 100 by the server (V: "bad limit" above that), so read pages until all items are in.
pub fn get_vault_items(addr: &str) -> std::io::Result<Vec<Value>> {
    let mut items = Vec::new();
    loop {
        let v = get_json(addr, &format!("/api/vault?limit=100&offset={}", items.len()))?;
        let page = v["items"].as_array().cloned().unwrap_or_default();
        let total = v["total"].as_u64().unwrap_or(0) as usize;
        let n = page.len();
        items.extend(page);
        if n == 0 || items.len() >= total {
            return Ok(items);
        }
    }
}

// Follow /api/events; call on_change(seq) for every "change" event. Reconnects after 2 s (the server's retry hint).
pub fn follow_events(addr: String, on_change: impl Fn(u64) + Send + 'static) {
    std::thread::spawn(move || loop {
        let _ = (|| -> std::io::Result<()> {
            let mut s = TcpStream::connect(&addr)?;
            write!(s, "GET /api/events HTTP/1.1\r\nHost: {addr}\r\nAccept: text/event-stream\r\n\r\n")?;
            let mut event = String::new();
            for line in BufReader::new(s).lines() {
                let line = line?;
                if let Some(e) = line.strip_prefix("event: ") {
                    event = e.to_string();
                } else if let Some(d) = line.strip_prefix("data: ") {
                    if event == "change" {
                        let seq = serde_json::from_str::<Value>(d).ok().and_then(|v| v["seq"].as_u64()).unwrap_or(0);
                        on_change(seq);
                    }
                    event.clear();
                }
            }
            Ok(())
        })();
        std::thread::sleep(std::time::Duration::from_secs(2));
    });
}
