# Guia do Whats4Linux

[De volta ao README](README.md) · [Download](#download-a-desktop-build) · [Compilação](#building-from-source) · [Modo de demonstração](#demo-chats-and-screenshots) · [Integração com o Linux](#linux-desktop-integration) · [Recursos de conversas](#chat-features) · [Configurações](#settings) · [Renderização e memória](#rendering-and-memory) · [Desenvolvimento](#development-and-verification) · [Lançamentos](#running-builds-and-releases)

<a name="download-a-desktop-build"></a>

## Baixar o aplicativo

A [compilação diária](https://github.com/lugvitc/whats4linux/releases/tag/nightly) começa às **02:00 UTC**. Os pacotes são publicados depois que as verificações de Linux e Windows passam. Os [lançamentos com versão](https://github.com/lugvitc/whats4linux/releases) seguem as mesmas etapas de empacotamento. Cada versão inclui o arquivo `SHA256SUMS`.

- **Linux x86-64.** Baixe `Whats4Linux-Linux-x86_64.AppImage`. Dê permissão de execução com `chmod +x Whats4Linux-Linux-x86_64.AppImage` e execute `./Whats4Linux-Linux-x86_64.AppImage`. Se o FUSE estiver indisponível, use `APPIMAGE_EXTRACT_AND_RUN=1 ./Whats4Linux-Linux-x86_64.AppImage`. O pacote inclui GTK, o utilitário da bandeja, FFmpeg, plugins do GStreamer, fontes, ícones, carregador dinâmico e bibliotecas. A compilação usa a arquitetura x86-64 básica e é testada no ambiente de usuário do Ubuntu 20.04 com tela virtual. É necessário um kernel Linux compatível, uma sessão gráfica e drivers de áudio e vídeo funcionando.
- **Pacotes nativos para Linux.** As versões também incluem um `.deb` para Debian, um `.rpm` para Fedora e um `.pkg.tar.zst` para Arch, todos para x86-64. No Fedora, o FFmpeg exige o RPM Fusion Free. As compilações diárias usam versões de pacote como `0nightly.2026.12.29-1`, de modo que uma versão estável possa ser instalada como atualização. `whats4linux version` exibe o identificador datado da compilação.
- **Windows x64.** Use `Whats4Linux-Setup-x64.exe` para uma instalação por usuário com atalho no Menu Iniciar e desinstalador em **Configurações → Aplicativos**. Para usar a versão portátil, extraia `Whats4Linux-Windows-x64.zip` e execute `bin/Whats4Linux.exe`. Mantenha as pastas `bin`, `lib`, `libexec` e `share` juntas. O executável encontra o GTK em caminhos relativos a `bin`. O pacote inclui GTK e FFmpeg. Os executáveis são distribuídos sem assinatura. No Windows 11 ARM64, a versão x64 roda por emulação.
- **macOS na Apple Silicon** — Em breve.

Conecte o celular pelo código QR. No Windows, os bancos de dados de configuração e das conversas ficam em `%APPDATA%\whats4linux`. Clique no ícone da bandeja para restaurar a janela ou clique com o botão direito para mostrar, ocultar ou sair. Habilite **Configurações → Geral → Minimizar para a bandeja do sistema** para manter o aplicativo em execução ao fechar a janela. O Linux oferece inicialização automática e usa um utilitário separado para a bandeja. A reprodução depende dos codecs disponíveis no GTK. Mensagens de voz exigem FFmpeg com libopus. GIFs animados exigem FFmpeg com libx264 ou libopenh264. Sem essas bibliotecas, o GIF é enviado como imagem. Permita o acesso ao microfone para gravações e chamadas.

<a name="building-from-source"></a>

## Compilar a partir do código-fonte

<a name="building-on-windows"></a>

### Compilar no Windows

Instale o Go para Windows (a versão mínima está em `go.mod`) e o MSYS2. Abra o shell **UCRT64** do MSYS2 na raiz do repositório e execute os comandos a seguir.

```bash
export PATH="$PATH:/c/Program Files/Go/bin"
pacman -S --needed mingw-w64-ucrt-x86_64-{gcc,pkgconf,gtk4,gobject-introspection,libjpeg-turbo,adwaita-icon-theme,gst-plugins-good,gst-libav,ffmpeg}
./scripts/build.sh
./build/bin/Whats4Linux/bin/Whats4Linux.exe --fake default
```

Para gerar também o instalador, instale o NSIS com `choco install nsis` ou `winget install NSIS.NSIS`. Depois, execute o script no PowerShell.

```powershell
./scripts/build-installer.ps1
```

O resultado é `build/bin/Whats4Linux-Setup-x64.exe`. Veja os detalhes em [`packaging/windows/README.md`](packaging/windows/README.md).

<a name="building-on-macos"></a>

### Compilar no macOS

**A versão para macOS está prevista para breve.** A compilação automática para macOS está pausada. Desenvolvedores podem compilar localmente em máquinas Apple Silicon.

A partir da raiz do repositório, com o Xcode Command Line Tools instalado, execute

```bash
brew install go pkgconf gtk4 gobject-introspection jpeg-turbo adwaita-icon-theme ffmpeg
./scripts/build.sh
open build/bin/Whats4Linux.app
```

A compilação gera um ZIP ao lado do aplicativo com assinatura ad hoc. O executável usa as bibliotecas instaladas pelo Homebrew. Os bancos de dados de configuração e de conversas ficam em `~/Library/Application Support/whats4linux`. Use `./scripts/run.sh --fake default` para compilar e abrir conversas de demonstração sem uma conta.

<a name="building-on-linux"></a>

### Compilar no Linux

Para reproduzir o AppImage, use um container amd64 limpo Debian forky com Go instalado. Execute `./scripts/install-linux-deps.sh` como raiz dentro do container, em seguida, `./scripts/build-appimage.sh` do checkout. O resultado é `build/bin/Whats4Linux-Linux-x86_64.AppImage`.

Para uma compilação nativa, instale Go, `pkg-config` e os pacotes de desenvolvimento para **GTK 4.22 ou** mais recentes e **libjpeg**. O ajudante de bandeja também precisa de GTK 3 e Ayatana AppIndicator.

| Distribuição | Aplicativo | Assistente de bandejas |
| --- | --- | --- |
| Debian / Ubuntu | `libgtk-4-dev libjpeg-dev` | `libgtk-3-dev libayatana-appindicator3-dev` |
| Fedora | `gtk4-devel libjpeg-turbo-devel` | `gtk3-devel libayatana-appindicator-gtk3-devel` |
| Arch | `gtk4 libjpeg-turbo` | `gtk3 libayatana-appindicator` |

Verifique sua versão GTK com `pkg-config --modversion gtk4`. Em distribuições com um GTK mais antigo, incluindo Ubuntu 24.04 e Debian 13, use o AppImage.

O aplicativo usa a escala DCT da libjpeg para decodificar as fotos no tamanho do display. As chamadas de vídeo precisam do FFmpeg no `PATH`; as chamadas de voz não. Para as miniaturas de vídeo de saída e as prévias de imagens não- JPEG muito grandes, o FFmpeg precisa do protocolo `fd`. Você ainda pode enviar esses arquivos sem o FFmpeg.

A primeira compilação inclui os bindings do gotk4 e pode levar vários minutos.

```bash
git clone https://github.com/evertonbazu/whats4linux.git
cd whats4linux
./scripts/build.sh          # build/bin/whats4linux and the tray helper
./build/bin/whats4linux
```

Para construir apenas o aplicativo, execute `go build -o whats4linux .`. O ícone da bandeja Linux requer o ajudante `whats4linux_tray` ao lado do binário.

<a name="first-launch-and-data-migration"></a>

### Primeira execução e migração de dados

No WhatsApp do celular, abra **Aparelhos conectados → Conectar um aparelho** e escaneie o código QR exibido no computador. Abrir uma segunda instância traz a janela existente para a frente. Para encerrar o aplicativo, use o menu acima da lista de conversas. Os logs vão para stderr. Para obter mais detalhes, defina `LOG_LEVEL=DEBUG` ou configure `"debug": true` em `settings.json`.

Os dados ficam em `$XDG_CONFIG_HOME/whats4linux/` (`session.db`, `data.db`, `app_settings.json`, `settings.json`, `custom.css`) e o cache em `$XDG_CACHE_HOME/whats4linux/`. Na primeira execução, esta versão remove `messages.db`, `session.wa` e `app.db` do aplicativo antigo, os arquivos `-wal` e `-shm` associados, o índice de imagens `idxdb`, os caches do WebKit e as imagens em cache que o banco de dados novo não referencia. A migração preserva os arquivos de configuração.

<a name="demo-chats-and-screenshots"></a>

## Conversas de demonstração e capturas de tela

Execute estes exemplos a partir do diretório contendo o binário. Substitua `./whats4linux` pelo caminho para o seu executável ou AppImage.

```bash
./whats4linux --theme dark                 # system | light | dark
./whats4linux --fake default               # demo data, no account needed
./whats4linux --fake live                  # demo data with typing, edits, history sync
./whats4linux --fake default --screenshot out.png --size 1280x800 \
    --select alice@s.whatsapp.net          # render one frame to a PNG
./whats4linux --help
```

Escolha um cenário com `--fake`. Adicione `--screenshot` para salvar um PNG e `--show` para abrir uma visão particular antes da captura.

| Cenário | O que abre |
| --- | --- |
| `default`, `empty`, `huge` | Exemplo de chats, uma conta vazia ou uma conversa de 5.000 mensagens |
| `login`, `login-timeout`, `offline` | Estado de login e conexão |
| `live` | Uma simulação com digitação, edições e sincronização de histórico |
| `m3` | Conversas em grupo com respostas, menções e reações |
| `m4` | Fotos, vídeos, notas de voz e documentos |
| `m5` | Grupos, comunidades, canais e status |
| `m6`, `m6-call`, `m6-video-call` | Pesquisas, cartões de contato, configurações e uma chamada de teste. Os outros dois começam com uma chamada de voz ou vídeo. |
| `m6-group-call`, `m6-group-video-call` | O mesmo com uma chamada de grupo recebida |
| `m6-voice-chat` | O mesmo com um convite para um conversa por voz |

<a name="refresh-the-readme-screenshots"></a>

### Atualizar as capturas de tela do README

Para regenerar os destaques e o [catálogo de capturas de tela](README.md#screenshot-catalogue), execute estes comandos a partir da raiz do repositório no Linux com uma tela gráfica.

```bash
./scripts/build.sh
./scripts/readme-screenshots.sh
```

O script usa os cenários de demonstração e testes de captura de tela GTK. Ele substitui os PNGs no `.github/screenshots/` apenas depois de cada captura ter sucesso. Revise as imagens antes de commitá-las. Para usar uma tela virtual com Xvfb e D-Bus, execute

```bash
GDK_BACKEND=x11 dbus-run-session -- xvfb-run -a -s "-screen 0 1920x1200x24" ./scripts/readme-screenshots.sh
```

<a name="capture-a-single-view"></a>

### Capturar uma tela específica

Cada linha `capture_demo` em [script de capturas](scripts/readme-screenshots.sh) lista o nome do arquivo, cenário, tema, tamanho da janela e argumentos opcionais para uma captura. Por exemplo, para reproduzir a imagem principal da raiz do repositório, execute

```bash
./build/bin/whats4linux --fake m3 --theme dark --select 120363025550030001@g.us \
  --size 1280x810 --screenshot group-chat.png
```

Para capturar o seletor de emojis, execute o teste de captura de tela do GTK e use o arquivo `m3-emoji-search-light.png` gerado.

```bash
W4L_SHOTS_DIR="$(mktemp -d)" go test ./internal/ui/gtk/ -run '^TestEmojiShots$' -count=1 -v
```

O cenário `m5` inclui também as telas `m5-info-group`, `m5-info-channel` e `m5-status-list`. O cenário `m6` inclui as telas `poll-dialog`, `poll-votes`, `contact-share`, `call-devices`, `call-active`, `settings`, `settings-general`, `settings-account`, `settings-security`, `settings-privacy`, `settings-chats`, `settings-notifications`, `settings-shortcuts`, `settings-help`, `settings-logout`, `settings-advanced`, `settings-colors`, `settings-search` e `settings-zoom-130`.

```bash
./whats4linux --fake m6 --theme dark --show poll-votes --screenshot votes.png
./whats4linux --fake m6-call --show call-devices --screenshot devices.png
```

<a name="linux-desktop-integration"></a>

## Integração com o Linux

O Plasma e outros ambientes Wayland associam a janela ao arquivo `net.lugvitc.whats4linux.desktop`. Na primeira execução, o AppImage e as compilações independentes para Linux instalam um iniciador em `$XDG_DATA_HOME/applications` e um ícone em `$XDG_DATA_HOME/icons/hicolor/512x512/apps`. Se `XDG_DATA_HOME` estiver indefinido ou contiver um caminho relativo, a pasta usada será `~/.local/share`.

Ao mover o executável, o iniciador é atualizado na próxima abertura. Iniciadores personalizados, ícones editados e caches do ambiente gráfico são preservados. Pacotes nativos incluem o próprio iniciador. Compilações temporárias, sessões de demonstração e capturas de tela pulam a instalação. Defina `WHATS4LINUX_NO_DESKTOP_INTEGRATION=1` para desabilitar a instalação e as atualizações automáticas.

<a name="notifications"></a>

### Notificações

Ao receber uma mensagem, o aplicativo mostra uma notificação na área de trabalho via GNotification. São exceções conversas silenciadas ou arquivadas, mensagens enviadas por você em outro dispositivo, sincronização do histórico, a janela em foco na própria conversa e notificações desabilitadas no menu da bandeja. Clique na notificação para abrir a conversa.

As notificações funcionam mesmo sem um arquivo `.desktop` instalado. Se `net.lugvitc.whats4linux.desktop` estiver ausente, o GLib usa seu backend `freedesktop` para se comunicar diretamente com `org.freedesktop.Notifications`. Defina `GNOTIFICATION_BACKEND` como `gtk`, `portal` ou `freedesktop` para escolher o backend.

<a name="chat-features"></a>

## Recursos de conversas

- **Organize suas conversas.** Fixe, arquive ou silencie uma conversa por oito horas, uma semana ou por tempo indeterminado. Role para cima para carregar mensagens anteriores. Quando o histórico local acaba, o aplicativo solicita mais mensagens ao celular conectado.
- **Acompanhe a conversa.** Use menções, formatação, links, enquetes e reações. Veja quem está digitando, as edições, as exclusões e as confirmações de leitura. O aviso **Conectando…** aparece quando a conexão é perdida.
- **Gerencie um grupo.** Abra os dados da conversa para pesquisar membros, ver admins, configurar mensagens temporárias ou sair do grupo. Admins podem apagar para todos mensagens de outros membros. Nos dados do contato, você pode bloquear ou desbloquear uma pessoa.
- **Descubra canais.** Abra **Canais** para pesquisar os canais que você segue. Use **Explorar canais** para navegar por região e categoria ou pesquisar no diretório público. Abra um resultado para ver as publicações. Use **Seguir** para adicioná-lo à lista ou o menu do canal para deixar de seguir. Para criar seu canal, escolha **+ → Criar canal**.
- **Acompanhe os canais.** Clique no nome de um canal para ver a contagem completa de seguidores. Use o sino para silenciar um canal. Em **Selecionar atualizações**, você pode favoritar, encaminhar ou baixar as publicações selecionadas.
- **Gerencie seu canal.** Abra os dados do canal para mudar o nome, a foto ou a descrição. Nas configurações do canal, escolha as reações disponíveis para os seguidores. Compartilhe o link do canal por link, código QR ou seleção de contatos. **Adicionar ao status** abre um rascunho para revisão.
- **Veja as atualizações de status.** Abra **Status** para ver textos, fotos e vídeos. Atualizações vistas ficam cinza depois que você reinicia o aplicativo. As confirmações de visualização seguem a configuração de confirmações de leitura.

<a name="forward-several-messages"></a>

### Encaminhar várias mensagens

Escolha **Encaminhar** em uma mensagem ou **Selecionar mensagens** no menu da conversa. Você também pode arrastar verticalmente no espaço ao lado de uma mensagem ou pressionar **Ctrl** (**⌘** no macOS) enquanto clica em uma mensagem.

Clique para selecionar mensagens individuais. Arraste entre as linhas ou use **Shift + clique** para selecionar um intervalo. Arraste a partir de uma linha marcada para desfazer a seleção do intervalo. Na barra inferior, você também pode favoritar, baixar ou apagar as mensagens selecionadas.

Clique na seta **Encaminhar** e pesquise pelo nome ou número de telefone. Clique ou arraste para escolher os destinatários e confira a lista antes de pressionar **Enviar**. Você pode encaminhar para até cinco conversas. Se houver uma mensagem encaminhada muitas vezes, escolha apenas uma. Pressione **Esc** para fechar o seletor mantendo a seleção. Pressione **Esc** novamente para voltar à conversa.

<a name="work-with-a-conversation"></a>

### Gerenciar uma conversa

Abra o menu **…** para silenciar notificações por um período, mudar a cor da conversa, adicioná-la aos favoritos ou atualizar uma lista personalizada sincronizada. As cores e os ajustes locais de favoritos ficam neste dispositivo. **Fechar conversa** preserva o rascunho. Em grupos, **Adicionar membro** verifica as suas permissões antes de abrir a lista de contatos.

**Exportar conversa** grava o histórico local disponível em um arquivo de texto, sem mídias. **Limpar a conversa** pede confirmação e oferece a opção de preservar mensagens favoritas. A limpeza remove o histórico local e os anexos em cache deste dispositivo. O cliente de computador não oferece bloqueio de conversas nem bloqueio do aplicativo.

Abra o perfil de uma pessoa pelo grupo para enviar uma mensagem direta ou iniciar uma chamada de voz ou vídeo nas versões compatíveis.

<a name="message-an-unsaved-number"></a>

### Enviar mensagem para um número que não está nos contatos

Abra **Nova conversa** e selecione o teclado no canto superior direito. Digite o número de telefone, incluindo o código do país para números internacionais, e escolha **Iniciar conversa**. Você também pode colar um número na pesquisa e escolher **Conversar com este número**. Abrir a conversa não salva o contato nem envia mensagem.

Nas conversas individuais, o cabeçalho mostra **online** ou **visto por último** quando o WhatsApp disponibiliza essa informação. Indicadores de digitação e gravação têm prioridade. Os dados do contato mostram os grupos em comum com base na última sincronização de membros.

<a name="create-and-manage-a-group"></a>

### Criar e gerenciar um grupo

Escolha **Nova conversa → Novo grupo** ou use **Novo grupo** no menu da lista de conversas. Selecione os membros, escolha **Avançar**, digite um nome e, se quiser, escolha uma foto. Confira **Permissões do grupo** antes de selecionar **Criar grupo**.

Clique no título da conversa para abrir os dados do grupo. Quando houver permissão, use os botões de edição para alterar o nome ou a descrição e o botão da foto para trocar ou remover a imagem. Use **Adicionar membro** para selecionar mais contatos.

Nas permissões, admins escolhem quem pode editar os dados do grupo, enviar mensagens ou adicionar membros. Ative a aprovação de novos membros para revisar as solicitações pendentes. No menu de cada membro, você pode promover, rebaixar ou remover a pessoa. **Convidar por link** mostra um código QR e um link que pode ser copiado. Redefinir o link invalida o link anterior e o código QR correspondente.

<a name="voice-and-video-calls"></a>

### Chamadas de voz e vídeo

Inicie a chamada pelo cabeçalho de uma conversa individual ou abra **Chamadas** e escolha um contato, um número ou uma chamada anterior. Ao retornar uma chamada de vídeo, você inicia outra chamada de vídeo. O cartão abaixo da lista de conversas mostra o vídeo da outra pessoa e os botões do microfone, da câmera e de desligar. Use a seta para escolher o microfone e o alto-falante.

A câmera liga quando você inicia uma chamada de vídeo e ela é conectada, atende uma chamada de vídeo ou escolhe **Ligar a câmera** durante a chamada. Em uma chamada de voz, a outra pessoa recebe primeiro um convite para mudar para vídeo.

Se a outra pessoa mudar para vídeo, você pode vê-la enquanto a sua câmera permanece desligada. Quando sua câmera estiver ligada, o cartão informa isso mesmo sobre telas como **Configurações**. Desligue a câmera pelo botão correspondente ou encerre a chamada.

Se nenhum microfone funcionar, você ainda poderá ouvir as outras pessoas. O cartão avisa que elas não conseguem ouvir você. Conecte um microfone e selecione-o na lista.

O vídeo exige que o FFmpeg esteja no `PATH`. Se o FFmpeg estiver ausente ou a câmera falhar, o cartão informa o problema e a chamada continua. No Linux, use `W4L_CAMERA_DEVICE=/dev/video2` para escolher outra câmera.

<a name="voice-chats"></a>

### Conversas por voz

Use **Conversa por voz** no cabeçalho de um grupo. O celular dos membros não toca. Eles veem a conversa no grupo e entram quando quiserem. O cartão mostra quantas pessoas estão participando. Quando você está sozinho, a conversa fica aberta por uma hora.

Ao iniciar uma conversa por voz, o WhatsApp envia uma notificação sem toque. Grupos silenciados não geram essa notificação. Entre pelo celular. Em dispositivos conectados como o Whats4Linux, alguém que já esteja na conversa pode convidar você. Nesse caso, o cartão mostra **Entrar**.

Quando o WhatsApp impede que o aplicativo inicie uma conversa por voz em um grupo grande, o aplicativo mostra um aviso. Inicie-a no celular ou faça uma chamada em grupo com alguns membros.

<a name="group-calls"></a>

### Chamadas em grupo

Uma chamada em grupo toca para as pessoas que você escolher. Use o botão da câmera no cabeçalho do grupo, selecione participantes e escolha **Chamada de voz** ou **Chamada de vídeo**. A chamada pode tocar para até 31 pessoas. Quando você recebe uma chamada em grupo, a tela mostra o nome do grupo e quem está chamando.

O cartão mostra fotos de até quatro pessoas. Clique na linha abaixo das fotos para ver todos os participantes e quem ainda está sendo chamado. Se todos saírem de uma chamada que você iniciou ou em que entrou, ela termina após um minuto.

Em alguns casos, apenas o celular pode atender. O aplicativo mostra **Atenda no seu celular** e não toca. Nos demais casos, o celular toca até você atender ou recusar pelo computador.

Não é possível adicionar pessoas a uma chamada em andamento nem entrar em uma chamada perdida.

<a name="reply-to-part-of-a-message"></a>

### Responder a parte de uma mensagem

Ative **Configurações → Conversas → Responder ao trecho selecionado (experimental)**. Selecione parte de uma mensagem ou legenda, clique com o botão direito e escolha **Responder ao trecho selecionado**. Clique na citação para voltar à mensagem original. O WhatsApp Web pode exibir a mensagem inteira mesmo que você tenha enviado só um trecho.

<a name="send-a-sticker"></a>

### Enviar uma figurinha

Abra **Emoji → Figurinhas** para escolher uma figurinha WebP estática ou animada do histórico ou das listas de recentes e favoritas sincronizadas pelo WhatsApp. Use a estrela para alterar os favoritos no computador. Para usar um arquivo WebP local, clique em **+** e escolha **Enviar como figurinha** na prévia.

<a name="join-a-community-group"></a>

### Entrar em um grupo de uma comunidade

Abra **Comunidades → Ver todos** ou escolha a comunidade no cabeçalho ou nos dados de um grupo. Em **Grupos dos quais você pode participar**, selecione um grupo e entre ou solicite aprovação. Reabra uma solicitação pendente para cancelá-la.

Abra o convite na conversa ou use **Entrar por link** em **Nova conversa** ou **Comunidades** para colar um link ou código. Veja os dados do grupo antes de confirmar. A conversa abre quando sua entrada for confirmada.

<a name="settings"></a>

## Configurações

Para usar **Português (Brasil)**, abra **Settings → General → Language**, selecione o idioma e reinicie o Whats4Linux.

Abra as configurações no menu **…** acima da lista de conversas ou use `Alt+S` ou `Ctrl+,`. As alterações são aplicadas de imediato, exceto quando a tela indicar que é preciso reiniciar. No Linux, as preferências ficam em `$XDG_CONFIG_HOME/whats4linux/app_settings.json`. Se não for possível salvar uma mudança, a opção volta ao valor anterior e o aplicativo mostra um erro.

Para editar seu nome, recado ou foto, selecione a imagem do perfil no rodapé da barra lateral ou abra o cartão de perfil nas configurações. Você pode visualizar uma foto antes de salvar, remover a atual ou copiar seu número de telefone. Use o celular para gerenciar nomes de usuário reservados.

- **Geral** reúne idioma, tamanho da fonte, inicialização, bandeja, tema e [renderizador](#rendering-and-memory). Use `Ctrl++` e `Ctrl+-` para alterar o tamanho do texto, `Ctrl+0` para voltar ao tamanho padrão e `Ctrl+Shift+D` para alternar o tema. A lista mostra os idiomas disponíveis. Reinicie para aplicar mudanças de idioma ou renderizador. A variável `GSK_RENDERER` tem prioridade sobre o renderizador salvo.
- **Conta** permite ativar notificações quando o código de segurança de um contato muda.
- **Privacidade** controla quem pode ver a última vez que você esteve online, a foto de perfil e o recado, quem pode adicionar você a grupos e se chamadas de desconhecidos serão silenciadas. Você também pode gerenciar confirmações de leitura, desbloquear contatos, bloquear mensagens de contas desconhecidas e definir a duração padrão das mensagens temporárias em novas conversas. O dispositivo conectado mostra quem pode ver seu status. Use o celular para editar esse público, ajustar as exceções individuais ou conferir a duração padrão atual.
- **Conversas** reúne as opções Enter para enviar, substituição de emojis, [respostas a trechos](#reply-to-part-of-a-message) e prévias de links. O aplicativo salva a preferência de prévias, mas não as gera ao enviar mensagens. A verificação ortográfica está indisponível.
- **Notificações** controla avisos de mensagens, reações, reações a status e chamadas, além de prévias e sons. Desative as prévias para exibir **Nova mensagem** no lugar do texto. O modo Não Perturbe do GNOME também silencia os sons. Outros ambientes podem ocultar os avisos e continuar reproduzindo sons.
- **Avançado** inclui cores do tema, CSS personalizado e opção para recarregar as personalizações. A opção de reiniciar a conexão desconecta e reconecta sem excluir dados.
- As configurações também incluem atalhos de teclado, ajuda e a opção de desconectar.

**Iniciar ao entrar no sistema** grava o arquivo de inicialização automática do XDG em `$XDG_CONFIG_HOME/autostart/net.lugvitc.whats4linux.desktop` (por padrão, em `~/.config/autostart/`) com a marca `X-Whats4Linux-Autostart=true`. Desabilitar a opção remove apenas o arquivo criado pelo aplicativo. Se houver um arquivo de mesmo nome criado de outra forma, o aplicativo o mantém e mostra um erro.

A linha `Exec` usa o binário em execução, `$APPIMAGE` para o AppImage ou `flatpak run net.lugvitc.whats4linux` no Flatpak, seguindo as regras de aspas da especificação Desktop Entry. Execuções temporárias, como `go run` ou executáveis em `$TMPDIR` ou `/tmp`, são recusadas porque os arquivos podem desaparecer até a próxima sessão. O Flatpak grava o arquivo na pasta de configuração isolada do aplicativo, que o ambiente gráfico não lê. A inicialização automática no Flatpak depende do portal de execução em segundo plano.

**CSS personalizado**, em **Configurações → Avançado**, aplica uma folha de estilo GTK ao aplicativo. O arquivo fica em `$XDG_CONFIG_HOME/whats4linux/custom.css` e tem limite de 1 MiB. A diretiva `@import` e referências `url()` a arquivos ou à rede são bloqueadas porque o GTK tentaria ler esses endereços na thread da interface. Apenas URLs `data:` são aceitas. Se a nova folha de estilo for inválida, a anterior continua em uso e o aplicativo mostra o erro.

Se o CSS impedir o uso da janela, execute o aplicativo uma vez com:

```bash
WHATS4LINUX_SAFE_CSS=1 whats4linux
```

Os valores `true`, `yes` e `on` também iniciam o aplicativo sem carregar o CSS personalizado. Corrija ou reverta o estilo em **Configurações → Avançado**, ou exclua o arquivo `custom.css`.

<a name="rendering-and-memory"></a>

## Renderização e memória

Se a rolagem travar ou consumir muita CPU, experimente o renderizador GL.

```bash
GSK_RENDERER=gl whats4linux
```

Em **Automático**, o Whats4Linux escolhe o Cairo (renderização por software) quando todos os monitores usam escala 1, cada monitor tem resolução de até 1920×1200 e a janela cabe nessas dimensões. Para janelas maiores ou telas HiDPI, escolhe o GL. Definir `GSK_RENDERER` tem prioridade sobre **Automático**. Um valor vazio delega a escolha ao GTK.

As medições abaixo foram feitas em duas execuções com uma conversa de demonstração aberta em 1280×800, no GTK 4.24 com Wayland e hardware NVIDIA, após 30 segundos de inatividade. O uso de memória varia com o hardware, os drivers e o conteúdo das conversas.

| `GSK_RENDERER` | RSS | PSS |
|---|---|---|
| vazio (GTK escolheu Vulkan) | 323 / 325 MB | 203 / 206 MB |
| `vulkan` | 324 / 320 MB | 204 / 201 MB |
| `gl` (Automático no HiDPI ou telas grandes) | 363 / 359 MB | 194 / 190 MB |
| `ngl` (também conhecido por `gl` desde GTK 4.18) | 428 / 368 MB | 259 / 198 MB |
| `cairo` (Telas automáticas na escala- 1) | **148 / 146 MB** | **113 / 111 MB** |

Com uma conversa aberta e o aplicativo ocioso, o consumo foi de 0,01 a 0,02 segundo de CPU a cada cinco segundos. Na tela do código QR, foi zero. O teste percorreu uma conversa de demonstração com 5.000 mensagens por cinco segundos, a 20 pixels por quadro, em um monitor de 144 Hz, resolução de 1280×800 e escala 1.

| `GSK_RENDERER` | CPU para 5 s de rolagem | quadros renderizados |
|---|---|---|
| `cairo` (Telas automáticas na escala- 1) | 4.8–5.1 s (um núcleo ocupado) | 627–669 |
| `vulkan` | 2.0–2.2 s | 480–658 |
| `gl` | 1,0 s | 670 |

Execute o teste de desempenho de rolagem com o renderizador que deseja medir.

```bash
W4L_SCROLL_BENCH=1 GSK_RENDERER=gl go test ./internal/ui/gtk/ -run TestScrollBench -v
```

Quando o aplicativo espera o Cairo na inicialização, ele define `GDK_DISABLE=gl,vulkan` durante a inicialização do GTK para evitar o carregamento de drivers GPU para reprodução de mídia. Ele preserva qualquer substituição do usuário e remove sua própria configuração antes de lançar outros programas. Auto se lembra de sua última escolha no `$XDG_CACHE_HOME/whats4linux/renderer_hint`. Se você mudar de uma tela menor para uma tela HiDPI, Auto pode precisar de um segundo lançamento para mudar para GL.

O custo da CPU do Cairo cresce com a contagem de pixels. Uma escala de 2 quadruplica os pixels. Em uma tela de escala-1, GL ou Vulkan também pode melhorar o rolagem ao custo de cerca de 150-200 MB mais memória residente nessas medições.

<a name="architecture"></a>

## Arquitetura

```mermaid
flowchart LR
    UI["GTK 4 UI (Go, gotk4)"] -->|typed events / calls| Go[Native Go Backend]
    Go -->|Multi-Device Protocol| WA[WhatsApp Servers]
    Go --> DB["(SQLite)"]
    Go --> Media[Media Cache]
```

A interface e o backend rodam em um único processo. O backend publica eventos tipados para novas mensagens, edições, exclusões, digitação, confirmações e mudanças nas conversas. A interface aplica esses eventos na thread principal do GTK. Operações de rede e banco de dados ficam fora dessa thread.

<a name="development-and-verification"></a>

## Desenvolvimento e verificação

```bash
go vet ./...
go test -race ./...                 # GTK display tests are skipped under -race
go test ./internal/ui/gtk/          # GTK display tests (need a Wayland/X11 display)
```

- Os testes da interface GTK abrem janelas reais e são ignorados quando uma tela está indisponível. Eles ficam fora das compilações com `-race` porque o mapa de objetos do gotk4 aciona a verificação de ponteiros do detector.
- `W4L_SHOTS_DIR=<dir> go test ./internal/ui/gtk/ -run TestSidebarShots` gera uma galeria de capturas de elementos interativos, como menus e o seletor de menções.
- `--css-dev <dir>` carrega o CSS de um diretório e o recarrega quando os arquivos mudam.

<a name="running-builds-and-releases"></a>

## Gerar compilações e publicar versões

Mantenedores podem selecionar **Run workflow** nas páginas do GitHub Actions.

- [Construir](https://github.com/lugvitc/whats4linux/actions/workflows/build.yaml) permite-lhe escolher um ramo e construir para Linux, Windows ou ambos. Baixe os pacotes da seção Artefatos da execução enquanto se inscrever em GitHub. As verificações também são executadas em pull requests e pushes para `master`.
- **Nix** — Puxe requisições, empurre para `master` e compilações manuais Linux ou all-plataforma avaliar o floco para x86-64 e ARM64 Linux. Em x86-64, `nix flake check` constrói o aplicativo e bandeja, executa os testes Go e verifica a versão instalada. Use `nix build` para o pacote padrão.
- [Release](https://github.com/lugvitc/whats4linux/actions/workflows/release.yaml) compila pacotes Linux e Windows do ref selecionado. Deixe a etiqueta como `nightly` para atualizar o pré-lançamento, ou insira uma nova etiqueta como `v1.2.3` para uma versão estável ou `v1.2.3-rc.1` para uma pré-lançamento. Selecione **Dry run** para testar embalagens e checksums sem publicar ou mover tags.

### Fedora COPR

Após o fluxo de trabalho Release publicar uma tag estável, como `v0.1.0`, ele pede [celestix/whats4linux](https://copr.fedorainfracloud.org/coprs/celestix/whats4linux/) para reconstruir o código-fonte RPM para o Fedora 45 x86_64. O repositório permanece vazio até a primeira compilação bem-sucedida. Compilações diárias, pré-lançamentos, simulações e pushes comuns não disparam essa etapa.

O `COPR_RELEASE_WEBHOOK` secreto do Actions contém a URL personalizada do webhook do projeto. Mantenha as credenciais pessoais do COPR local. O webhook recebe apenas a tag e o SHA-256 checksum. O COPR obtém a fonte RPM da versão publicada do GitHub e verifica-a antes da compilação. Verifique o [COPR build log](https://copr.fedorainfracloud.org/coprs/celestix/whats4linux/builds/) para o resultado. Se a submissão falhar, execute novamente a tarefa Actions falhada.

COPR armazena sua própria cópia do script fonte. Depois de mudar `packaging/fedora/copr-source.sh`, um mantenedor de projeto pode sincronizá-lo com o seguinte comando.

```bash
copr-cli edit-package-custom celestix/whats4linux --name whats4linux \
  --script packaging/fedora/copr-source.sh --script-chroot fedora-45-x86_64 \
  --script-builddeps 'bash curl cpio rpm coreutils' --script-resultdir sources \
  --webhook-rebuild on
```
