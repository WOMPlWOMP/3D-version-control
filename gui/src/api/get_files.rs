use crate::utility::token::*;
use crate::utility::assemble::*;

use reqwest::Client;

pub async fn get_files() -> Result<Vec<String>, reqwest::Error> {
    let token = get_token().await;

    let client = Client::new();
    let res = client
        .post("http://localhost:80/api/files")
        .header("Token", &token)
        .send()
        .await?
        .text()
        .await?;
    
    Ok(assemble_names(res))
}