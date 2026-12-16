use crate::utility::constants::*;
use crate::api::get_token::*;

use keyring::v1::*;

pub async fn store_token() -> () {
    let result = generate_token().await;

    let token = match result {
        Ok(t) => t,
        Err(e) => return,
    };

    let entry = Entry::new(service, name);

    entry.expect("error").set_password(&token);
}