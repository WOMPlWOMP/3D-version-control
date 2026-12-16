use reqwest::Client;

pub async fn generate_token() -> Result<String, reqwest::Error> {
    let client = Client::new();

    let res: reqwest::Response = client
        .get("http://localhost:80/api/token")
        .send()
        .await?;

    let token = res.headers().get("Token").expect("error").to_str().unwrap();

    Ok(token.to_string())
}