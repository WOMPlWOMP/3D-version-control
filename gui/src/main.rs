use gui::component::save::*;
use gui::component::acces::*;
use gui::component::sizer::*;
use gui::component::load::*;

use leptos::prelude::*;

fn width_format(value: i32) -> String {
    format!("{value}vw")
}

fn main() {
    let (width, set_width) = signal(30);
    let (file, set_file) = signal(Vec::new());

    console_error_panic_hook::set_once();
    mount_to_body(move || {
        view! {
            <>
                <div class:input style:width=move || width_format(width.get()) >
                    <Save />
                    <Acces func=set_file />
                </div>

                <Sizer class:sizer func=set_width />
                <Load class:output _file=file style:width=move || width_format(100 - width.get()) />
            </>
        }
    })
}