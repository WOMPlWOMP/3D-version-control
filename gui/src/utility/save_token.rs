use crate::api::get_token::*;

use keyring::v1::*;

pub async fn store_token() {
    let service = "gui";
    let username = "localhost";

    let entry = Entry::new(service, username);
    let result = generate_token().await;

    let token = match result {
        Ok(t) => t,
        Err(e) => return,
    };

    entry.expect("error").set_password(&token);
}