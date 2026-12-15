use reqwest::Client;

pub async fn generate_token() -> Result<String, ()> {
    let client = Client::new();

    let response = client
        .get("http://localhost:80/api/token")
        .send()
        .await;

    Ok("".to_string())
}