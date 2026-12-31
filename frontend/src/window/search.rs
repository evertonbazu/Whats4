use super::{Message, Reply, Ui, button, display_time, label, section};
use gtk::{gdk, glib, prelude::*};
use serde::Deserialize;
use serde_json::{Value, json};
use std::{
    cell::{Cell, RefCell},
    rc::Rc,
};

#[derive(Deserialize)]
#[serde(rename_all = "PascalCase")]
struct Hit {
    #[serde(rename = "ID")]
    id: String,
    snippet: String,
    sender_name: String,
    at: String,
    from_me: bool,
}

struct Context {
    anchor: String,
    messages: Vec<Message>,
}

pub(super) struct ChatSearch {
    pub(super) open: gtk::Button,
    pub(super) panel: gtk::Box,
    pub(super) latest: gtk::Button,
    field: gtk::Entry,
    submit: gtk::Button,
    close: gtk::Button,
    status: gtk::Label,
    results: gtk::ListBox,
    scroll: gtk::ScrolledWindow,
    generation: Cell<u64>,
    context_generation: Cell<u64>,
    context: RefCell<Option<Context>>,
}

impl ChatSearch {
    pub(super) fn new() -> Self {
        use gtk::Orientation::{Horizontal, Vertical};
        let open = button("Buscar mensagens");
        open.set_tooltip_text(Some("Buscar nesta conversa (Ctrl+F)"));
        let latest = button("Voltar às mensagens recentes");
        latest.set_halign(gtk::Align::Start);
        latest.add_css_class("flat");
        latest.set_visible(false);

        let panel = section(Vertical, 6, "chat-search");
        panel.set_visible(false);
        let form = section(Horizontal, 5, "");
        let field = gtk::Entry::new();
        field.set_placeholder_text(Some("Buscar nesta conversa"));
        field.set_max_length(256);
        field.set_hexpand(true);
        form.append(&field);
        let submit = button("Buscar");
        submit.set_sensitive(false);
        form.append(&submit);
        let close = button("Fechar busca");
        form.append(&close);
        panel.append(&form);

        let status = label("", "preview");
        status.set_visible(false);
        panel.append(&status);
        let results = gtk::ListBox::new();
        let scroll = gtk::ScrolledWindow::builder()
            .hscrollbar_policy(gtk::PolicyType::Never)
            .propagate_natural_height(true)
            .max_content_height(184)
            .child(&results)
            .build();
        scroll.set_visible(false);
        panel.append(&scroll);
        Self {
            open,
            panel,
            latest,
            field,
            submit,
            close,
            status,
            results,
            scroll,
            generation: Cell::new(0),
            context_generation: Cell::new(0),
            context: RefCell::default(),
        }
    }

    fn clear_results(&self) {
        while let Some(row) = self.results.first_child() {
            self.results.remove(&row);
        }
        self.scroll.set_visible(false);
        self.set_status("");
    }

    fn set_status(&self, text: &str) {
        self.status.set_text(text);
        self.status.set_visible(!text.is_empty());
    }

    fn close(&self) {
        self.generation.set(self.generation.get() + 1);
        self.context_generation
            .set(self.context_generation.get() + 1);
        self.panel.set_visible(false);
        self.field.set_text("");
        self.clear_results();
    }

    pub(super) fn reset(&self) {
        self.close();
        self.latest.set_visible(false);
        self.context.borrow_mut().take();
    }

    pub(super) fn detached(&self) -> bool {
        self.context.borrow().is_some()
    }

    pub(super) fn contains(&self, id: &str) -> bool {
        self.context
            .borrow()
            .as_ref()
            .is_some_and(|context| context.messages.iter().any(|message| message.id == id))
    }

    pub(super) fn replace_message(&self, updated: Message) -> bool {
        let mut context = self.context.borrow_mut();
        let Some(row) = context
            .as_mut()
            .and_then(|context| context.messages.iter_mut().find(|row| row.id == updated.id))
        else {
            return false;
        };
        *row = updated;
        true
    }
}

