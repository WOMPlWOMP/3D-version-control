use crate::api::send_file::*;

use leptos::prelude::*;
use leptos::web_sys;

#[component]
pub fn Save() -> impl IntoView {
    let save_file = move |file: web_sys::File| {
        let _message = send_file(file);
    };

    view! {
        <div>
            <input on:value=save_file type="file" name="file" />
        </div>
    }
}