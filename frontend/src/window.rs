use crate::{
    Options,
    accounts::{self, Profile},
    bridge::{Bridge, Envelope, PROTOCOL_VERSION},
};
use base64::Engine;
use gtk::{glib, prelude::*};
use serde::Deserialize;
use serde_json::{Value, json};
use std::{
    cell::{Cell, RefCell},
    collections::HashMap,
    rc::Rc,
    time::Duration,
};

mod search;
use search::ChatSearch;

#[derive(Clone, Deserialize)]
#[serde(rename_all = "PascalCase")]
struct Chat {
    #[serde(rename = "ID")]
    id: String,
    name: String,
    kind: i32,
    last_message: String,
    unread: i32,
    archived: bool,
    is_parent: bool,
}

impl Chat {
    fn interactive(&self) -> bool {
        self.kind <= 1 && !self.is_parent
    }
}

#[derive(Clone, Deserialize)]
#[serde(rename_all = "PascalCase")]
struct Quote {
    text: String,
    file_name: String,
    kind: i32,
    from_me: bool,
    missing: bool,
}

#[derive(Clone, Deserialize)]
#[serde(rename_all = "PascalCase")]
struct Reaction {
    emoji: String,
    from_me: bool,
}

#[derive(Clone, Deserialize)]
#[serde(rename_all = "PascalCase")]
struct Message {
    #[serde(rename = "ID")]
    id: String,
    text: String,
    sender_name: String,
    file_name: String,
    from_me: bool,
    deleted: bool,
    at: String,
    at_unix: i64,
    at_nanos: u32,
    kind: i32,
    status: i32,
    cursor: Value,
    view_once: bool,
    quote: Option<Quote>,
    reactions: Vec<Reaction>,
    can_reply: bool,
    can_react: bool,
}

enum Reply {
    Login,
    Logout,
    Chats,
    History {
        chat: String,
        older: bool,
    },
    Send {
        chat: String,
        draft: Option<String>,
        quoted: Option<String>,
    },
    React {
        chat: String,
        message: String,
    },
    RefreshMessage {
        chat: String,
        message: String,
    },
    Search {
        chat: String,
        generation: u64,
    },
    Context {
        chat: String,
        target: String,
        generation: u64,
    },
    Save,
}

struct Ui {
    backend: Bridge,
    serial: Cell<u64>,
    pending: RefCell<HashMap<u64, Reply>>,
    window: gtk::ApplicationWindow,
    pages: gtk::Stack,
    status: gtk::Label,
    notice: gtk::Label,
    qr: gtk::Picture,
    login: gtk::Button,
    logout: gtk::Button,
    search: gtk::SearchEntry,
    chat_search: ChatSearch,
    chats_list: gtk::ListBox,
    title: gtk::Label,
    timeline: gtk::Box,
    scroll: gtk::ScrolledWindow,
    older: gtk::Button,
    entry: gtk::Entry,
    send: gtk::Button,
    attach: gtk::Button,
    quote_bar: gtk::Box,
    quote_label: gtk::Label,
    quote_cancel: gtk::Button,
    chats: RefCell<Vec<Chat>>,
    selected: RefCell<Option<Chat>>,
    requested_chat: RefCell<String>,
    messages: RefCell<Vec<Message>>,
    drafts: RefCell<HashMap<String, String>>,
    quotes: RefCell<HashMap<String, (String, String)>>,
    has_older: Cell<bool>,
    online: Cell<bool>,
    simulation_online: bool,
    chats_dirty: Cell<bool>,
    history_dirty: Cell<bool>,
    reaction_updates: RefCell<std::collections::HashSet<String>>,
}

fn label(text: &str, class: &str) -> gtk::Label {
    let label = gtk::Label::new(Some(text));
    label.set_xalign(0.0);
    if !class.is_empty() {
        label.add_css_class(class);
    }
    label
}

fn button(text: &str) -> gtk::Button {
    gtk::Button::with_label(text)
}

fn message_text<'a>(text: &'a str, file: &'a str, kind: i32) -> &'a str {
    if !text.is_empty() {
        return text;
    }
    if !file.is_empty() {
        return file;
    }
    match kind {
        1 => "Imagem",
        2 => "Vídeo",
        3 => "Áudio",
        4 => "Documento",
        5 => "Figurinha",
        6 => "Enquete",
        7 => "Localização",
        8 => "Contato",
        _ => "Mensagem",
    }
}

fn display_time(at: &str, format: &str) -> String {
    glib::DateTime::from_iso8601(at, None)
        .and_then(|date| date.to_local())
        .and_then(|date| date.format(format))
        .map(|date| date.to_string())
        .unwrap_or_default()
}

fn section(orientation: gtk::Orientation, spacing: i32, class: &str) -> gtk::Box {
    let container = gtk::Box::new(orientation, spacing);
    if !class.is_empty() {
        container.add_css_class(class);
    }
    container
}

pub(super) fn error(app: &gtk::Application, text: &str) {
    let window = gtk::ApplicationWindow::builder()
        .application(app)
        .title("Whats4")
        .default_width(440)
        .default_height(140)
        .child(&gtk::Label::new(Some(text)))
        .build();
    window.present();
}

