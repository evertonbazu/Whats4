<p align="center">
  <img src="build/appicon.png" width="80" height="80" alt="">
</p>

<h1 align="center">Whats4Linux</h1>

<p align="center">
  <strong>Mensagens e chamadas em um aplicativo nativo para Linux e Windows. Versão para macOS em breve.</strong><br>
  Desenvolvido com Go e GTK 4. Funciona sem navegador.
</p>

<p align="center">
  <a href="#download"><strong>Baixar v0.1.0 (Beta)</strong></a> &nbsp;·&nbsp;
  <a href="#screenshot-catalogue">Capturas de tela</a> &nbsp;·&nbsp;
  <a href="#try-it-without-a-phone">Testar a demonstração</a> &nbsp;·&nbsp;
  <a href="GUIDE.md#building-from-source">Compilar a partir do código-fonte</a> &nbsp;·&nbsp;
  <a href="CONTRIBUTING.md">Contribuir</a>
</p>

<a href=".github/screenshots/group-chat.png">
  <img src=".github/screenshots/group-chat.png" width="100%" alt="Whats4Linux no tema escuro, com um lembrete fixado, reações, uma resposta com citação e uma menção no grupo Project Phoenix">
</a>

<p align="center"><em>Aplicativo real, conversas fictícias.</em> &nbsp; <a href="#screenshot-catalogue">Ver todas as capturas de tela ↓</a></p>

<a name="download"></a>

## Baixar

