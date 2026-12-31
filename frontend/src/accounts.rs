use crate::{Options, bridge::Bridge, window};
use gtk::{glib, prelude::*};
use std::{
    env,
    fs::{self, OpenOptions},
    io::{self, Read, Write},
    os::windows::fs::MetadataExt,
    path::{Path, PathBuf},
};

const NAME_FILE: &str = "profile-name.txt";
const REPARSE_POINT: u32 = 0x400;

#[derive(Clone)]
pub struct Profile {
    id: String,
    name: String,
}

impl Profile {
    pub fn primary() -> Self {
        Self {
            id: String::new(),
            name: "Conta principal".into(),
        }
    }

    pub fn window_name(&self) -> String {
        format!("whats4-account-{}", self.id)
    }

    pub fn window_title(&self) -> String {
        if self.id.is_empty() {
            "Whats4".into()
        } else {
            format!("Whats4 — {}", self.name)
        }
    }
}

fn profiles_dir() -> io::Result<PathBuf> {
    let appdata = env::var_os("APPDATA")
        .filter(|path| !path.is_empty())
        .ok_or_else(|| io::Error::new(io::ErrorKind::NotFound, "Pasta de perfis indisponível."))?;
    Ok(PathBuf::from(appdata).join("whats4").join("profiles"))
}

fn valid_id(id: &str) -> bool {
    id.len() == 32
        && id
            .bytes()
            .all(|byte| byte.is_ascii_digit() || (b'a'..=b'f').contains(&byte))
}

fn valid_name(name: &str) -> bool {
    !name.trim().is_empty() && name.chars().count() <= 48 && !name.chars().any(char::is_control)
}

fn normal_dir(path: &Path) -> io::Result<()> {
    let meta = fs::symlink_metadata(path)?;
    if meta.is_dir() && meta.file_attributes() & REPARSE_POINT == 0 {
        Ok(())
    } else {
        Err(io::Error::other("Pasta de perfis inválida."))
    }
}

fn list(root: &Path) -> io::Result<Vec<Profile>> {
    match normal_dir(root) {
        Ok(()) => {}
        Err(err) if err.kind() == io::ErrorKind::NotFound => return Ok(vec![Profile::primary()]),
        Err(err) => return Err(err),
    }
    let mut all = Vec::new();
    for entry in fs::read_dir(root)? {
        let entry = entry?;
        let Ok(id) = entry.file_name().into_string() else {
            continue;
        };
        if !valid_id(&id) || normal_dir(&entry.path()).is_err() {
            continue;
        }
        let file = entry.path().join(NAME_FILE);
        let Ok(meta) = fs::symlink_metadata(&file) else {
            continue;
        };
        if !meta.is_file() || meta.file_attributes() & REPARSE_POINT != 0 {
            continue;
        }
        let mut name = String::new();
        if fs::File::open(file)
            .and_then(|file| file.take(193).read_to_string(&mut name))
            .is_err()
        {
            continue;
        }
        if valid_name(&name) {
            all.push(Profile { id, name });
        }
    }
    all.sort_by(|a, b| {
        a.name
            .to_lowercase()
            .cmp(&b.name.to_lowercase())
            .then(a.id.cmp(&b.id))
    });
    all.insert(0, Profile::primary());
    Ok(all)
}

fn create(root: &Path, name: &str) -> io::Result<Profile> {
    let name = name.trim();
    if !valid_name(name) {
        return Err(io::Error::other("Nome de conta inválido."));
    }
    fs::create_dir_all(root)?;
    normal_dir(root)?;
    let id = glib::uuid_string_random().replace('-', "");
    let folder = root.join(&id);
    fs::create_dir(&folder)?;
    let name_file = folder.join(NAME_FILE);
    let result = (|| {
        let mut file = OpenOptions::new()
            .write(true)
            .create_new(true)
            .open(&name_file)?;
        file.write_all(name.as_bytes())?;
        file.sync_all()
    })();
    if let Err(error) = result {
        let _ = fs::remove_file(name_file);
        let _ = fs::remove_dir(folder);
        return Err(error);
    }
    Ok(Profile {
        id,
        name: name.into(),
    })
}

