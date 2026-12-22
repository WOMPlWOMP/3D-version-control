use crate::api::get_files::get_files;

use leptos::prelude::*;
use leptos::task::spawn_local;

#[component]
pub fn Acces() -> impl IntoView{
    let (names, set_names) = signal::<Vec<String>>(Vec::new());    

    spawn_local(async move {
        set_names.set(get_files().await.unwrap());
    });

    let handle_view = move || {
        let curr = names.get();

        if curr.is_empty() {
            view! { <li>"You have yet saved files"</li>}.into_any()
        }
        else {
            curr
                .into_iter()
                .map(|n| view! {<li class="files" >{ n }</li>})
                .collect_view()
                .into_any()
        }
    };

    view! {
        <div>
            <ul>
            {
                handle_view
            }
            </ul>
        </div>
    }
}