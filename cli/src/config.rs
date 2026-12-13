use std::fs;
use std::path::PathBuf;

pub fn salt_file_path() -> Result<PathBuf, String> {
    let base = dirs::config_dir().ok_or_else(|| "Unable to determine config directory".to_string())?;
    Ok(base.join("epassword").join("salt"))
}

pub fn load_saved_salt() -> Result<Option<String>, String> {
    let path = salt_file_path()?;
    if !path.exists() {
        return Ok(None);
    }
    let content = fs::read_to_string(&path)
        .map_err(|e| format!("Failed to read salt file {}: {e}", path.display()))?;
    let trimmed = content.trim().to_string();
    if trimmed.is_empty() {
        Ok(None)
    } else {
        Ok(Some(trimmed))
    }
}

pub fn save_salt(salt: &str) -> Result<PathBuf, String> {
    let trimmed = salt.trim();
    if trimmed.is_empty() {
        clear_salt()?;
        return salt_file_path();
    }

    let path = salt_file_path()?;
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent)
            .map_err(|e| format!("Failed to create config directory {}: {e}", parent.display()))?;
    }

    fs::write(&path, trimmed)
        .map_err(|e| format!("Failed to write salt file {}: {e}", path.display()))?;

    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        let _ = fs::set_permissions(&path, fs::Permissions::from_mode(0o600));
    }

    Ok(path)
}

pub fn clear_salt() -> Result<bool, String> {
    let path = salt_file_path()?;
    if path.exists() {
        fs::remove_file(&path)
            .map_err(|e| format!("Failed to remove salt file {}: {e}", path.display()))?;
        Ok(true)
    } else {
        Ok(false)
    }
}
