use std::process::Command;
use std::thread;
use tauri::Manager;

pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_opener::init())
        .setup(|app| {
            let _app_handle = app.handle().clone();

            // Spawn the Go orchestrator as a background process.
            // In dev: binary is at backend/orchestrator relative to project root.
            // In prod: binary lives alongside the app bundle.
            let binary = find_orchestrator_binary();

            thread::spawn(move || {
                match Command::new(&binary)
                    .env("DEVOS_PORT", "7474")
                    .spawn()
                {
                    Ok(mut child) => {
                        eprintln!("[devos] orchestrator started (pid {})", child.id());
                        let _ = child.wait();
                        eprintln!("[devos] orchestrator exited");
                    }
                    Err(e) => {
                        eprintln!("[devos] failed to start orchestrator at {binary}: {e}");
                    }
                }
            });

            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}

fn find_orchestrator_binary() -> String {
    // Dev: relative to project root (two levels up from src-tauri/)
    let candidates = [
        "../../backend/orchestrator",
        "../backend/orchestrator",
        "./devos-orchestrator",
        "devos-orchestrator",
    ];
    for candidate in &candidates {
        if std::path::Path::new(candidate).exists() {
            return candidate.to_string();
        }
    }
    // Fallback: assume it's on PATH or in the same directory
    "devos-orchestrator".to_string()
}
