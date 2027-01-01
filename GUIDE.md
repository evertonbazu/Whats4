# Guia do Whats4 para Windows

## Instalação e dados locais

O instalador `Whats4-Setup-x64.exe` cria uma instalação por usuário, com atalho no Menu Iniciar e entrada em **Configurações → Aplicativos**. O pacote `Whats4-Windows-x64.zip` é portátil. Extraia todos os arquivos e execute `bin/Whats4.exe`. As pastas `bin`, `lib`, `libexec` e `share` precisam ficar juntas.

O Whats4 guarda a sessão, as conversas e as configurações em `%APPDATA%\whats4`. O cache de mídias fica em `%LOCALAPPDATA%\whats4`. O desinstalador pergunta se deve excluir dados locais. Em modo silencioso, ele preserva esses dados.

Use **Contas** na barra lateral ou na tela de pareamento para abrir o seletor de perfis. A **Conta principal** usa a sessão existente. Cada conta adicional guarda sua sessão, seu histórico e suas configurações em uma pasta própria dentro de `%APPDATA%\whats4\profiles`, com cache separado em `%LOCALAPPDATA%\whats4\profiles`. Os perfis já criados continuam disponíveis no seletor. Para desvincular uma conta, use o menu da janela correspondente. As notificações nativas do Windows com resposta rápida ficam na conta principal.

<a name="building-from-source"></a>

## Compilar a partir do código-fonte

Instale a versão Windows do Go indicada em `go.mod` e o MSYS2. Na raiz do repositório, abra o shell **UCRT64** do MSYS2.

```bash
export PATH="$PATH:/c/Program Files/Go/bin"
pacman -S --needed mingw-w64-ucrt-x86_64-{gcc,pkgconf,gtk4,gobject-introspection,libjpeg-turbo,adwaita-icon-theme,gst-plugins-good,gst-libav,ffmpeg}
./scripts/build.sh
./build/bin/Whats4/bin/Whats4.exe --fake default
```

O script monta o pacote portátil em `build/bin/Whats4/`. A primeira compilação do GTK pode levar vários minutos.

Para gerar o instalador, instale o NSIS e execute o script no PowerShell.

```powershell
winget install NSIS.NSIS
.\scripts\build-installer.ps1
```

O resultado fica em `build/bin/Whats4-Setup-x64.exe`. Veja os detalhes em [Pacotes para Windows](packaging/windows/README.md).

<a name="demo-chats-and-screenshots"></a>

## Demonstração

Execute no PowerShell a partir da pasta do pacote portátil.

```powershell
.\bin\Whats4.exe --fake default
.\bin\Whats4.exe --fake live
.\bin\Whats4.exe --fake m3 --theme dark --screenshot conversa.png --size 1280x800
```

Os cenários `m3`, `m4`, `m5` e `m6` apresentam conversas em grupo, mídias, comunidades, canais, status e chamadas. Os cenários usam dados fictícios.

## Conversas, chamadas e notificações

No campo de mensagem, digite `/` para localizar as respostas rápidas já salvas e sincronizadas na conta WhatsApp ativa. Escolha uma para inseri-la no rascunho; revise e envie quando estiver pronta. Cada janela usa as respostas da própria conta.

- Na lista de conversas, você pode fixar, arquivar e silenciar conversas. Use o menu de uma mensagem para responder, encaminhar, reagir ou favoritar.
- Em **Nova conversa**, você pode iniciar uma conversa com um contato ou número, criar um grupo ou entrar por um link.
- Na aba **Chamadas**, inicie ou retorne chamadas de voz e vídeo. Durante a chamada, escolha o microfone, o alto-falante e a câmera.
- A reprodução de mídias usa GTK e GStreamer. Voz e vídeo dependem dos dispositivos e dos codecs disponíveis. Para escolher outra câmera DirectShow, defina a variável `WHATS4_CAMERA_DEVICE`.
- As notificações aparecem na área de notificações do Windows. Use o ícone da bandeja para mostrar ou ocultar a janela e encerrar o aplicativo.

## Idioma e preferências

Abra **Settings → General → Language**, escolha **Português (Brasil)** e reinicie o aplicativo. Em **Configurações**, você também pode ajustar a fonte, o tema, as notificações e o comportamento ao fechar a janela.

As preferências ficam em `%APPDATA%\whats4\app_settings.json`. Para testar um renderizador diferente, defina `GSK_RENDERER` antes de abrir o aplicativo.
