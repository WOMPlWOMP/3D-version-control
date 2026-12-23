use crate::utility::token::*;

use reqwest::Client;

use leptos::logging::log;

pub async fn get_file(id: String) -> Result<Vec<u8>, reqwest::Error> {
    let token = get_token().await;

    let client = Client::new();
    let response = client
        .post(format!("http://localhost:80/api/files/{}", id))
        .header("Token", &token)
        .send()
        .await?
        .bytes()
        .await?;

    log!("a{:?}a", response);

    Ok(response.to_vec())
}