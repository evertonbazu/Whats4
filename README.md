<p align="center">
  <img src="build/appicon.png" width="80" height="80" alt="">
</p>

<h1 align="center">Whats4</h1>

<p align="center">
  <strong>Mensagens e chamadas do WhatsApp no Windows.</strong><br>
  Aplicativo de código aberto com interface e backend em Go, usando GTK 4.
</p>

## Whats4 para Windows

A versão atual está em [VERSION](VERSION). Consulte o [histórico de alterações](CHANGELOG.md) para ver o que mudou.

O Whats4 é um cliente independente para **Windows x64**. Ele oferece conversas individuais e em grupo, chamadas de voz e vídeo, comunidades, canais, status e notificações nativas.

### Instalação

- **Instalador**. Execute `Whats4-Setup-x64.exe` para instalar na sua conta do Windows e criar um atalho no Menu Iniciar.
- **Versão portátil**. Extraia todo o arquivo `Whats4-Windows-x64.zip` e abra `bin/Whats4.exe` dentro da pasta extraída.

Os pacotes publicados ficam na página de [lançamentos](https://github.com/evertonbazu/Whats4/releases). Para gerar os pacotes a partir do código-fonte, siga o [guia de compilação](GUIDE.md#building-from-source).

### Busca e contas adicionais

Para usar **mensagens rápidas**, digite `/` no campo da mensagem. A opção **Gerenciar mensagens rápidas** permite cadastrar um atalho. Digite `/atalho` para filtrar e use **Enter**, **Tab** ou clique no resultado para inserir o texto no rascunho.

Dentro de uma conversa, pressione **Ctrl+F** para pesquisar no histórico local. Selecione um resultado para abrir a mensagem com as mensagens ao redor.

Para usar mais de uma conta, abra **Contas**, dê um nome à nova conta e clique em **Adicionar conta**. Escaneie o QR Code em **Aparelhos conectados** no WhatsApp ou no WhatsApp Business. Cada conta abre em sua própria janela e pode ficar conectada junto das demais. O mesmo menu reabre as contas já adicionadas.

### Primeiros passos

1. Abra o Whats4 no computador.
2. No WhatsApp do celular, abra **Aparelhos conectados → Conectar um aparelho**.
3. Escaneie o código QR mostrado pelo Whats4.

**Português (Brasil)** é o idioma padrão. A preferência dos perfis existentes é preservada. Para trocar o idioma, abra **Configurações → Geral → Idioma** e reinicie o aplicativo.

### Testar sem conectar uma conta

No PowerShell, abra a pasta da versão portátil e execute:

```powershell
.\bin\Whats4.exe --fake default
```

Veja os [cenários de demonstração](GUIDE.md#demo-chats-and-screenshots) para explorar outros recursos.

## Projeto

- [Guia do aplicativo](GUIDE.md)
- [Como contribuir](CONTRIBUTING.md)
- [Histórico de alterações](CHANGELOG.md)
- [Política de segurança](SECURITY.md)
- [Licença GNU AGPL v3.0](LICENSE)

O Whats4 é uma adaptação independente do projeto original de lugvitc. O WhatsApp e a Meta não patrocinam nem endossam o aplicativo.
