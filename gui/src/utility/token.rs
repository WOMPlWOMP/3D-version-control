use serde::{Deserialize, Serialize};
use serde_wasm_bindgen::to_value;
use wasm_bindgen::prelude::*;

#[wasm_bindgen]
extern "C" {
    #[wasm_bindgen(js_namespace = ["window", "__TAURI__", "core"], js_name = invoke)]
    async fn invoke_without_args(cmd: &str) -> JsValue;

    #[wasm_bindgen(js_namespace = ["window", "__TAURI__", "core"])]
    async fn invoke(cmd: &str, args: JsValue) -> JsValue;
}

#[derive(Serialize, Deserialize)]
struct Args {
    token: String
}

pub async fn store_token(token: String) -> Result<(), ()> {
    let args = to_value(&Args { token }).unwrap();
    invoke("save_token", args).await;
    Ok(())
}

pub async fn get_token() -> Result<String, ()> {
    let token = invoke_without_args("get_token").await.as_string().unwrap_or_default();
    Ok(token)
}