pub(super) fn open(app: &gtk::Application, backend: Bridge, opts: &Options, profile: &Profile) {
    use gtk::Orientation::{Horizontal, Vertical};
    let dark = match opts.theme.as_str() {
        "dark" => true,
        "light" => false,
        _ => gtk::Settings::default()
            .is_some_and(|settings| settings.is_gtk_application_prefer_dark_theme()),
    };
    if opts.theme != "system"
        && let Some(settings) = gtk::Settings::default()
    {
        settings.set_gtk_application_prefer_dark_theme(dark);
    }

    let window = gtk::ApplicationWindow::builder()
        .application(app)
        .title(profile.window_title())
        .default_width(opts.size.0)
        .default_height(opts.size.1)
        .build();
    window.set_widget_name(&profile.window_name());
    if dark {
        window.add_css_class("dark");
    }
    let styles = gtk::CssProvider::new();
    styles.load_from_data(include_str!("style.css"));
    gtk::style_context_add_provider_for_display(
        &gtk::prelude::WidgetExt::display(&window),
        &styles,
        gtk::STYLE_PROVIDER_PRIORITY_APPLICATION,
    );

    let root = section(Vertical, 0, "");
    let header = section(Horizontal, 18, "window-head");
    header.append(&label("Whats4", "brand"));
    let status = label("Iniciando…", "connection");
    status.set_hexpand(true);
    header.append(&status);
    if opts.backend.is_empty() {
        let profiles = button("Contas");
        header.append(&profiles);
        let parent = window.downgrade();
        let options = opts.clone();
        profiles.connect_clicked(move |_| {
            if let Some(parent) = parent.upgrade() {
                accounts::show(&parent, &options);
            }
        });
    }
    let logout = button("Desvincular");
    logout.set_visible(false);
    header.append(&logout);
    root.append(&header);
    let notice = label("", "notice");
    notice.set_wrap(true);
    notice.set_visible(false);
    root.append(&notice);

    let pages = gtk::Stack::new();
    pages.set_vexpand(true);
    root.append(&pages);
    let login_page = section(Vertical, 15, "login");
    login_page.set_halign(gtk::Align::Center);
    login_page.set_valign(gtk::Align::Center);
    login_page.append(&label("Vincule seu WhatsApp", "heading"));
    let how = label(
        "No celular, abra Aparelhos conectados e escolha Conectar um aparelho.",
        "",
    );
    how.set_wrap(true);
    how.set_max_width_chars(37);
    login_page.append(&how);
    let qr = gtk::Picture::new();
    qr.set_size_request(242, 242);
    qr.set_visible(false);
    login_page.append(&qr);
    let login = button("Gerar outro código");
    login.set_sensitive(false);
    login_page.append(&login);
    pages.add_named(&login_page, Some("login"));

    let split = section(Horizontal, 0, "");
    pages.add_named(&split, Some("chats"));
    let sidebar = section(Vertical, 0, "sidebar");
    sidebar.set_size_request(275, -1);
    split.append(&sidebar);
    let sidebar_head = section(Vertical, 12, "sidebar-top");
    sidebar_head.append(&label("Conversas", "heading"));
    let search = gtk::SearchEntry::new();
    search.set_placeholder_text(Some("Buscar conversas"));
    sidebar_head.append(&search);
    sidebar.append(&sidebar_head);
    let chats_list = gtk::ListBox::new();
    chats_list.set_selection_mode(gtk::SelectionMode::None);
    let chat_scroll = gtk::ScrolledWindow::builder()
        .vexpand(true)
        .hscrollbar_policy(gtk::PolicyType::Never)
        .child(&chats_list)
        .build();
    sidebar.append(&chat_scroll);

    let conversation = section(Vertical, 0, "");
    conversation.set_hexpand(true);
    split.append(&conversation);
    let toolbar = section(Horizontal, 8, "chat-header");
    let title = label("Selecione uma conversa", "heading");
    title.set_hexpand(true);
    title.set_ellipsize(gtk::pango::EllipsizeMode::End);
    toolbar.append(&title);
    let older = button("Carregar anteriores");
    older.set_visible(false);
    toolbar.append(&older);
    let chat_search = ChatSearch::new();
    toolbar.append(&chat_search.open);
    conversation.append(&toolbar);
    conversation.append(&chat_search.panel);
    conversation.append(&chat_search.latest);
    let timeline = section(Vertical, 8, "messages");
    let scroll = gtk::ScrolledWindow::builder()
        .vexpand(true)
        .hscrollbar_policy(gtk::PolicyType::Never)
        .child(&timeline)
        .build();
    scroll.add_css_class("timeline");
    conversation.append(&scroll);

    let quote_bar = section(Horizontal, 8, "quote-bar");
    let quote_label = label("", "preview");
    quote_label.set_hexpand(true);
    quote_label.set_ellipsize(gtk::pango::EllipsizeMode::End);
    quote_bar.append(&quote_label);
    let quote_cancel = button("Cancelar citação");
    quote_bar.append(&quote_cancel);
    conversation.append(&quote_bar);

    let composer = section(Horizontal, 8, "composer");
    let attach = button("Anexar");
    composer.append(&attach);
    let entry = gtk::Entry::new();
    entry.set_max_length(65_535);
    entry.set_hexpand(true);
    entry.set_placeholder_text(Some("Digite uma mensagem"));
    composer.append(&entry);
    let send = button("Enviar");
    send.add_css_class("suggested-action");
    composer.append(&send);
    conversation.append(&composer);
    window.set_child(Some(&root));

    let ui = Rc::new(Ui {
        backend,
        window,
        pages,
        status,
        notice,
        qr,
        login,
        logout,
        search,
        chat_search,
        chats_list,
        title,
        timeline,
        scroll,
        older,
        entry,
        send,
        attach,
        quote_bar,
        quote_label,
        quote_cancel,
        serial: Cell::new(0),
        pending: RefCell::default(),
        chats: RefCell::default(),
        selected: RefCell::default(),
        requested_chat: RefCell::new(opts.selected.clone()),
        messages: RefCell::default(),
        drafts: RefCell::default(),
        quotes: RefCell::default(),
        has_older: Cell::new(false),
        online: Cell::new(false),
        simulation_online: opts
            .backend
            .windows(2)
            .any(|pair| pair[0] == "--fake" && pair[1] != "offline"),
        chats_dirty: Cell::new(false),
        history_dirty: Cell::new(false),
        reaction_updates: RefCell::default(),
    });
    ui.connect();
    ui.update_controls();

    let running = Rc::new(Cell::new(true));
    let running_on_close = running.clone();
    ui.window.connect_close_request(move |_| {
        running_on_close.set(false);
        glib::Propagation::Proceed
    });
    let receiver = ui.clone();
    glib::timeout_add_local(Duration::from_millis(40), move || {
        if !running.get() {
            return glib::ControlFlow::Break;
        }
        for _ in 0..32 {
            match receiver.backend.received.try_recv() {
                Ok(Some(envelope)) => receiver.handle(envelope),
                Err(std::sync::mpsc::TryRecvError::Empty) => break,
                _ => {
                    receiver.online.set(false);
                    receiver.update_controls();
                    receiver.status.set_text("Serviço local encerrado");
                    receiver.show_notice("Feche esta janela e abra o Whats4 novamente. Confira se já existe outra janela aberta.");
                    return glib::ControlFlow::Break;
                }
            }
        }
        if receiver.chats_dirty.replace(false) {
            receiver.refresh_chats();
        }
        if receiver.history_dirty.replace(false) {
            receiver.fetch_history(false);
        }
        receiver.refresh_reactions();
        glib::ControlFlow::Continue
    });
    ui.window.present();
}

