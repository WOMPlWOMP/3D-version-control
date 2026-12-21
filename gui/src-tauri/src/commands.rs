 use std::env::var;

#[tauri::command]
pub fn save_token(token: String) {
    println!("set{:?}", token);
    let _ = std::fs::write("user.token", token.as_bytes());
}

#[tauri::command]
pub fn get_token() -> String {
    std::fs::read("user.token")
        .ok()
        .and_then(|data| String::from_utf8(data).ok())
        .unwrap_or_default()
}