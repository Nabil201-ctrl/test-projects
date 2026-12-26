use std::net::TcpListener;
use std::io::{Read, Write};

const APP_NAME: &str = "deplogram-test-rust";
const VERSION: &str = "1.0.1";
const RUNTIME: &str = "Rust";
const BUILD_TIME_ENV: &str = "BUILD_TIMESTAMP";
const DEPLOY_ID_ENV: &str = "DEPLOY_ID";

fn env(name: &str) -> Option<String> {
    std::env::var(name).ok()
}

fn build_time() -> String {
    env(BUILD_TIME_ENV).unwrap_or_else(time_now)
}

fn deploy_id() -> String {
    env(DEPLOY_ID_ENV).unwrap_or_else(|| "null".to_string())
}

fn time_now() -> String {
    match std::time::SystemTime::now().duration_since(std::time::UNIX_EPOCH) {
        Ok(d) => {
            let secs = d.as_secs();
            let millis = d.subsec_millis();
            let (y, m, day) = civil_from_days((secs / 86400) as i64);
            let rem = secs % 86400;
            let hh = rem / 3600;
            let mm = (rem % 3600) / 60;
            let ss = rem % 60;
            format!("{:04}-{:02}-{:02}T{:02}:{:02}:{:02}.{:03}Z", y, m, day, hh, mm, ss, millis)
        }
        Err(_) => "1970-01-01T00:00:00.000Z".to_string(),
    }
}

// Civil calendar from days since 1970-01-01 (Howard Hinnant's algorithm).
fn civil_from_days(z: i64) -> (i64, u32, u32) {
    let z = z + 719468;
    let era = if z >= 0 { z } else { z - 146096 } / 146097;
    let doe = z - era * 146097;
    let yoe = (doe - doe / 1460 + doe / 36524 - doe / 146096) / 365;
    let y = yoe + era * 400;
    let doy = doe - (365 * yoe + yoe / 4 - yoe / 100);
    let mp = (5 * doy + 2) / 153;
    let d = doy - (153 * mp + 2) / 5 + 1;
    let m = if mp < 10 { mp + 3 } else { mp - 9 };
    let y = if m <= 2 { y + 1 } else { y };
    (y, m as u32, d as u32)
}

fn json_value<T: serde::Serialize>(v: &T) -> String {
    serde_json::to_string(v).unwrap_or_else(|_| "{}".to_string())
}

#[derive(serde::Serialize)]
struct Root {
    message: &'static str,
    runtime: &'static str,
    version: &'static str,
    path: String,
    method: String,
    timestamp: String,
    build_time: String,
    deploy_id: String,
}

#[derive(serde::Serialize)]
struct Health {
    status: &'static str,
    runtime: &'static str,
    version: &'static str,
    timestamp: String,
}

#[derive(serde::Serialize)]
struct Version {
    name: &'static str,
    version: &'static str,
    runtime: &'static str,
    build_time: String,
    deploy_id: String,
}

#[derive(serde::Serialize)]
struct Config {
    port: String,
    env: String,
    build_time_set: bool,
    deploy_id_set: bool,
    build_time: String,
    deploy_id: String,
}

#[derive(serde::Serialize)]
struct Echo {
    method: String,
    path: String,
    query: String,
    headers: String,
    body: String,
    ip: String,
}

#[derive(serde::Serialize)]
struct Headers {
    headers: String,
    ip: String,
}

#[derive(serde::Serialize)]
struct Ip {
    ip: String,
}

fn respond(stream: &mut std::net::TcpStream, status: &str, body: &str) -> std::io::Result<()> {
    let response = format!(
        "HTTP/1.1 {}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
        status,
        body.len(),
        body
    );
    stream.write_all(response.as_bytes())
}

fn read_request(stream: &mut std::net::TcpStream) -> std::io::Result<(String, String, String, String, String)> {
    let mut buf = Vec::new();
    let mut tmp = [0u8; 1024];
    loop {
        let n = stream.read(&mut tmp)?;
        if n == 0 {
            break;
        }
        buf.extend_from_slice(&tmp[..n]);
        if buf.windows(4).any(|w| w == b"\r\n\r\n") {
            break;
        }
        if buf.len() > 65536 {
            break;
        }
    }
    let data = String::from_utf8_lossy(&buf);
    let (head, rest) = data.split_once("\r\n\r\n").unwrap_or((data.as_ref(), ""));
    let mut lines = head.lines();
    let first = lines.next().unwrap_or("");
    let mut parts = first.split_whitespace();
    let method = parts.next().unwrap_or("GET").to_string();
    let target = parts.next().unwrap_or("/");
    let (path, query) = match target.split_once('?') {
        Some((p, q)) => (p.to_string(), q.to_string()),
        None => (target.to_string(), String::new()),
    };
    let headers_text = lines.collect::<Vec<_>>().join("\n");
    Ok((method, path, query, headers_text, rest.to_string()))
}

fn main() -> std::io::Result<()> {
    let port = std::env::var("PORT").unwrap_or_else(|_| "8080".to_string());
    let addr = format!("0.0.0.0:{}", port);
    let listener = TcpListener::bind(&addr)?;
    println!("Rust test app listening on http://{}", addr);

    for stream in listener.incoming() {
        let mut stream = stream?;
        let (method, path, query, headers_text, body) = match read_request(&mut stream) {
            Ok(r) => r,
            Err(_) => continue,
        };
        let peer = stream
            .peer_addr()
            .map(|a| a.ip().to_string())
            .unwrap_or_else(|_| "unknown".to_string());

        let (status, body_str) = match path.as_str() {
            "/" => (
                "200 OK",
                json_value(&Root {
                    message: "Rust Test App",
                    runtime: RUNTIME,
                    version: VERSION,
                    path,
                    method,
                    timestamp: time_now(),
                    build_time: build_time(),
                    deploy_id: deploy_id(),
                }),
            ),
            "/health" => (
                "200 OK",
                json_value(&Health {
                    status: "ok",
                    runtime: RUNTIME,
                    version: VERSION,
                    timestamp: time_now(),
                }),
            ),
            "/version" => (
                "200 OK",
                json_value(&Version {
                    name: APP_NAME,
                    version: VERSION,
                    runtime: RUNTIME,
                    build_time: build_time(),
                    deploy_id: deploy_id(),
                }),
            ),
            "/config" => (
                "200 OK",
                json_value(&Config {
                    port,
                    env: std::env::var("RUST_ENV").unwrap_or_else(|_| "development".to_string()),
                    build_time_set: env(BUILD_TIME_ENV).is_some(),
                    deploy_id_set: env(DEPLOY_ID_ENV).is_some(),
                    build_time: build_time(),
                    deploy_id: deploy_id(),
                }),
            ),
            "/headers" => (
                "200 OK",
                json_value(&Headers {
                    headers: headers_text,
                    ip: peer,
                }),
            ),
            "/ip" => ("200 OK", json_value(&Ip { ip: peer })),
            "/echo" => (
                "200 OK",
                json_value(&Echo {
                    method,
                    path,
                    query,
                    headers: headers_text,
                    body,
                    ip: peer,
                }),
            ),
            _ => (
                "404 Not Found",
                json_value(&serde_json::json!({ "error": "not found", "path": path })),
            ),
        };
        respond(&mut stream, status, &body_str)?;
    }

    Ok(())
}
