mod component;

use crate::component::save::*;
use crate::component::acces::*;
use crate::component::sizer::*;
use crate::component::load::*;
use leptos::prelude::*;

fn main() {
    console_error_panic_hook::set_once();
    mount_to_body(|| {
        view! {
            <>
                <div class:input >
                    <Save/>
                    <Acces/>
                </div>

                <Sizer class:sizer />
                <Load class:output />
            </>
        }
    })
}