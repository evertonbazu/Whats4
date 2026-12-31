use serde::Deserialize;
use serde_json::{Value, json};
use std::{
    io::{self, BufRead, BufReader, Write},
    os::windows::process::CommandExt,
    process::{Command, Stdio},
    sync::mpsc::{self, Receiver, SyncSender, TrySendError},
    thread,
};

pub const PROTOCOL_VERSION: u64 = 3;

#[derive(Debug, Deserialize)]
pub struct Envelope {
    #[serde(default)]
    pub id: u64,
    #[serde(default)]
    pub event: String,
    #[serde(default)]
    pub data: Value,
    #[serde(default)]
    pub error: String,
}

pub struct Bridge {
    pub received: Receiver<Option<Envelope>>,
    send: SyncSender<Value>,
}

impl Bridge {
    pub fn open(args: &[String], profile: &str) -> io::Result<Self> {
        let backend = std::env::current_exe()?.with_file_name("Whats4.exe");
        let mut command = Command::new(backend);
        command.arg("--ui-bridge").args(args);
        if !profile.is_empty() {
            command.args(["--ui-profile", profile]);
        }
        let mut child = command
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .stderr(Stdio::null())
            .creation_flags(0x08000000) // CREATE_NO_WINDOW
            .spawn()?;
        let mut input = child.stdin.take().expect("piped stdin");
        let output = child.stdout.take().expect("piped stdout");
        let (send, requests) = mpsc::sync_channel::<Value>(32);
        let (events, received) = mpsc::sync_channel(128);
        thread::spawn(move || {
            for request in requests {
                if serde_json::to_writer(&mut input, &request).is_err()
                    || input.write_all(b"\n").is_err()
                    || input.flush().is_err()
                {
                    break;
                }
            }
            drop(input);
            let _ = child.wait();
        });
        thread::spawn(move || {
            for line in BufReader::new(output).lines() {
                let Ok(line) = line else { break };
                let Ok(event) = serde_json::from_str(&line) else {
                    break;
                };
                if events.send(Some(event)).is_err() {
                    return;
                }
            }
            let _ = events.send(None);
        });
        Ok(Self { received, send })
    }

    pub fn request(&self, id: u64, method: &str, mut fields: Value) -> Result<(), &'static str> {
        fields["id"] = json!(id);
        fields["method"] = json!(method);
        self.send.try_send(fields).map_err(|err| match err {
            TrySendError::Full(_) => "A comunicação está ocupada. Tente novamente.",
            TrySendError::Disconnected(_) => "A conexão com o serviço local foi encerrada.",
        })
    }
}

pub fn probe(args: &[String]) -> Result<(), Box<dyn std::error::Error>> {
    if !args.windows(2).any(|pair| pair == ["--fake", "default"]) {
        return Err("A verificação exige --fake default.".into());
    }
    let bridge = Bridge::open(args, "")?;
    let receive = || -> Result<Envelope, Box<dyn std::error::Error>> {
        Ok(bridge
            .received
            .recv_timeout(std::time::Duration::from_secs(20))?
            .ok_or("O serviço encerrou antes da resposta.")?)
    };
    let ready = receive()?;
    if ready.event != "ready" || ready.data != PROTOCOL_VERSION {
        return Err("O serviço iniciou com uma versão de protocolo incompatível.".into());
    }
    let response = |id| -> Result<Value, Box<dyn std::error::Error>> {
        for _ in 0..256 {
            let result = receive()?;
            if result.id == id {
                return if result.error.is_empty() {
                    Ok(result.data)
                } else {
                    Err(result.error.into())
                };
            }
        }
        Err("Resposta do serviço não encontrada.".into())
    };
    bridge.request(1, "login", json!({}))?;
    response(1)?;
    bridge.request(2, "chats", json!({}))?;
    let chats = response(2)?;
    let chat = chats
        .as_array()
        .and_then(|rows| rows.first())
        .and_then(|row| row["ID"].as_str())
        .ok_or("Demonstração sem conversas.")?;
    bridge.request(3, "messages", json!({"chat": chat}))?;
    if !response(3)?.is_array() {
        return Err("Histórico inválido.".into());
    }
    bridge.request(
        4,
        "send",
        json!({"chat": chat, "text": "Verificação da interface Rust"}),
    )?;
    let sent = response(4)?;
    if sent["Text"] != "Verificação da interface Rust" {
        return Err("O envio simulado não retornou a mensagem.".into());
    }
    let target = sent["ID"].as_str().ok_or("Mensagem enviada sem ID.")?;
    bridge.request(
        5,
        "send",
        json!({"chat": chat, "text": "Resposta simulada", "quoted": target}),
    )?;
    let reply = response(5)?;
    if reply["Quote"]["Text"] != sent["Text"] || reply["Text"] != "Resposta simulada" {
        return Err("A resposta não contém a citação esperada.".into());
    }
    for (number, emoji) in [(6, "👍"), (8, "❤️"), (10, "")] {
        bridge.request(
            number,
            "react",
            json!({"chat": chat, "message": target, "emoji": emoji}),
        )?;
        response(number)?;
        bridge.request(
            number + 1,
            "message",
            json!({"chat": chat, "message": target}),
        )?;
        let message = response(number + 1)?;
        if message["ID"] != target {
            return Err("A mensagem atualizada não corresponde à reação.".into());
        }
        let mine = message["Reactions"]
            .as_array()
            .and_then(|items| items.iter().find(|item| item["FromMe"] == true))
            .and_then(|item| item["Emoji"].as_str())
            .unwrap_or_default();
        if mine != emoji {
            return Err("A reação simulada não foi atualizada no histórico.".into());
        }
    }
    bridge.request(
        12,
        "search_messages",
        json!({"chat": chat, "text": "VERIFICAÇÃO"}),
    )?;
    let hits = response(12)?;
    let hit = hits
        .as_array()
        .and_then(|rows| rows.iter().find(|row| row["ID"] == target))
        .ok_or("A busca não encontrou a mensagem enviada.")?;
    if !hit["Snippet"]
        .as_str()
        .is_some_and(|snippet| snippet.contains("Verificação"))
    {
        return Err("A busca não retornou o trecho esperado.".into());
    }
    bridge.request(
        13,
        "message_context",
        json!({"chat": chat, "message": target}),
    )?;
    let context = response(13)?;
    if !context.as_array().is_some_and(|rows| {
        rows.windows(2)
            .any(|pair| pair[0]["ID"] == target && pair[1]["ID"] == reply["ID"])
    }) {
        return Err("O contexto não contém a mensagem e sua resposta.".into());
    }
    bridge.request(
        14,
        "search_messages",
        json!({"chat": chat, "text": "qz98765fixturesemresultado"}),
    )?;
    if response(14)? != json!([]) {
        return Err("Uma busca sem correspondência retornou resultados.".into());
    }
    Ok(())
}
