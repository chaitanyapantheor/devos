use tauri_plugin_shell::ShellExt;
use tauri_plugin_shell::process::CommandEvent;

pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_opener::init())
        .plugin(tauri_plugin_shell::init())
        .setup(|app| {
            let handle = app.handle().clone();

            let (mut rx, child) = handle
                .shell()
                .sidecar("devos-orchestrator")
                .expect("devos-orchestrator not listed in bundle.externalBin")
                .env("DEVOS_PORT", "7474")
                .spawn()
                .expect("failed to spawn devos-orchestrator");

            tauri::async_runtime::spawn(async move {
                // Keep child alive — dropping it sends SIGKILL to the orchestrator.
                let _child = child;
                while let Some(event) = rx.recv().await {
                    match event {
                        CommandEvent::Stdout(line) | CommandEvent::Stderr(line) => {
                            eprint!("[orchestrator] {}", String::from_utf8_lossy(&line));
                        }
                        CommandEvent::Terminated(payload) => {
                            eprintln!("[orchestrator] exited with code {:?}", payload.code);
                            break;
                        }
                        _ => {}
                    }
                }
            });

            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
