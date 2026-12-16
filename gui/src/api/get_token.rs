use reqwest::Client;

pub async fn generate_token() -> Result<String, ()> {
    let client = Client::new();

    let res = client
        .get("http://localhost:80/api/token")
        .send()
        .await;

    let token: String = match res {
        Ok(data) => data.headers().get("Token").unwrap(),
        Err(_) => "",
    };

    Ok(token)
}