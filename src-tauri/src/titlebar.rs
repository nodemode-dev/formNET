//! The main window's titlebar (contract C4): on Linux and Windows the page draws one titlebar with the menus, the title and
//! the window buttons, so the window is built without the system's frame; on Linux the person may keep the desktop's
//! titlebar instead, kept in the app's config folder and read before the window is built. macOS keeps its own titlebar
//! with the traffic lights, and its menus live only in the global menu bar.

use std::path::PathBuf;

use tauri::{AppHandle, Manager, Runtime};

const FILE: &str = "titlebar.json";
const KEY: &str = "formnet.titlebar";

fn file<R: Runtime>(app: &AppHandle<R>) -> Option<PathBuf> {
    app.path().app_config_dir().ok().map(|dir| dir.join(FILE))
}

pub fn desktop_titlebar<R: Runtime>(app: &AppHandle<R>) -> bool {
    cfg!(target_os = "linux")
        && file(app)
            .and_then(|path| std::fs::read_to_string(path).ok())
            .and_then(|text| serde_json::from_str::<serde_json::Value>(&text).ok())
            .and_then(|value| value.get("desktop").and_then(|on| on.as_bool()))
            .unwrap_or(false)
}

pub fn decorated<R: Runtime>(app: &AppHandle<R>) -> bool {
    cfg!(target_os = "macos") || desktop_titlebar(app)
}

/// Puts the mode on the window before the page's first script, for web/public/theme-boot.js. A choice made in this
/// session wins over the file, so a reload paints the mode just chosen.
pub fn script<R: Runtime>(app: &AppHandle<R>) -> String {
    if cfg!(target_os = "macos") {
        return String::new();
    }
    let mode = if desktop_titlebar(app) { "desktop" } else { "own" };
    format!(
        "window.__FORMNET_TITLEBAR = (function () {{ try {{ var m = sessionStorage.getItem({KEY:?}); if (m === \"own\" || m === \"desktop\") return m; }} catch (e) {{}} return {mode:?}; }})();"
    )
}

#[tauri::command]
pub fn titlebar_get<R: Runtime>(app: AppHandle<R>) -> serde_json::Value {
    serde_json::json!({ "own": !decorated(&app), "desktop": desktop_titlebar(&app), "setting": cfg!(target_os = "linux") })
}

#[tauri::command]
pub fn titlebar_set<R: Runtime>(app: AppHandle<R>, desktop: bool) -> Result<serde_json::Value, String> {
    if !cfg!(target_os = "linux") {
        return Ok(titlebar_get(app));
    }
    if let Some(path) = file(&app) {
        if let Some(dir) = path.parent() {
            std::fs::create_dir_all(dir).map_err(|e| e.to_string())?;
        }
        std::fs::write(&path, format!("{{\"desktop\":{desktop}}}")).map_err(|e| e.to_string())?;
    }
    if let Some(window) = app.get_webview_window("main") {
        window.set_decorations(desktop).map_err(|e| e.to_string())?;
        let mode = if desktop { "desktop" } else { "own" };
        window
            .eval(format!("try {{ sessionStorage.setItem({KEY:?}, {mode:?}); }} catch (e) {{}} window.__FORMNET_TITLEBAR = {mode:?};"))
            .map_err(|e| e.to_string())?;
    }
    Ok(titlebar_get(app))
}
