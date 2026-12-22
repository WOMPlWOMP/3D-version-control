use crate::api::get_files::get_files;

use leptos::prelude::*;
use leptos::task::spawn_local;

#[component]
pub fn Acces() -> impl IntoView{
    let (names, set_names) = signal::<Vec<String>>(Vec::new());
    if names.get().is_empty(){
        set_names.set(vec!["You have yet saved files".to_string()]);
    }

    Effect::new(move |_| {
        spawn_local(async move {
            set_names.set(get_files().await.unwrap());
        });
    });

    view! {
        <div>
            <ul>
            {
                names.get().into_iter()
                    .map(|n| view! {<li class={move || if n == "You have yet saved files" { "" } else { "files" } } >{ n.clone() }</li>})
                    .collect_view()
            }
            </ul>
        </div>
    }
}