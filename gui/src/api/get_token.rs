use reqwest::Client;

pub async fn generate_token() -> Result<String, ()> {
    let client = Client::new();

    let response = client
        .get("http://localhost:8080/api/token")
        .send()
        .await;

    Ok("".to_string())
}