impl Ui {
    pub(super) fn connect_chat_search(self: &Rc<Self>) {
        let search = &self.chat_search;
        let weak = Rc::downgrade(self);
        search.open.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.open_chat_search();
            }
        });
        let weak = Rc::downgrade(self);
        search.close.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.chat_search.close();
                ui.chat_search.open.grab_focus();
            }
        });
        let weak = Rc::downgrade(self);
        search.latest.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.show_latest();
            }
        });
        let weak = Rc::downgrade(self);
        search.field.connect_changed(move |field| {
            if let Some(ui) = weak.upgrade() {
                let search = &ui.chat_search;
                search.generation.set(search.generation.get() + 1);
                search
                    .context_generation
                    .set(search.context_generation.get() + 1);
                search.clear_results();
                search.submit.set_sensitive(!field.text().trim().is_empty());
            }
        });
        let weak = Rc::downgrade(self);
        search.field.connect_activate(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.submit_search();
            }
        });
        let weak = Rc::downgrade(self);
        search.submit.connect_clicked(move |_| {
            if let Some(ui) = weak.upgrade() {
                ui.submit_search();
            }
        });

        let keys = gtk::EventControllerKey::new();
        keys.set_propagation_phase(gtk::PropagationPhase::Capture);
        let weak = Rc::downgrade(self);
        keys.connect_key_pressed(move |_, key, _, state| {
            let Some(ui) = weak.upgrade() else {
                return glib::Propagation::Proceed;
            };
            if key == gdk::Key::f
                && state.contains(gdk::ModifierType::CONTROL_MASK)
                && ui.chat_search.open.is_sensitive()
            {
                ui.open_chat_search();
                return glib::Propagation::Stop;
            }
            if key == gdk::Key::Escape && ui.chat_search.panel.is_visible() {
                ui.chat_search.close();
                ui.chat_search.open.grab_focus();
                return glib::Propagation::Stop;
            }
            glib::Propagation::Proceed
        });
        self.window.add_controller(keys);
    }

    fn open_chat_search(&self) {
        if self.selected.borrow().is_some() {
            self.chat_search.panel.set_visible(true);
            self.chat_search.field.grab_focus();
        }
    }

    fn submit_search(&self) {
        let search = &self.chat_search;
        if !search.submit.is_sensitive() || !search.panel.is_visible() {
            return;
        }
        let Some(chat) = self.selected.borrow().clone() else {
            return;
        };
        let term = search.field.text();
        let generation = search.generation.get() + 1;
        search.generation.set(generation);
        search
            .context_generation
            .set(search.context_generation.get() + 1);
        search.clear_results();
        search.set_status("Buscando no histórico local…");
        if self.request(
            Reply::Search {
                chat: chat.id.clone(),
                generation,
            },
            "search_messages",
            json!({ "chat": chat.id, "text": term.trim() }),
        ) {
            search.submit.set_sensitive(false);
        } else {
            search.set_status("Não foi possível iniciar a busca.");
        }
    }

    pub(super) fn show_search_results(
        self: &Rc<Self>,
        chat: &str,
        generation: u64,
        data: Value,
        error: &str,
    ) {
        let search = &self.chat_search;
        if !self.is_selected(chat)
            || generation != search.generation.get()
            || !search.panel.is_visible()
        {
            return;
        }
        search.submit.set_sensitive(true);
        let Ok(hits) = serde_json::from_value::<Vec<Hit>>(data) else {
            search.set_status("Não foi possível buscar no histórico local.");
            return;
        };
        if !error.is_empty() {
            search.set_status("Não foi possível buscar no histórico local.");
            return;
        }
        match hits.len() {
            0 => search.set_status("Nenhuma mensagem encontrada no histórico local."),
            1 => search.set_status("1 mensagem encontrada"),
            100 => search.set_status("100 resultados mais recentes"),
            count => search.set_status(&format!("{count} mensagens encontradas")),
        }
        search.scroll.set_visible(!hits.is_empty());
        for hit in hits {
            let row = gtk::ListBoxRow::new();
            row.add_css_class("search-result");
            let text = section(gtk::Orientation::Vertical, 3, "");
            let sender = if hit.from_me {
                "Você"
            } else {
                &hit.sender_name
            };
            let when = display_time(&hit.at, "%d/%m/%Y %H:%M");
            let header = if sender.is_empty() {
                when
            } else {
                format!("{sender} · {when}")
            };
            text.append(&label(&header, "preview"));
            let snippet = label(&hit.snippet, "");
            snippet.set_wrap(true);
            snippet.set_wrap_mode(gtk::pango::WrapMode::WordChar);
            snippet.set_max_width_chars(65);
            snippet.set_lines(3);
            snippet.set_ellipsize(gtk::pango::EllipsizeMode::End);
            text.append(&snippet);
            row.set_child(Some(&text));
            let weak = Rc::downgrade(self);
            let chat = chat.to_owned();
            row.connect_activate(move |_| {
                if let Some(ui) = weak.upgrade() {
                    ui.open_result(&chat, &hit.id);
                }
            });
            search.results.append(&row);
        }
    }

    fn open_result(&self, chat: &str, target: &str) {
        if !self.is_selected(chat) {
            return;
        }
        let generation = self.chat_search.context_generation.get() + 1;
        self.chat_search.context_generation.set(generation);
        self.show_notice("");
        self.request(
            Reply::Context {
                chat: chat.to_owned(),
                target: target.to_owned(),
                generation,
            },
            "message_context",
            json!({ "chat": chat, "message": target }),
        );
    }

    pub(super) fn show_message_context(
        self: &Rc<Self>,
        chat: &str,
        target: String,
        generation: u64,
        data: Value,
        error: &str,
    ) {
        let search = &self.chat_search;
        if !self.is_selected(chat) || generation != search.context_generation.get() {
            return;
        }
        if let Ok(messages) = serde_json::from_value::<Vec<Message>>(data)
            && error.is_empty()
            && messages.iter().any(|row| row.id == target)
        {
            search.context.replace(Some(Context {
                anchor: target,
                messages,
            }));
            search.latest.set_visible(true);
            self.render_context(true);
            self.update_controls();
        } else {
            self.show_notice("Não foi possível abrir a mensagem no histórico local.");
        }
    }

    fn show_latest(self: &Rc<Self>) {
        let search = &self.chat_search;
        search
            .context_generation
            .set(search.context_generation.get() + 1);
        search.context.borrow_mut().take();
        search.latest.set_visible(false);
        self.render_history(false, true);
        self.history_dirty.set(true);
        self.update_controls();
        self.chat_search.open.grab_focus();
    }

    pub(super) fn context_messages_changed(self: &Rc<Self>, ids: &[Value], removed: bool) {
        let ids: Vec<_> = ids.iter().filter_map(Value::as_str).collect();
        if removed {
            self.messages
                .borrow_mut()
                .retain(|row| !ids.contains(&row.id.as_str()));
            let mut context = self.chat_search.context.borrow_mut();
            if let Some(window) = context.as_mut() {
                window
                    .messages
                    .retain(|row| !ids.contains(&row.id.as_str()));
            }
            let empty = context
                .as_ref()
                .is_some_and(|window| window.messages.is_empty());
            drop(context);
            if empty {
                self.show_latest();
            } else {
                self.render_context(false);
            }
        } else {
            self.reaction_updates.borrow_mut().extend(
                ids.into_iter()
                    .filter(|id| self.chat_search.contains(id))
                    .map(str::to_owned),
            );
        }
    }

    pub(super) fn render_context(self: &Rc<Self>, jump: bool) {
        let context = self.chat_search.context.borrow();
        let Some(context) = context.as_ref() else {
            return;
        };
        let adjustment = self.scroll.vadjustment();
        let previous = adjustment.value();
        let target = self.paint_timeline(&context.messages, &context.anchor);
        let timeline = self.timeline.clone();
        // Wait for the new rows to get their allocations before scrolling.
        let frames = Cell::new(0);
        self.timeline.add_tick_callback(move |_, _| {
            if !jump {
                adjustment.set_value(previous);
                return glib::ControlFlow::Break;
            }
            frames.set(frames.get() + 1);
            if let Some(target) = &target {
                if target.parent().is_none() {
                    return glib::ControlFlow::Break;
                }
                if target.height() > 0
                    && let Some(bounds) = target.compute_bounds(&timeline)
                {
                    adjustment.set_value(
                        f64::from(bounds.y() + bounds.height() / 2.0)
                            - adjustment.page_size() / 2.0,
                    );
                    return glib::ControlFlow::Break;
                }
            }
            if frames.get() < 8 {
                glib::ControlFlow::Continue
            } else {
                glib::ControlFlow::Break
            }
        });
    }
}
