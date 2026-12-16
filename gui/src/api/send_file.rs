use leptos::web_sys;
use reqwest::Client;
use wasm_bindgen_futures::JsFuture;
use wasm_bindgen::prelude::*;

use crate::utility::get_token::*;

pub async fn send_file(file: web_sys::File) -> Result<(), String> {
    let array_buffer_promise: JsFuture = file
        .array_buffer()
        .into();
    
    let array_buffer: JsValue = array_buffer_promise
        .await
        .expect("error");
    
    let data: Vec<u8> = js_sys::Uint8Array::new(&array_buffer)
        .to_vec();

    let token = get_token().unwrap();

    let client = Client::new();
    let res = client
        .post("http://localhost:80/api/send")
        .body(data)
        .header("Token", &token)
        .send()
        .await;

    Ok(())
}