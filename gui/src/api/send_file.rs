use leptos::web_sys;
use reqwest::Client;
use wasm_bindgen_futures::JsFuture;
use wasm_bindgen::prelude::*;

pub async fn send_file(file: web_sys::File) -> String{
    let array_puffer_promise: JsFuture = file
        .array_buffer()
        .into();
    
    let array_buffer: JsValue = array_puffer_promise
        .await
        .expect("error");
    
    let data: Vec<u8> = js_sys::Uint8Array::new(&array_buffer)
        .to_vec();

    let client = Client::new();
    let _response = client
        .post("http://localhost/api/post")
        .header("token", "token")
        .body(data)
        .send()
        .await;

    "".to_string()
}