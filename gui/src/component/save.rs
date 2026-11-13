use leptos::prelude::*;

#[component]
pub fn Save() -> impl IntoView {
    view! {
        <div>
            <input type="file" name="file" />
        </div>
    }
}