O Whats4Linux é um aplicativo **independente e de código aberto** que se conecta ao WhatsApp.
A [**v0.1.0**](https://github.com/lugvitc/whats4linux/releases/tag/v0.1.0) é a primeira versão beta. As notas de lançamento descrevem as limitações. Para testar as mudanças mais recentes, baixe uma [compilação diária](https://github.com/lugvitc/whats4linux/releases/tag/nightly).

| Plataforma | Download | Primeira execução |
| --- | --- | --- |
| Linux · x86-64 | [**AppImage**](https://github.com/lugvitc/whats4linux/releases/latest/download/Whats4Linux-Linux-x86_64.AppImage) | Dê permissão de execução ao arquivo e abra-o. O pacote inclui GTK, FFmpeg e o utilitário da bandeja do sistema. |
| Arch Linux · x86-64 | AUR: [**whats4linux-bin**](https://aur.archlinux.org/packages/whats4linux-bin) ou [**whats4linux**](https://aur.archlinux.org/packages/whats4linux) | Execute `yay -S whats4linux-bin` para instalar o pacote pronto ou `yay -S whats4linux` para compilar a partir do código-fonte. |
| Fedora 45 · x86-64 | [**COPR**](https://copr.fedorainfracloud.org/coprs/celestix/whats4linux/) ou [**RPM**](https://github.com/lugvitc/whats4linux/releases/latest/download/Whats4Linux-Fedora-x86_64.rpm) | Habilite o [RPM Fusion Free](https://rpmfusion.org/Configuration) para obter o FFmpeg. Execute `sudo dnf copr enable celestix/whats4linux` e `sudo dnf install whats4linux`. |
| Debian forky · x86-64 | [**DEB**](https://github.com/lugvitc/whats4linux/releases/latest/download/Whats4Linux-Debian-amd64.deb) | Execute `sudo apt install ./Whats4Linux-Debian-amd64.deb`. No Ubuntu e no Debian 13, use o AppImage. |
| Windows · x64 | [**Instalador do Windows**](https://github.com/lugvitc/whats4linux/releases/latest/download/Whats4Linux-Setup-x64.exe) ou [**ZIP para Windows**](https://github.com/lugvitc/whats4linux/releases/latest/download/Whats4Linux-Windows-x64.zip) | Use o instalador para instalar na sua conta do Windows ou extraia todo o ZIP e execute `bin/Whats4Linux.exe`. Os executáveis são distribuídos sem assinatura. |
| macOS · Apple Silicon | **Em breve** | — |

**Já usa o cliente antigo para Linux?** Faça um backup antes de atualizar. Na primeira execução, o aplicativo [remove bancos de dados e caches antigos](GUIDE.md#first-launch-and-data-migration).

Para conectar sua conta, abra **Aparelhos conectados → Conectar um aparelho** no WhatsApp do celular e escaneie o código QR exibido no computador.

[Ajuda com a instalação](GUIDE.md#download-a-desktop-build) · [Somas de verificação SHA-256](https://github.com/lugvitc/whats4linux/releases/latest/download/SHA256SUMS) · [Todos os lançamentos](https://github.com/lugvitc/whats4linux/releases)

### Interface em português do Brasil

Compile a versão deste repositório seguindo o [guia de compilação](GUIDE.md#building-from-source). No aplicativo, abra **Settings → General → Language**, selecione **Português (Brasil)** e reinicie. Os links de download acima apontam para os pacotes do projeto original.

<a name="try-it-without-a-phone"></a>

## Testar sem celular

Você pode abrir a conversa Project Phoenix, mostrada na primeira captura de tela. No Linux, execute estes comandos na pasta em que baixou o AppImage.

```bash
chmod +x Whats4Linux-Linux-x86_64.AppImage
./Whats4Linux-Linux-x86_64.AppImage --fake m3 --theme dark --select 120363025550030001@g.us
```

Use `--fake live` para simular digitação, edições de mensagens e sincronização do histórico.
[Veja os outros cenários de demonstração](GUIDE.md#demo-chats-and-screenshots).

<a name="inside-the-app"></a>

## Recursos do aplicativo

<a name="find-the-right-reply"></a>

### Respostas, reações e figurinhas

Pesquise emojis pelo nome, reaja a uma mensagem ou abra **Figurinhas** para enviar uma das suas favoritas.
Em mensagens longas, ative [Responder ao trecho selecionado](GUIDE.md#reply-to-part-of-a-message) para citar só o trecho que interessa. Esse recurso é experimental. Outros clientes podem mostrar a mensagem inteira.

<a href=".github/screenshots/emoji.png">
  <img src=".github/screenshots/emoji.png" width="100%" alt="Pesquisa por emojis de coração no tema claro durante uma conversa com Nadia">
</a>

<a name="browse-a-community-without-losing-your-place"></a>

### Comunidades e grupos

Mantenha a conversa aberta enquanto consulta avisos, encontra um grupo ou [solicita participação](GUIDE.md#join-a-community-group).
Se já tem um convite, cole-o em **Nova conversa → Entrar por link** para ver os detalhes do grupo.

<a href=".github/screenshots/communities.png">
  <img src=".github/screenshots/communities.png" width="100%" alt="Comunidade Green Valley Residents com avisos e grupos ao lado da conversa Neighbourhood Watch">
</a>

<a name="pick-up-where-the-conversation-left-off"></a>

### Áudios, vídeos e documentos da conversa

Ouça mensagens de voz, visualize vídeos e baixe documentos diretamente na conversa.
Abra os dados da conversa para encontrar mídias, links e documentos compartilhados, organizados por mês.

<a href=".github/screenshots/media.png">
  <img src=".github/screenshots/media.png" width="100%" alt="Conversa com Leo que inclui prévia de vídeo, mensagem de voz, arquivo de áudio, PDFs e uma resposta a uma foto">
</a>

<a name="make-a-call"></a>

### Chamadas de voz e vídeo

Faça e atenda chamadas de voz e [vídeo](GUIDE.md#voice-and-video-calls), individuais ou [em grupo](GUIDE.md#group-calls). Você também pode iniciar uma [conversa por voz](GUIDE.md#voice-chats) em um grupo. Durante a chamada, você pode silenciar e escolher o microfone e o alto-falante. A câmera só é ligada quando você ativa o vídeo.

<a href=".github/screenshots/calls.png">
  <img src=".github/screenshots/calls.png" width="100%" alt="Aba Chamadas com um contato favorito, chamadas recentes e perdidas, e opções para iniciar uma chamada ou discar um número">
</a>

<a name="built-for-the-desktop"></a>

## Integração com o computador

Siga canais, veja atualizações de status e crie enquetes em grupos.
[Veja outros recursos de conversas](GUIDE.md#chat-features).

- **Interface nativa.** O [GTK 4](https://www.gtk.org/) desenha a interface. O aplicativo se conecta ao WhatsApp diretamente pelo [whatsmeow](https://github.com/tulir/whatsmeow), sem Electron ou navegador incorporado.
- **Armazenamento local.** O histórico das conversas fica em um banco SQLite no seu computador. O Whats4Linux não coleta dados de telemetria ou métricas de uso.
- **Controles do aplicativo.** Altere o tema, ajuste o tamanho da fonte e gerencie as [notificações](GUIDE.md#settings). No Linux e no Windows, o aplicativo pode continuar aberto na bandeja do sistema.

[Arquitetura](GUIDE.md#architecture) · [Testes de renderização e memória](GUIDE.md#rendering-and-memory) · [Guia do aplicativo](GUIDE.md)


<a name="screenshot-catalogue"></a>

## Catálogo de capturas de tela

Abra uma seção e clique em uma captura para vê-la em tamanho real. Todas as telas usam [dados de demonstração](GUIDE.md#demo-chats-and-screenshots), incluindo o código QR e chamadas simuladas.

<details>
<summary><strong>Primeiros passos e conversas</strong> · Conexão do celular, menções, respostas e confirmações de leitura</summary>

[![Tela de conexão do aparelho com um código QR de demonstração](.github/screenshots/login.png)](.github/screenshots/login.png)

[![Escolhendo alguém para mencionar da lista de membros do grupo familiar](.github/screenshots/mentions.png)](.github/screenshots/mentions.png)

[![Responder a uma mensagem específica numa conversa com prévias de links](.github/screenshots/reply.png)](.github/screenshots/reply.png)

[![Dados da mensagem com quem a recebeu e quem a leu](.github/screenshots/message-info.png)](.github/screenshots/message-info.png)

</details>

<details>
<summary><strong>Encaminhamento e compartilhamento</strong> · Selecione mensagens, escolha destinatários, visualize fotos e compartilhe contatos</summary>

[![Duas mensagens selecionadas numa conversa com a barra de ferramentas de seleção aberta](.github/screenshots/selection.png)](.github/screenshots/selection.png)

[![Escolhendo vários destinatários na janela de encaminhamento](.github/screenshots/forwarding.png)](.github/screenshots/forwarding.png)

[![Uma foto pronta para enviar com um campo de legenda e uma faixa de anexos](.github/screenshots/attachment.png)](.github/screenshots/attachment.png)

[![Pesquisando a lista de contatos para compartilhar um cartão de contato](.github/screenshots/contact-share.png)](.github/screenshots/contact-share.png)

</details>

<details>
<summary><strong>Mídia</strong> · Fotos compartilhadas, links, documentos e o visualizador de imagens</summary>

[![A grade de mídia compartilhada ao lado de uma conversa em grupo, com abas para links e documentos](.github/screenshots/gallery.png)](.github/screenshots/gallery.png)

[![Uma foto aberta no visualizador de janela cheia com a sua legenda e controles de navegação](.github/screenshots/lightbox.png)](.github/screenshots/lightbox.png)

</details>

<details>
<summary><strong>Grupos e enquetes</strong> · Pesquisa de membros, permissões, funções administrativas e votação</summary>

[![Informações do grupo para Neighbourhood Watch com sua descrição, ações e membros](.github/screenshots/group-info.png)](.github/screenshots/group-info.png)

[![Pesquisando o diretório do grupo com crachás de administrador ao lado de nomes de membros](.github/screenshots/members.png)](.github/screenshots/members.png)

<p align="center">
  <a href=".github/screenshots/permissions.png"><img src=".github/screenshots/permissions.png" width="44%" alt="Permissões do grupo para postar, editar informações do grupo, adicionar membros e aprovar pedidos"></a>
  <a href=".github/screenshots/admins.png"><img src=".github/screenshots/admins.png" width="51%" alt="Editar administradores de grupo com seleções removíveis, busca de membros e caixas de seleção"></a>
</p>

[![Criação de uma enquete com várias opções e possibilidade de marcar mais de uma resposta](.github/screenshots/create-poll.png)](.github/screenshots/create-poll.png)

[![Enquete do grupo com a lista de votantes por resposta no painel lateral](.github/screenshots/poll-results.png)](.github/screenshots/poll-results.png)

</details>

<details>
<summary><strong>Canais e status</strong> · Descubra canais, gerencie um canal e observe atualizações</summary>

[![Canais seguidos e sugeridos no tema claro](.github/screenshots/channels.png)](.github/screenshots/channels.png)

[![Painel do responsável pelo canal com dados, opções de compartilhamento e configurações](.github/screenshots/channel-info.png)](.github/screenshots/channel-info.png)

[![Aba Status com atualizações recentes dos contatos](.github/screenshots/status.png)](.github/screenshots/status.png)

[![Um status de foto com controles de reprodução, um campo de resposta e reações rápidas](.github/screenshots/status-viewer.png)](.github/screenshots/status-viewer.png)

</details>

<details>
<summary><strong>Chamadas de voz e vídeo</strong> · Discar um número, escolher dispositivos de áudio e chamar um grupo</summary>

[![O teclado com botões de voz e chamada de vídeo](.github/screenshots/dialler.png)](.github/screenshots/dialler.png)

[![Escolhendo um microfone e alto-falante para uma chamada recebida](.github/screenshots/call-devices.png)](.github/screenshots/call-devices.png)

[![Selecionando membros do grupo para convidar para uma chamada](.github/screenshots/group-call-picker.png)](.github/screenshots/group-call-picker.png)

[![Chamada em grupo com quatro vídeos simulados ao lado da conversa](.github/screenshots/group-video.png)](.github/screenshots/group-video.png)

</details>

<details>
<summary><strong>Perfil e configurações</strong> · Edite seu perfil, gerencie privacidade e notificações e encontre atalhos</summary>

[![Edição da foto, do recado e do nome do perfil](.github/screenshots/profile.png)](.github/screenshots/profile.png)

[![Configurações de privacidade para visto por último, foto do perfil, confirmações de leitura e mensagens temporárias](.github/screenshots/privacy.png)](.github/screenshots/privacy.png)

[![Configurações de notificação para mensagens, grupos e chamadas](.github/screenshots/notifications.png)](.github/screenshots/notifications.png)

[![Atalhos de teclado para navegação de chat e ações de mensagens](.github/screenshots/shortcuts.png)](.github/screenshots/shortcuts.png)

</details>

<a name="help-shape-whats4linux"></a>

## Como contribuir

Se você usa o Whats4Linux, dê uma estrela ao repositório para ajudar outras pessoas a encontrá-lo. [Relatar um bug ou sugerir um recurso](https://github.com/lugvitc/whats4linux/issues/new), [enviar um pull request](CONTRIBUTING.md) ou [relatar um problema de segurança privado](SECURITY.md).

<a name="contributors"></a>

## Pessoas que contribuíram

Obrigado a todas as pessoas que contribuíram com o Whats4Linux.

<p align="center">
  <a href="https://github.com/lugvitc/whats4linux/graphs/contributors">
    <img src="https://img.shields.io/github/contributors/lugvitc/whats4linux?label=Contributors&amp;color=14804a" alt="Quantidade de pessoas que contribuíram no GitHub">
  </a>
</p>
<p align="center">
  <a href="https://github.com/lugvitc/whats4linux/graphs/contributors">
    <img src="https://contrib.rocks/image?repo=lugvitc/whats4linux&amp;columns=14" alt="Pessoas que contribuíram com o Whats4Linux no GitHub">
  </a>
</p>

---

O Whats4Linux é um projeto independente, sem patrocínio ou endosso do WhatsApp ou da Meta. Use-o por sua conta e risco.

[GNU Affero General Public License v3.0](LICENSE)
