use std::path::PathBuf;

use serde_json::{Map, Value};
use tauri::{AppHandle, Manager};

const FILE: &str = "window-store.json";
const MAX_BYTES: usize = 1024 * 1024;
const KEPT: [&str; 12] = [
    "formnet.prefs",
    "nodemode_ui_settings",
    "formnet_user_skin",
    "formnet.homeNav",
    "formnet.homeNavHidden",
    "formnet.agentDock",
    "formnet.dockTour",
    "formnet.dialogSpots",
    "formnet.prefsRailCollapsed",
    "formnet.statusInfo",
    "formnet.terminalCapture",
    "formnet.flowFilters",
];

fn known(entries: Map<String, Value>) -> Map<String, Value> {
    entries.into_iter().filter(|(k, v)| v.is_string() && KEPT.contains(&k.as_str())).collect()
}

fn file(app: &AppHandle) -> Option<PathBuf> {
    app.path().app_config_dir().ok().map(|d| d.join(FILE))
}

fn saved(app: &AppHandle) -> Map<String, Value> {
    file(app)
        .and_then(|p| std::fs::read_to_string(p).ok())
        .and_then(|t| serde_json::from_str::<Map<String, Value>>(&t).ok())
        .map(known)
        .unwrap_or_default()
}

pub fn script(app: &AppHandle, origin: &str) -> String {
    let entries = Value::Object(saved(app)).to_string();
    let kept = serde_json::json!(KEPT).to_string();
    format!(
        "(function(){{if(window.location.origin!=={origin:?})return;var s;try{{s=window.localStorage;}}catch(e){{return;}}if(!s)return;var kept={kept},saved={entries};\
try{{if(Object.keys(saved).length)kept.forEach(function(k){{if(Object.prototype.hasOwnProperty.call(saved,k))s.setItem(k,saved[k]);else s.removeItem(k);}});}}catch(e){{}}\
var P=Storage.prototype,set=P.setItem,del=P.removeItem,clr=P.clear,t=0;\
function save(){{t=0;var all={{}};kept.forEach(function(k){{var v=s.getItem(k);if(v!==null)all[k]=v;}});var I=window.__TAURI_INTERNALS__;if(I)I.invoke('window_store_set',{{entries:all}}).catch(function(){{}});}}\
function later(o,k){{if(o===s&&!t&&(k===undefined||kept.indexOf(String(k))>=0))t=setTimeout(save,250);}}\
P.setItem=function(k,v){{set.call(this,k,v);later(this,k);}};P.removeItem=function(k){{del.call(this,k);later(this,k);}};P.clear=function(){{clr.call(this);later(this);}};\
window.addEventListener('pagehide',function(){{if(t){{clearTimeout(t);save();}}}});document.addEventListener('visibilitychange',function(){{if(document.visibilityState==='hidden'&&t){{clearTimeout(t);save();}}}});}})();"
    )
}

#[tauri::command]
pub fn window_store_set(app: AppHandle, entries: Map<String, Value>) -> Result<(), String> {
    let text = Value::Object(known(entries)).to_string();
    if text.len() > MAX_BYTES {
        return Err("The window's settings are larger than 1 MB and were not kept.".into());
    }
    let path = file(&app).ok_or("FormNET has no settings folder on this computer.")?;
    if let Some(dir) = path.parent() {
        std::fs::create_dir_all(dir).map_err(|e| e.to_string())?;
    }
    let tmp = path.with_extension("json.tmp");
    std::fs::write(&tmp, text).map_err(|e| e.to_string())?;
    std::fs::rename(&tmp, &path).map_err(|e| e.to_string())
}
