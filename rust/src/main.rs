use std::net::TcpListener;
use std::io::{Read, Write};

const APP_NAME: &str = "deplogram-test-rust";
const VERSION: &str = "1.0.1";
const BUILD_TIME: &str = env!("BUILD_TIME");

fn version_body() -> String {
    let deploy_id = std::env::var("DEPLOY_ID").unwrap_or_else(|_| "null".to_string());
    format!(
        "{{\"name\":\"{}\",\"version\":\"{}\",\"runtime\":\"Rust\",\"buildTime\":\"{}\",\"deployId\":{}}}",
        APP_NAME, VERSION, BUILD_TIME, deploy_id
    )
}

fn default_body() -> String {
    format!(
        "{{\"message\":\"Rust Test App\",\"runtime\":\"Rust\",\"version\":\"{}\",\"buildTime\":\"{}\"}}",
        VERSION, BUILD_TIME
    )
}

fn main() -> std::io::Result<()> {
    let port = std::env::var("PORT").unwrap_or_else(|_| "8080".to_string());
    let addr = format!("0.0.0.0:{}", port);
    let listener = TcpListener::bind(&addr)?;
    println!("Rust test app listening on http://{}", addr);

    for stream in listener.incoming() {
        let mut stream = stream?;
        let mut buf = [0u8; 1024];
        let n = stream.read(&mut buf)?;
        if n == 0 {
            continue;
        }
        let req = String::from_utf8_lossy(&buf[..n]);
        let path = req.lines().next().unwrap_or("").split_whitespace().nth(1).unwrap_or("/");

        let (status, body, content_type) = if path == "/version" {
            ("200 OK", version_body(), "application/json")
        } else {
            ("200 OK", default_body(), "application/json")
        };

        let response = format!(
            "HTTP/1.1 {}\r\nContent-Type: {}\r\nContent-Length: {}\r\n\r\n{}",
            status,
            content_type,
            body.len(),
            body
        );
        use std::io::Write;
        stream.write_all(response.as_bytes())?;
    }

    Ok(())
}
