#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod bridge;
mod window;

use gtk::prelude::*;
use std::{io, path::PathBuf};

#[derive(Debug)]
struct Options {
    backend: Vec<String>,
    theme: String,
    selected: String,
    size: (i32, i32),
    probe: bool,
}

fn options() -> Result<Options, Box<dyn std::error::Error>> {
    let mut options = Options {
        backend: Vec::new(),
        theme: "system".into(),
        selected: String::new(),
        size: (1180, 770),
        probe: false,
    };
    let mut args = std::env::args().skip(1);
    while let Some(flag) = args.next() {
        if flag == "--probe" {
            options.probe = true;
            continue;
        }
        let value = args.next().ok_or("Opção sem valor.")?;
        match flag.as_str() {
            "--fake" | "--seed" | "--incoming" => options.backend.extend([flag, value]),
            "--select" => options.selected = value,
            "--theme" if ["system", "light", "dark"].contains(&value.as_str()) => {
                options.theme = value
            }
            "--size" => {
                let (w, h) = value.split_once('x').ok_or("Tamanho inválido.")?;
                options.size = (
                    w.parse::<i32>()?.clamp(700, 8192),
                    h.parse::<i32>()?.clamp(460, 8192),
                );
            }
            _ => return Err(format!("Opção inválida: {flag}.").into()),
        }
    }
    Ok(options)
}

fn bundled_runtime() -> io::Result<()> {
    let exe = std::env::current_exe()?;
    let share: PathBuf = exe
        .parent()
        .and_then(|bin| bin.parent())
        .ok_or_else(|| io::Error::other("A pasta do aplicativo não foi encontrada."))?
        .join("share");
    let schemas = share.join("glib-2.0").join("schemas");
    if schemas.join("gschemas.compiled").is_file() {
        // SAFETY: This runs on Windows, before GTK starts any threads.
        unsafe {
            std::env::set_var("GSETTINGS_SCHEMA_DIR", schemas);
            std::env::set_var("XDG_DATA_DIRS", share);
        }
    }
    Ok(())
}

fn run() -> Result<i32, Box<dyn std::error::Error>> {
    let opts = options()?;
    if opts.probe {
        bridge::probe(&opts.backend)?;
        return Ok(0);
    }
    bundled_runtime()?;
    let app = gtk::Application::builder()
        .application_id("com.evertonbazu.whats4.rust")
        .flags(gtk::gio::ApplicationFlags::NON_UNIQUE)
        .build();
    app.connect_activate(move |app| match bridge::Bridge::open(&opts.backend) {
        Ok(backend) => window::open(app, backend, &opts),
        Err(_) => window::error(app, "Não foi possível iniciar o serviço local do Whats4."),
    });
    Ok(i32::from(app.run_with_args(&["Whats4UI"])))
}

fn main() {
    match run() {
        Ok(code) => std::process::exit(code),
        Err(err) => {
            eprintln!("{err}");
            std::process::exit(1);
        }
    }
}
