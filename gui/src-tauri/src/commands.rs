use std::{
    fs::File,
    io::{self, Read, Write},
    string::FromUtf8Error
};

#[derive(Debug, thiserror::Error)]
pub enum FileError {
    #[error("io error: {0}")]
    Io(#[from] io::Error),

    #[error("utf8 error: {0}")]
    Utf8(#[from] FromUtf8Error)
}

impl serde::Serialize for FileError {
    fn serialize<S>(&self, serializer: S) -> Result<S::Ok, S::Error>
    where S: serde::ser::Serializer,
    {
        serializer.serialize_str(self.to_string().as_ref())
    }
}

#[tauri::command]
pub fn save_token(token: String) -> Result<(), FileError> {
    let mut f = File::create("user.token")?;
    f.write_all(&token.as_bytes())?;
    Ok(())
}

#[tauri::command]
pub fn get_token() -> Result<String, FileError> {
    let mut f = File::open("user.token")?;
    let mut data = vec![];
    f.read_to_end(&mut data)?;
    Ok(read_file(data)?)
}

fn read_file(data: Vec<u8>) -> Result<String, FileError> {
    Ok(String::from_utf8(data)?)
}