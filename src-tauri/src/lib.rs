use serde::Serialize;
use std::fs;
use std::path::Path;
use std::sync::mpsc;
use tauri_plugin_clipboard_manager::ClipboardExt;
use tauri_plugin_dialog::DialogExt;

#[derive(Debug, Serialize, PartialEq, Eq)]
pub struct OpenedFile {
    pub name: String,
    pub content: String,
}

fn sanitize_default_filename(input: &str) -> String {
    let file_part = input.rsplit(['/', '\\']).next().unwrap_or(input).trim();
    let cleaned: String = file_part
        .chars()
        .filter(|c| !matches!(c, '<' | '>' | ':' | '"' | '/' | '\\' | '|' | '?' | '*') && !c.is_control())
        .collect();
    let trimmed = cleaned.trim_matches('.').trim();
    if trimmed.is_empty() {
        "gridlogic.txt".to_string()
    } else {
        trimmed.to_string()
    }
}

fn normalize_extensions(extensions: &[String]) -> Vec<String> {
    extensions
        .iter()
        .map(|ext| ext.trim().trim_start_matches('.').to_ascii_lowercase())
        .filter(|ext| !ext.is_empty() && ext.chars().all(|c| c.is_ascii_alphanumeric()))
        .collect()
}

fn write_utf8_file(path: &Path, content: &str) -> Result<(), String> {
    fs::write(path, content.as_bytes()).map_err(|e| format!("Failed to write file {}: {}", path.display(), e))
}

fn read_utf8_file(path: &Path) -> Result<OpenedFile, String> {
    let content =
        fs::read_to_string(path).map_err(|e| format!("Failed to read file {}: {}", path.display(), e))?;
    let name = path
        .file_name()
        .and_then(|s| s.to_str())
        .unwrap_or("file")
        .to_string();
    Ok(OpenedFile { name, content })
}

#[tauri::command]
fn write_clipboard(app: tauri::AppHandle, text: String) -> Result<(), String> {
    app.clipboard()
        .write_text(text)
        .map_err(|e| format!("Clipboard write failed: {}", e))
}

#[tauri::command]
async fn save_text_file(
    app: tauri::AppHandle,
    default_name: String,
    content: String,
    filter_name: String,
    extensions: Vec<String>,
) -> Result<Option<String>, String> {
    let clean_name = sanitize_default_filename(&default_name);
    let clean_exts = normalize_extensions(&extensions);
    let (tx, rx) = mpsc::channel();

    let mut dialog = app.dialog().file().set_file_name(&clean_name);
    if !clean_exts.is_empty() {
        let ext_refs: Vec<&str> = clean_exts.iter().map(|s| s.as_str()).collect();
        let filter = if filter_name.trim().is_empty() {
            "Files"
        } else {
            filter_name.trim()
        };
        dialog = dialog.add_filter(filter, &ext_refs);
    }

    dialog.save_file(move |file_path| {
        let _ = tx.send(file_path);
    });

    let picked = tauri::async_runtime::spawn_blocking(move || rx.recv())
        .await
        .map_err(|e| format!("Dialog task failed: {}", e))?
        .map_err(|e| format!("Dialog channel closed: {}", e))?;

    let Some(file_path) = picked else {
        return Ok(None);
    };

    let path = file_path
        .into_path()
        .map_err(|e| format!("Unsupported file path: {}", e))?;
    write_utf8_file(&path, &content)?;
    Ok(Some(path.to_string_lossy().into_owned()))
}

#[tauri::command]
async fn open_text_file(
    app: tauri::AppHandle,
    filter_name: String,
    extensions: Vec<String>,
) -> Result<Option<OpenedFile>, String> {
    let clean_exts = normalize_extensions(&extensions);
    let (tx, rx) = mpsc::channel();

    let mut dialog = app.dialog().file();
    if !clean_exts.is_empty() {
        let ext_refs: Vec<&str> = clean_exts.iter().map(|s| s.as_str()).collect();
        let filter = if filter_name.trim().is_empty() {
            "Files"
        } else {
            filter_name.trim()
        };
        dialog = dialog.add_filter(filter, &ext_refs);
    }

    dialog.pick_file(move |file_path| {
        let _ = tx.send(file_path);
    });

    let picked = tauri::async_runtime::spawn_blocking(move || rx.recv())
        .await
        .map_err(|e| format!("Dialog task failed: {}", e))?
        .map_err(|e| format!("Dialog channel closed: {}", e))?;

    let Some(file_path) = picked else {
        return Ok(None);
    };

    let path = file_path
        .into_path()
        .map_err(|e| format!("Unsupported file path: {}", e))?;
    let opened = read_utf8_file(&path)?;
    Ok(Some(opened))
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_dialog::init())
        .plugin(tauri_plugin_clipboard_manager::init())
        .invoke_handler(tauri::generate_handler![
            write_clipboard,
            save_text_file,
            open_text_file
        ])
        .run(tauri::generate_context!())
        .expect("error while running GridLogic desktop application");
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::time::{SystemTime, UNIX_EPOCH};

    #[test]
    fn sanitizes_filenames_and_strips_path_traversal() {
        assert_eq!(sanitize_default_filename("../../ship_script.cs"), "ship_script.cs");
        assert_eq!(sanitize_default_filename("..\\bad:name?.json"), "badname.json");
        assert_eq!(sanitize_default_filename("..."), "gridlogic.txt");
        assert_eq!(sanitize_default_filename("   "), "gridlogic.txt");
    }

    #[test]
    fn normalizes_extensions_cleanly() {
        let input = vec![
            ".CS".to_string(),
            " json ".to_string(),
            "../exe".to_string(),
            "".to_string(),
        ];
        assert_eq!(normalize_extensions(&input), vec!["cs", "json"]);
    }

    #[test]
    fn round_trips_utf8_files() {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .expect("clock error")
            .as_nanos();
        let path = std::env::temp_dir().join(format!("gridlogic_test_{}.cs", nanos));
        let payload = "// GridLogic C#\nEcho(\"Hello 🚀\");\n";

        write_utf8_file(&path, payload).expect("write failed");
        let opened = read_utf8_file(&path).expect("read failed");
        let _ = fs::remove_file(&path);

        assert_eq!(opened.content, payload);
        assert!(opened.name.ends_with(".cs"));
    }
}
