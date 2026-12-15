use crate::utility::constants::*;

use keyring::v1::*;

pub fn get_token() {
    let entry = Entry::new(service, name);

    let res = entry.expect("error").get_password();
}