pub fn open(app: &gtk::Application, options: &Options, profile: Profile) {
    if let Some(existing) = app
        .windows()
        .into_iter()
        .find(|window| window.widget_name() == profile.window_name())
    {
        existing.present();
        return;
    }
    match Bridge::open(&options.backend, &profile.id) {
        Ok(backend) => window::open(app, backend, options, &profile),
        Err(_) => window::error(app, "Não foi possível iniciar o serviço local do Whats4."),
    }
}

pub fn show(parent: &gtk::ApplicationWindow, options: &Options) {
    let Some(app) = parent.application() else {
        return;
    };
    let root = profiles_dir();
    let dialog = gtk::Window::builder()
        .title("Contas do Whats4")
        .transient_for(parent)
        .modal(true)
        .default_width(410)
        .default_height(345)
        .build();
    let body = gtk::Box::new(gtk::Orientation::Vertical, 10);
    body.add_css_class("account-list");
    let dialog_status = gtk::Label::new(None);
    dialog_status.set_xalign(0.0);
    dialog_status.set_wrap(true);
    dialog_status.set_visible(false);
    let account_list = gtk::Box::new(gtk::Orientation::Vertical, 5);
    let scroll = gtk::ScrolledWindow::builder()
        .vexpand(true)
        .hscrollbar_policy(gtk::PolicyType::Never)
        .child(&account_list)
        .build();
    body.append(&scroll);
    let form = gtk::Box::new(gtk::Orientation::Horizontal, 6);
    let entry = gtk::Entry::new();
    entry.set_hexpand(true);
    entry.set_placeholder_text(Some("Nome da nova conta"));
    entry.set_max_length(48);
    let add = gtk::Button::with_label("Adicionar conta");
    add.add_css_class("suggested-action");
    add.set_sensitive(false);
    form.append(&entry);
    form.append(&add);
    body.append(&form);
    body.append(&dialog_status);
    dialog.set_child(Some(&body));

    let result = root.and_then(|root| list(&root).map(|profiles| (root, profiles)));
    match result {
        Ok((root, profiles)) => {
            for profile in profiles {
                let account = gtk::Button::with_label(&profile.name);
                let app = app.clone();
                let options = options.clone();
                let weak = dialog.downgrade();
                account.connect_clicked(move |_| {
                    if let Some(dialog) = weak.upgrade() {
                        dialog.close();
                    }
                    open(&app, &options, profile.clone());
                });
                account_list.append(&account);
            }
            let weak_button = add.downgrade();
            entry.connect_changed(move |entry| {
                if let Some(button) = weak_button.upgrade() {
                    button.set_sensitive(valid_name(entry.text().trim()));
                }
            });
            let options = options.clone();
            let weak = dialog.downgrade();
            let input = entry.clone();
            add.connect_clicked(move |_| match create(&root, &input.text()) {
                Ok(profile) => {
                    if let Some(dialog) = weak.upgrade() {
                        dialog.close();
                    }
                    open(&app, &options, profile);
                }
                Err(_) => {
                    dialog_status.set_text("Não foi possível criar a conta neste computador.");
                    dialog_status.set_visible(true);
                }
            });
            let weak_button = add.downgrade();
            entry.connect_activate(move |_| {
                if let Some(button) = weak_button.upgrade()
                    && button.is_sensitive()
                {
                    button.emit_clicked();
                }
            });
        }
        Err(_) => {
            dialog_status.set_text("Não foi possível carregar os perfis locais.");
            dialog_status.set_visible(true);
            entry.set_sensitive(false);
        }
    }
    dialog.present();
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn profiles_are_persisted_separately() -> io::Result<()> {
        let root = env::temp_dir().join(format!("whats4-profiles-{}", glib::uuid_string_random()));
        assert_eq!(list(&root)?.len(), 1);
        let a = create(&root, "Pessoal")?;
        let b = create(&root, "Loja")?;
        assert_ne!(a.id, b.id);
        assert_eq!(
            fs::read_to_string(root.join(&a.id).join(NAME_FILE))?,
            "Pessoal"
        );
        let names: Vec<_> = list(&root)?.into_iter().map(|p| p.name).collect();
        assert_eq!(names, ["Conta principal", "Loja", "Pessoal"]);
        assert!(!valid_id("../perfil"));
        fs::remove_dir_all(root)
    }
}
