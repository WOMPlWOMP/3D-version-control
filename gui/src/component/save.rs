use crate::api::send_file::*;
use crate::utility::save_token::*;

use leptos::prelude::*;
use leptos::web_sys;
use web_sys::HtmlInputElement;
use wasm_bindgen::JsCast;
use leptos::task::spawn_local;

#[component]
pub fn Save() -> impl IntoView {
    let save_file = move |ev: leptos::ev::Event| {
        let input: HtmlInputElement = ev.target().unwrap().unchecked_into();
    
        let file = input.files().unwrap().get(0).unwrap();

        spawn_local(async move {
            send_file(file).await;
        });
    };

    Effect::new(move || {
        spawn_local(async move {
            store_token().await;
        });
    });

    view! {
        <div>
            <input type="file" name="file" on:input=save_file />
        </div>
    }
}