impl Ui {
    fn connect(self: &Rc<Self>) {
        self.connect_chat_search();
        let weak = Rc::downgrade(self);
        self.quote_cancel.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                if let Some(chat) = ui.selected.borrow().as_ref() {
                    ui.quotes.borrow_mut().remove(&chat.id);
                }
                ui.update_controls();
                ui.entry.grab_focus();
            }
        });
        let weak = Rc::downgrade(self);
        self.search.connect_search_changed(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.render_chats();
            }
        });
        let weak = Rc::downgrade(self);
        self.entry.connect_changed(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.update_controls();
            }
        });
        let weak = Rc::downgrade(self);
        self.entry.connect_activate(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.send_text();
            }
        });
        let weak = Rc::downgrade(self);
        self.send.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.send_text();
            }
        });
        let weak = Rc::downgrade(self);
        self.older.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.fetch_history(true);
            }
        });
        let weak = Rc::downgrade(self);
        self.attach.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.choose_attachment();
            }
        });
        let weak = Rc::downgrade(self);
        self.login.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.start_login();
            }
        });
        let weak = Rc::downgrade(self);
        self.logout.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.confirm_logout();
            }
        });
    }

    fn request(&self, reply: Reply, method: &str, data: Value) -> bool {
        let id = self.serial.get() + 1;
        self.serial.set(id);
        match self.backend.request(id, method, data) {
            Ok(()) => {
                self.pending.borrow_mut().insert(id, reply);
                self.update_controls();
                true
            }
            Err(err) => {
                self.show_notice(err);
                false
            }
        }
    }

    fn show_notice(&self, text: &str) {
        self.notice.set_text(text);
        self.notice.set_visible(!text.is_empty());
    }

    fn start_login(&self) {
        self.show_notice("");
        self.status.set_text("Conectando…");
        self.qr.set_visible(false);
        self.login.set_sensitive(false);
        self.request(Reply::Login, "login", json!({}));
    }

    fn confirm_logout(self: &Rc<Self>) {
        let dialog = gtk::AlertDialog::builder()
            .modal(true)
            .message("Desvincular o Whats4 deste computador?")
            .detail("Será preciso escanear um novo QR Code para voltar a usar sua conta.")
            .buttons(["Cancelar", "Desvincular"])
            .cancel_button(0)
            .default_button(0)
            .build();
        let weak = Rc::downgrade(self);
        dialog.choose(
            Some(&self.window),
            gtk::gio::Cancellable::NONE,
            move |choice| {
                if let (Ok(1), Some(ui)) = (choice, weak.upgrade()) {
                    ui.request(Reply::Logout, "logout", json!({}));
                }
            },
        );
    }

    fn connected(&self, connected: bool) {
        self.online.set(connected);
        self.status.set_text(if connected {
            "Conectado"
        } else {
            "Conectando…"
        });
        self.qr.set_paintable(None::<&gtk::gdk::Paintable>);
        self.qr.set_visible(false);
        self.pages.set_visible_child_name("chats");
        self.logout.set_visible(true);
        self.update_controls();
        self.chats_dirty.set(true);
    }

    fn refresh_chats(&self) {
        if !self
            .pending
            .borrow()
            .values()
            .any(|reply| matches!(reply, Reply::Chats))
        {
            self.request(Reply::Chats, "chats", json!({}));
        }
    }

    fn handle(self: &Rc<Self>, envelope: Envelope) {
        let Envelope {
            id,
            event,
            data,
            error,
        } = envelope;
        if id != 0 {
            self.handle_reply(id, data, &error);
            return;
        }
        match event.as_str() {
            "ready" if data == PROTOCOL_VERSION => self.start_login(),
            "ready" => self.show_notice("A interface e o serviço local têm versões incompatíveis."),
            "qr" => {
                if let Some(bytes) = data
                    .as_str()
                    .and_then(|s| base64::engine::general_purpose::STANDARD.decode(s).ok())
                    && let Ok(texture) =
                        gtk::gdk::Texture::from_bytes(&glib::Bytes::from_owned(bytes))
                {
                    self.qr.set_paintable(Some(&texture));
                    self.qr.set_visible(true);
                    self.login.set_sensitive(false);
                }
            }
            "status" => match data.as_str().unwrap_or_default() {
                "logged_in" => self.connected(self.simulation_online),
                "connected" => self.connected(true),
                "connecting" => {
                    self.online.set(false);
                    self.status.set_text("Conectando…");
                }
                "disconnected" => {
                    self.online.set(false);
                    self.status.set_text("Sem conexão");
                }
                "qr" => self.status.set_text("Aguardando leitura do QR Code"),
                "logged_out" => {
                    self.online.set(false);
                    self.logout.set_visible(false);
                    self.chats.borrow_mut().clear();
                    self.messages.borrow_mut().clear();
                    self.drafts.borrow_mut().clear();
                    self.quotes.borrow_mut().clear();
                    self.reaction_updates.borrow_mut().clear();
                    self.selected.borrow_mut().take();
                    self.chat_search.reset();
                    self.entry.set_text("");
                    self.title.set_text("Selecione uma conversa");
                    self.has_older.set(false);
                    self.render_chats();
                    self.render_history(false, false);
                    self.pages.set_visible_child_name("login");
                    self.status.set_text("Conta desvinculada");
                    self.login.set_sensitive(true);
                }
                "timeout" | "error" => {
                    self.status.set_text("O pareamento precisa ser reiniciado");
                    self.qr.set_visible(false);
                    self.login.set_sensitive(true);
                }
                _ => {}
            },
            "chats" => self.chats_dirty.set(true),
            "messages" => {
                self.chats_dirty.set(true);
                if self
                    .selected
                    .borrow()
                    .as_ref()
                    .is_some_and(|chat| Some(chat.id.as_str()) == data["Chat"].as_str())
                {
                    self.history_dirty.set(true);
                    if let Some(ids) = data["IDs"].as_array() {
                        self.context_messages_changed(ids, data["Removed"] == true);
                    }
                }
            }
            "reaction" => {
                if let (Some(chat), Some(message)) =
                    (data["Chat"].as_str(), data["Message"].as_str())
                    && self.is_selected(chat)
                    && (self.messages.borrow().iter().any(|row| row.id == message)
                        || self.chat_search.contains(message))
                {
                    self.reaction_updates
                        .borrow_mut()
                        .insert(message.to_owned());
                }
            }
            _ => {}
        }
        self.update_controls();
    }

    fn handle_reply(self: &Rc<Self>, id: u64, data: Value, error: &str) {
        let Some(reply) = self.pending.borrow_mut().remove(&id) else {
            return;
        };
        let reply = match reply {
            Reply::Search { chat, generation } => {
                self.show_search_results(&chat, generation, data, error);
                return;
            }
            Reply::Context {
                chat,
                target,
                generation,
            } => {
                self.show_message_context(&chat, target, generation, data, error);
                return;
            }
            reply => reply,
        };
        if !error.is_empty() {
            if matches!(reply, Reply::Login) {
                self.login.set_sensitive(true);
            }
            let detail = match reply {
                Reply::Send { .. } => {
                    "Não foi possível confirmar o envio. Confira a conversa antes de tentar novamente."
                }
                Reply::History { .. } => "Não foi possível carregar o histórico.",
                Reply::Chats => "Não foi possível carregar as conversas.",
                Reply::Save => "Não foi possível salvar o arquivo.",
                Reply::React { .. } => {
                    "Não foi possível confirmar a reação. Confira a mensagem antes de tentar novamente."
                }
                Reply::RefreshMessage { .. } => return,
                _ => error,
            };
            self.show_notice(detail);
            self.update_controls();
            return;
        }
        match reply {
            Reply::Chats if self.pages.visible_child_name().as_deref() == Some("chats") => {
                let chats: Vec<Chat> = serde_json::from_value(data).unwrap_or_default();
                let requested = self.requested_chat.borrow().clone();
                let selected = self.selected.borrow().as_ref().map(|chat| chat.id.clone());
                let updated = chats
                    .iter()
                    .find(|chat| Some(&chat.id) == selected.as_ref())
                    .cloned();
                *self.chats.borrow_mut() = chats;
                if let Some(chat) = updated {
                    self.title.set_text(&chat.name);
                    self.selected.replace(Some(chat));
                }
                self.render_chats();
                if !requested.is_empty() {
                    let chat = self
                        .chats
                        .borrow()
                        .iter()
                        .find(|chat| chat.id == requested)
                        .cloned();
                    if let Some(chat) = chat {
                        self.requested_chat.borrow_mut().clear();
                        self.select(chat);
                    }
                }
            }
            Reply::History { chat, older } if self.is_selected(&chat) => {
                let Ok(rows) = serde_json::from_value::<Vec<Message>>(data) else {
                    self.show_notice("O serviço retornou um histórico inválido.");
                    self.update_controls();
                    return;
                };
                let initial = self.messages.borrow().is_empty();
                if older || initial {
                    self.has_older.set(rows.len() == 50);
                }
                {
                    let mut messages = self.messages.borrow_mut();
                    let mut updates: HashMap<_, _> =
                        rows.into_iter().map(|row| (row.id.clone(), row)).collect();
                    for old in messages.iter_mut() {
                        if let Some(row) = updates.remove(&old.id) {
                            *old = row;
                        }
                    }
                    messages.extend(updates.into_values());
                    messages.sort_by(|a, b| {
                        (a.at_unix, a.at_nanos, a.cursor["Seq"].as_i64())
                            .cmp(&(b.at_unix, b.at_nanos, b.cursor["Seq"].as_i64()))
                            .then(a.id.cmp(&b.id))
                    });
                }
                self.render_history(older, initial);
            }
            Reply::Send {
                chat,
                draft,
                quoted,
            } => {
                let failed = data["Status"].as_i64().is_some_and(|status| status >= 5);
                if failed {
                    self.show_notice("Não foi possível confirmar o envio. Confira a conversa antes de tentar novamente.");
                } else {
                    if let Some(draft) = draft {
                        if self.is_selected(&chat) && self.entry.text() == draft {
                            self.entry.set_text("");
                        }
                        let mut drafts = self.drafts.borrow_mut();
                        if drafts.get(&chat) == Some(&draft) {
                            drafts.remove(&chat);
                        }
                    }
                    let mut quotes = self.quotes.borrow_mut();
                    if quotes
                        .get(&chat)
                        .is_some_and(|(id, _)| Some(id) == quoted.as_ref())
                    {
                        quotes.remove(&chat);
                    }
                }
                if self.is_selected(&chat) {
                    self.history_dirty.set(true);
                }
                self.chats_dirty.set(true);
            }
            Reply::RefreshMessage { chat, message } if self.is_selected(&chat) => {
                let Ok(updated) = serde_json::from_value::<Message>(data) else {
                    return;
                };
                if updated.id == message {
                    let changed = {
                        let mut rows = self.messages.borrow_mut();
                        if let Some(row) = rows.iter_mut().find(|row| row.id == message) {
                            row.reactions.clone_from(&updated.reactions);
                            true
                        } else {
                            false
                        }
                    };
                    if changed {
                        self.render_history(false, false);
                    }
                    if self.chat_search.replace_message(updated) {
                        self.render_context(false);
                    }
                }
            }
            Reply::Save => self.show_notice("Arquivo salvo."),
            _ => {}
        }
        self.update_controls();
    }

    fn is_selected(&self, chat: &str) -> bool {
        self.selected
            .borrow()
            .as_ref()
            .is_some_and(|current| current.id == chat)
    }

    fn busy_history(&self, id: &str) -> bool {
        self.pending
            .borrow()
            .values()
            .any(|p| matches!(p, Reply::History { chat, .. } if chat == id))
    }

    fn busy_send(&self, id: &str) -> bool {
        self.pending
            .borrow()
            .values()
            .any(|p| matches!(p, Reply::Send { chat, .. } if chat == id))
    }

    fn update_controls(&self) {
        let pending_logout = self
            .pending
            .borrow()
            .values()
            .any(|p| matches!(p, Reply::Logout));
        self.logout.set_sensitive(!pending_logout);
        let selected = self.selected.borrow();
        let can_compose = selected
            .as_ref()
            .is_some_and(|chat| chat.interactive() && !self.busy_send(&chat.id))
            && self.online.get()
            && !pending_logout;
        self.entry.set_sensitive(can_compose);
        self.send
            .set_sensitive(can_compose && !self.entry.text().trim().is_empty());
        self.attach.set_sensitive(can_compose);
        let quotes = self.quotes.borrow();
        let quoted = selected.as_ref().and_then(|chat| quotes.get(&chat.id));
        self.quote_bar.set_visible(quoted.is_some());
        if let Some((_, preview)) = quoted {
            self.quote_label.set_text(preview);
        }
        self.quote_cancel.set_sensitive(
            selected
                .as_ref()
                .is_some_and(|chat| !self.busy_send(&chat.id)),
        );
        self.chat_search
            .open
            .set_sensitive(selected.is_some() && !pending_logout);
        self.older
            .set_visible(self.has_older.get() && !self.chat_search.detached());
        self.older.set_sensitive(
            selected
                .as_ref()
                .is_some_and(|chat| !self.busy_history(&chat.id)),
        );
    }

    fn render_chats(self: &Rc<Self>) {
        while let Some(row) = self.chats_list.first_child() {
            self.chats_list.remove(&row);
        }
        let query = self.search.text().trim().to_lowercase();
        for chat in self.chats.borrow().iter().filter(|chat| {
            (!chat.archived || !query.is_empty())
                && (chat.name.to_lowercase().contains(&query)
                    || chat.last_message.to_lowercase().contains(&query))
        }) {
            let row = gtk::ListBoxRow::new();
            row.add_css_class("chat");
            if self.is_selected(&chat.id) {
                row.add_css_class("current");
            }
            let body = section(gtk::Orientation::Horizontal, 9, "");
            let initial = chat
                .name
                .chars()
                .next()
                .unwrap_or('?')
                .to_uppercase()
                .to_string();
            let avatar = label(&initial, "avatar");
            avatar.set_xalign(0.5);
            body.append(&avatar);
            let summary = section(gtk::Orientation::Vertical, 3, "");
            summary.set_hexpand(true);
            let name = label(&chat.name, "name");
            name.set_ellipsize(gtk::pango::EllipsizeMode::End);
            summary.append(&name);
            let last = label(chat.last_message.trim(), "preview");
            last.set_ellipsize(gtk::pango::EllipsizeMode::End);
            summary.append(&last);
            body.append(&summary);
            if chat.unread > 0 {
                let unread = label(&chat.unread.to_string(), "badge");
                unread.set_valign(gtk::Align::Center);
                body.append(&unread);
            }
            row.set_child(Some(&body));
            let weak = Rc::downgrade(self);
            let picked = chat.clone();
            row.connect_activate(move |_| {
                if let Some(ui) = weak.upgrade() {
                    ui.select(picked.clone());
                }
            });
            self.chats_list.append(&row);
        }
    }

    fn select(self: &Rc<Self>, chat: Chat) {
        if self.is_selected(&chat.id) {
            return;
        }
        let draft = self
            .drafts
            .borrow()
            .get(&chat.id)
            .cloned()
            .unwrap_or_default();
        self.title.set_text(&chat.name);
        let previous = self.selected.replace(Some(chat));
        self.chat_search.reset();
        if let Some(previous) = previous {
            self.drafts
                .borrow_mut()
                .insert(previous.id, self.entry.text().to_string());
        }
        self.entry.set_text(&draft);
        self.messages.borrow_mut().clear();
        self.reaction_updates.borrow_mut().clear();
        self.has_older.set(false);
        self.show_notice("");
        self.render_chats();
        self.render_history(false, false);
        self.fetch_history(false);
    }

    fn fetch_history(&self, older: bool) {
        let Some(chat) = self.selected.borrow().clone() else {
            return;
        };
        if self.busy_history(&chat.id) {
            if !older {
                self.history_dirty.set(true);
            }
            return;
        }
        let before = if older {
            self.messages
                .borrow()
                .first()
                .map(|message| message.cursor.clone())
        } else {
            None
        };
        if older && before.is_none() {
            return;
        }
        self.request(
            Reply::History {
                chat: chat.id.clone(),
                older,
            },
            "messages",
            json!({ "chat": chat.id, "before": before }),
        );
    }

    fn render_history(self: &Rc<Self>, older: bool, initial: bool) {
        if self.chat_search.detached() {
            return;
        }
        let adjustment = self.scroll.vadjustment();
        let bottom =
            initial || adjustment.upper() - adjustment.page_size() - adjustment.value() < 60.0;
        let old_upper = adjustment.upper();
        let old_value = adjustment.value();
        let messages = self.messages.borrow();
        self.paint_timeline(&messages, "");
        if initial && messages.is_empty() {
            self.timeline
                .append(&label("Nenhuma mensagem no histórico local.", "preview"));
        }
        let timeline = self.timeline.clone();
        timeline.add_tick_callback(move |_, _| {
            if older {
                adjustment.set_value(old_value + adjustment.upper() - old_upper);
            } else if bottom {
                adjustment.set_value(adjustment.upper() - adjustment.page_size());
            }
            glib::ControlFlow::Break
        });
    }

    fn paint_timeline(self: &Rc<Self>, messages: &[Message], focus: &str) -> Option<gtk::Box> {
        while let Some(row) = self.timeline.first_child() {
            self.timeline.remove(&row);
        }
        let mut focused = None;
        let selected = self.selected.borrow().clone();
        for message in messages {
            let bubble = section(gtk::Orientation::Vertical, 4, "bubble");
            if message.id == focus {
                bubble.add_css_class("search-match");
                focused = Some(bubble.clone());
            }
            bubble.set_halign(if message.from_me {
                gtk::Align::End
            } else {
                gtk::Align::Start
            });
            if message.from_me {
                bubble.add_css_class("mine");
            }
            if !message.from_me && !message.sender_name.is_empty() {
                bubble.append(&label(&message.sender_name, "name"));
            }
            if let Some(quote) = &message.quote {
                let text = if quote.missing {
                    "Mensagem citada indisponível".to_owned()
                } else {
                    let who = if quote.from_me {
                        "Você"
                    } else {
                        "Mensagem citada"
                    };
                    format!(
                        "{who}: {}",
                        message_text(&quote.text, &quote.file_name, quote.kind)
                    )
                };
                let quoted = label(&text, "quote-preview");
                quoted.set_max_width_chars(42);
                quoted.set_ellipsize(gtk::pango::EllipsizeMode::End);
                bubble.append(&quoted);
            }
            let text = if message.deleted {
                "Mensagem apagada"
            } else if message.view_once {
                "Mídia de visualização única"
            } else {
                message_text(&message.text, &message.file_name, message.kind)
            };
            let body = label(text, "");
            body.set_wrap(true);
            body.set_wrap_mode(gtk::pango::WrapMode::WordChar);
            body.set_max_width_chars(55);
            body.set_selectable(true);
            bubble.append(&body);
            let at = display_time(&message.at, "%d/%m %H:%M");
            let state = if message.from_me && !message.deleted {
                match message.status {
                    0 => " · Enviando",
                    1 => " · Enviada",
                    2 => " · Entregue",
                    3 | 4 => " · Lida",
                    5 => " · Falha",
                    6 => " · Envio incerto",
                    _ => "",
                }
            } else {
                ""
            };
            bubble.append(&label(&format!("{at}{state}"), "date"));
            if let Some(chat) = &selected {
                self.append_actions(&bubble, chat, message);
            }
            self.timeline.append(&bubble);
        }
        focused
    }

    fn append_actions(self: &Rc<Self>, bubble: &gtk::Box, chat: &Chat, message: &Message) {
        if message.deleted {
            return;
        }
        let mut counts: Vec<(&str, usize)> = Vec::new();
        for reaction in &message.reactions {
            if let Some((_, count)) = counts
                .iter_mut()
                .find(|(emoji, _)| *emoji == reaction.emoji)
            {
                *count += 1;
            } else {
                counts.push((&reaction.emoji, 1));
            }
        }
        if !counts.is_empty() {
            let summary = counts
                .iter()
                .map(|(emoji, count)| format!("{emoji} {count}"))
                .collect::<Vec<_>>()
                .join("   ");
            let reactions = label(&summary, "preview");
            reactions.set_max_width_chars(40);
            reactions.set_wrap(true);
            bubble.append(&reactions);
        }
        let actions = section(gtk::Orientation::Horizontal, 4, "");
        if chat.interactive() && message.can_reply {
            let reply = button("Responder");
            reply.add_css_class("flat");
            let weak = Rc::downgrade(self);
            let (chat, id) = (chat.id.clone(), message.id.clone());
            let snippet = message_text(&message.text, &message.file_name, message.kind)
                .split_whitespace()
                .collect::<Vec<_>>()
                .join(" ");
            let preview = if message.from_me {
                format!("Respondendo à sua mensagem · {snippet}")
            } else if message.sender_name.is_empty() {
                format!("Respondendo à mensagem · {snippet}")
            } else {
                format!("Respondendo a {} · {snippet}", message.sender_name)
            };
            reply.connect_clicked(move |_| {
                if let Some(ui) = weak.upgrade()
                    && ui.is_selected(&chat)
                    && ui.entry.is_sensitive()
                {
                    ui.quotes
                        .borrow_mut()
                        .insert(chat.clone(), (id.clone(), preview.clone()));
                    ui.update_controls();
                    ui.entry.grab_focus();
                }
            });
            actions.append(&reply);
        }
        if chat.interactive() && message.can_react {
            actions.append(&self.reaction_menu(&chat.id, message));
        }
        if !message.view_once && (1..=5).contains(&message.kind) {
            let save = button("Salvar arquivo");
            save.add_css_class("flat");
            let weak = Rc::downgrade(self);
            let chat = chat.id.clone();
            let message = message.clone();
            save.connect_clicked(move |_| {
                if let Some(ui) = weak.upgrade() {
                    ui.save_attachment(&chat, &message);
                }
            });
            actions.append(&save);
        }
        if actions.first_child().is_some() {
            bubble.append(&actions);
        }
    }

    fn reaction_menu(self: &Rc<Self>, chat: &str, message: &Message) -> gtk::MenuButton {
        let menu = gtk::MenuButton::new();
        menu.set_label("Reagir");
        menu.add_css_class("flat");
        let popover = gtk::Popover::new();
        let options = section(gtk::Orientation::Vertical, 4, "");
        let emoji_row = section(gtk::Orientation::Horizontal, 2, "");
        options.append(&emoji_row);
        let own = message.reactions.iter().find(|item| item.from_me);
        for (emoji, title) in [
            ("👍", "Gostei"),
            ("❤️", "Amei"),
            ("😂", "Risada"),
            ("😮", "Surpresa"),
            ("😢", "Tristeza"),
            ("🙏", "Obrigado"),
            ("", "Remover reação"),
        ] {
            if emoji.is_empty() && own.is_none() {
                continue;
            }
            let choice = button(if emoji.is_empty() { title } else { emoji });
            choice.set_tooltip_text(Some(title));
            if own.is_some_and(|item| item.emoji == emoji) {
                choice.add_css_class("suggested-action");
            }
            let weak = Rc::downgrade(self);
            let (chat, id) = (chat.to_owned(), message.id.clone());
            let popup = popover.downgrade();
            choice.connect_clicked(move |_| {
                if let Some(popup) = popup.upgrade() {
                    popup.popdown();
                }
                if let Some(ui) = weak.upgrade() {
                    ui.react(&chat, &id, emoji);
                }
            });
            if emoji.is_empty() {
                options.append(&choice);
            } else {
                emoji_row.append(&choice);
            }
        }
        popover.set_child(Some(&options));
        menu.set_popover(Some(&popover));
        menu
    }

    fn react(&self, chat: &str, message: &str, emoji: &str) {
        if !self.is_selected(chat) {
            return;
        }
        if !self.online.get() {
            self.show_notice("Conecte-se para reagir à mensagem.");
            return;
        }
        if self.pending.borrow().values().any(|p| {
            matches!(p,
            Reply::React { chat: pending_chat, message: pending_message }
                if pending_chat == chat && pending_message == message)
        }) {
            return;
        }
        self.show_notice("");
        self.request(
            Reply::React {
                chat: chat.to_owned(),
                message: message.to_owned(),
            },
            "react",
            json!({ "chat": chat, "message": message, "emoji": emoji }),
        );
    }

    fn refresh_reactions(&self) {
        let Some(chat) = self.selected.borrow().clone() else {
            return;
        };
        let updates = self.reaction_updates.borrow();
        let pending = self.pending.borrow();
        let next = updates.iter().find(|id| !pending.values().any(|reply|
            matches!(reply, Reply::RefreshMessage { chat: target, message } if target == &chat.id && message == *id)
        )).cloned();
        drop(pending);
        drop(updates);
        if let Some(message) = next {
            self.reaction_updates.borrow_mut().remove(&message);
            self.request(
                Reply::RefreshMessage {
                    chat: chat.id.clone(),
                    message: message.clone(),
                },
                "message",
                json!({ "chat": chat.id, "message": message }),
            );
        }
    }

    fn send_text(&self) {
        if !self.send.is_sensitive() {
            return;
        }
        let Some(chat) = self.selected.borrow().clone() else {
            return;
        };
        let draft = self.entry.text().to_string();
        let quoted = self.quotes.borrow().get(&chat.id).map(|(id, _)| id.clone());
        self.show_notice("");
        self.request(
            Reply::Send {
                chat: chat.id.clone(),
                draft: Some(draft.clone()),
                quoted: quoted.clone(),
            },
            "send",
            json!({ "chat": chat.id, "text": draft.trim(), "quoted": quoted }),
        );
    }

    fn choose_attachment(self: &Rc<Self>) {
        let Some(chat) = self.selected.borrow().clone() else {
            return;
        };
        let dialog = gtk::FileDialog::builder()
            .title("Enviar documento")
            .modal(true)
            .build();
        let weak = Rc::downgrade(self);
        dialog.open(
            Some(&self.window),
            gtk::gio::Cancellable::NONE,
            move |picked| {
                let Some(ui) = weak.upgrade() else {
                    return;
                };
                let Ok(file) = picked else {
                    return;
                };
                let Some(path) = file.path() else {
                    ui.show_notice("Selecione um arquivo local.");
                    return;
                };
                if !ui.is_selected(&chat.id) || !ui.attach.is_sensitive() {
                    return;
                }
                ui.show_notice("");
                let quoted = ui.quotes.borrow().get(&chat.id).map(|(id, _)| id.clone());
                ui.request(
                    Reply::Send {
                        chat: chat.id.clone(),
                        draft: None,
                        quoted: quoted.clone(),
                    },
                    "send_document",
                    json!({ "chat": chat.id, "file": path, "quoted": quoted }),
                );
            },
        );
    }

    fn save_attachment(self: &Rc<Self>, chat: &str, message: &Message) {
        let dialog = gtk::FileDialog::builder()
            .title("Salvar arquivo")
            .modal(true)
            .build();
        let (chat, id) = (chat.to_owned(), message.id.clone());
        if !message.file_name.is_empty()
            && let Some(name) = std::path::Path::new(&message.file_name)
                .file_name()
                .and_then(|name| name.to_str())
        {
            dialog.set_initial_name(Some(name));
        }
        let weak = Rc::downgrade(self);
        dialog.save(
            Some(&self.window),
            gtk::gio::Cancellable::NONE,
            move |picked| {
                let Some(ui) = weak.upgrade() else {
                    return;
                };
                let Ok(file) = picked else {
                    return;
                };
                let Some(path) = file.path() else {
                    ui.show_notice("Escolha um destino local.");
                    return;
                };
                ui.show_notice("");
                ui.request(
                    Reply::Save,
                    "save_media",
                    json!({ "chat": chat, "message": id, "file": path }),
                );
            },
        );
    }
}
