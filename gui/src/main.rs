mod component;

use crate::component::save::*;
use crate::component::acces::*;
use crate::component::sizer::*;
use crate::component::load::*;

use leptos::prelude::*;

fn width_format(value: i32) -> String {
    format!("{value}vw")
}

fn main() {
    let (width, set_width) = signal(30);

    console_error_panic_hook::set_once();
    mount_to_body(move || {
        view! {
            <>
                <div class:input style:width=move || width_format(width.get()) >
                    <Save/>
                    <Acces/>
                </div>

                <Sizer class:sizer func=set_width />
                <Load class:output style:width=move || width_format(100 - width.get()) />
            </>
        }
    })
}