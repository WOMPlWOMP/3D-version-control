use crate::api::get_files::*;
use crate::api::get_file::*;

use leptos::prelude::*;
use leptos::task::spawn_local;

#[component]
pub fn Acces(func: WriteSignal<Vec<u8>>) -> impl IntoView{
    let (names, set_names) = signal::<Vec<String>>(Vec::new());    

    spawn_local(async move {
        set_names.set(get_files().await.unwrap());
    });

    let select_file = move |id: String| {
        spawn_local(async move {
            func.set(get_file(id).await.unwrap());
        });
    };

    let handle_view = move || {
        let curr = names.get();

        if curr.is_empty() || (curr.len() == 1 && curr[0] == "" ) {
            view! { <li>"You have yet saved files"</li> }.into_any()
        }
        else {
            curr
                .into_iter()
                .map(|n| {
                    let c = n.clone();
                    view! { <li on:click=move |_| select_file(c.clone()) class="files" >{ n }</li> }
                })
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