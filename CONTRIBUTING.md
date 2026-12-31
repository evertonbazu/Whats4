# Como contribuir com o Whats4

O Whats4 é mantido para Windows x64. Antes de abrir uma issue, pesquise relatos existentes. Para mudanças grandes, discuta a proposta antes de enviar um pull request.

## Ambiente de desenvolvimento

Instale o Go para Windows na versão indicada em `go.mod` e o MSYS2. Siga o [guia de compilação](GUIDE.md#building-from-source) para instalar o GTK 4, o compilador C e as ferramentas de empacotamento.

```bash
git clone https://github.com/evertonbazu/Whats4.git
cd Whats4
./scripts/build.sh
./build/bin/Whats4/bin/Whats4.exe --fake default
```

Use `--fake live` para simular digitação, edições e sincronização. A opção `--css-dev <dir>` recarrega mudanças de CSS durante o desenvolvimento.

## Estrutura

- `cmd/` trata a linha de comando e a inicialização.
- `internal/backend/` integra o aplicativo ao WhatsApp.
- `internal/store/` gerencia o armazenamento SQLite.
- `internal/view/` reúne a formatação e a lógica de visualização.
- `internal/ui/gtk/` contém a interface GTK e as integrações nativas do Windows.
- `internal/profiles/` gerencia os perfis de contas adicionais que a interface abre em processos Go separados.
- `internal/i18n/` reúne as mensagens traduzidas.
- `packaging/windows/` contém a configuração do instalador.

Faça as chamadas ao GTK na thread principal. Execute operações de rede e banco de dados fora dessa thread. Para traduzir uma nova mensagem, use a chave em inglês no código e inclua a versão em português no catálogo `internal/i18n/catalog_pt_br.go`.

## Validação

Execute em um shell MSYS2 UCRT64 com o Go para Windows no PATH.

```bash
export CGO_ENABLED=1 CC=gcc
go test ./internal/i18n ./internal/view ./internal/model ./internal/notify ./internal/profiles
go test ./internal/imaging ./internal/fileopen
./scripts/build.sh
```

Em uma sessão gráfica do Windows, rode `scripts/test-windows.ps1` no PowerShell para testar a janela, a bandeja, o seletor de arquivos e a reprodução de mídia no pacote portátil.

Mantenha os commits focados e explique como validou a mudança. Envie relatos de segurança em privado, conforme a [política de segurança](SECURITY.md).

Atualize `VERSION` e o [histórico de alterações](CHANGELOG.md) no mesmo commit, com a data e o resumo da mudança. Use **major** para mudanças incompatíveis, **minor** para funcionalidades novas compatíveis e **patch** para correções e manutenção compatíveis. As regras de incremento estão em [AGENTS.md](AGENTS.md).
