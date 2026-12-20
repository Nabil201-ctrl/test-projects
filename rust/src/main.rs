use std::net::TcpListener;

fn main() -> std::io::Result<()> {
    let port = std::env::var("PORT").unwrap_or_else(|_| "8080".to_string());
    let addr = format!("0.0.0.0:{}", port);
    let listener = TcpListener::bind(&addr)?;
    println!("Rust test app listening on http://{}", addr);

    for stream in listener.incoming() {
        let mut stream = stream?;
        let response = b"HTTP/1.1 200 OK\r\nContent-Type: application/json\r\n\r\n{\"message\":\"Rust Test App\",\"runtime\":\"Rust\"}\r\n";
        use std::io::Write;
        stream.write_all(response)?;
    }

    Ok(())
}
