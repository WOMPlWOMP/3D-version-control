use leptos::prelude::*;
use leptos::web_sys::DragEvent;
use leptos_use::UseWindowSizeReturn;
use leptos_use_window_size::use_window_size;

#[component]
pub fn Sizer(func: WriteSignal<i32>) -> impl IntoView{
    let UseWindowSizeReturn { width, .. } = use_window_size();

    let drag_handler = move |ev: DragEvent| {
        let float = ev.client_x() as f64 / width.get();

        if float < 0.3 || float > 0.7 {
            return;
        }

        func.set((float * 100.0) as i32);
    };

    view! {
        <div draggable="true" on:drag=drag_handler />
    }
}