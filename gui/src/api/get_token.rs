use crate::utility::token::*;

use reqwest::Client;

pub async fn generate_token() -> Result<(), reqwest::Error> {
    let mut token = get_token().await.unwrap();

    if token != "" {
        return Ok(());
    }

    let client = Client::new();
    let res = client
        .get("http://localhost:80/api/token")
        .send()
        .await?;

    token = res.headers().get("token").unwrap().to_str().unwrap().to_string();
    store_token(token).await.unwrap();

    Ok(())
}