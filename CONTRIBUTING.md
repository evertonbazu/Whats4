# Como contribuir com o Whats4Linux

Contribuições de código, documentação, relatos de bugs e melhorias de desempenho são bem-vindas.

<a name="-before-you-start"></a>

## Antes de começar

- Pesquise as issues existentes antes de abrir uma nova.
- Para mudanças grandes ou novos recursos, abra uma issue para discutir a proposta.
- Mantenha cada pull request pequeno e focado para facilitar a revisão.

<a name="-development-setup"></a>

## Preparação do ambiente

### Pré-requisitos

- Go **1.26 ou posterior**.
- Arquivos de desenvolvimento do **GTK 4.22 ou posterior** e `pkg-config`. No Arch, use `gtk4`. No Debian e Ubuntu, use `libgtk-4-dev`. No Fedora, use `gtk4-devel`. O GTK 4.22 vem no Arch, no Fedora 44 ou posterior e no Ubuntu 26.04 ou posterior. O Ubuntu 24.04 e o Debian 13 têm versões anteriores.
- Arquivos de desenvolvimento da libjpeg ou libjpeg-turbo. No Arch, use `libjpeg-turbo`. No Debian e Ubuntu, use `libjpeg-dev`. No Fedora, use `libjpeg-turbo-devel`.
- Para o utilitário da bandeja do sistema (`systray/`), instale `libayatana-appindicator3-dev` ou o pacote equivalente da sua distribuição.

A primeira compilação inclui as extensões do gotk4 e pode levar vários minutos.

<a name="clone-the-repository"></a>

### Clonar o repositório

```bash
git clone https://github.com/evertonbazu/whats4linux.git
cd whats4linux
```

<a name="build-and-run"></a>

### Compilar e executar

```bash
./scripts/build.sh                      # build/bin/whats4linux + tray helper
./build/bin/whats4linux                 # real account (QR login)
./scripts/run.sh --fake default         # build, then run on demo data
```

Com `--fake <scenario>`, a interface usa um backend em memória e dispensa uma conta. Os cenários disponíveis incluem `default`, `empty`, `huge`, `login`, `login-timeout`, `offline` e `live`. Com `--css-dev <dir>`, o aplicativo recarrega o CSS do diretório à medida que os arquivos mudam.

- Use o backend de demonstração para testar mudanças inacabadas na interface. Evite vincular uma conta pessoal nesses testes.
- A variável `GSK_RENDERER` tem prioridade sobre a seleção automática do renderizador. Veja os testes de desempenho e as opções disponíveis em [Renderização e memória](GUIDE.md#rendering-and-memory).

<a name="-project-structure-overview"></a>

## Estrutura do projeto

```
|
├── cmd/            # command line, backend selection, renderer default
├── internal/
│   ├── backend/    # whatsmeow client, events, notifications rules
│   ├── store/      # SQLite storage (messages, chats)
│   ├── model/      # types shared by the backend and the UI
│   ├── view/       # GTK-free UI logic (sorting, rows, previews)
│   ├── textfmt/    # WhatsApp formatting and mentions
│   ├── fake/       # in-memory backend for demos and tests
│   └── ui/gtk/     # GTK 4 widgets (gotk4)
├── shared/socket/  # IPC with the tray helper
├── systray/        # tray helper (separate binary)
├── packaging/      # AppImage
└── main.go         # entry point
```

<a name="structure-guidelines"></a>

### Responsabilidades dos módulos

- Mantenha as regras de negócio no backend e em `internal/view`. Os widgets renderizam os dados recebidos.
- Faça chamadas ao GTK na thread principal do GTK. Execute operações de rede e banco de dados fora dessa thread.
- Centralize o cache no backend.
- Para grandes volumes de dados, prefira processamento em fluxo ou paginação.
- Quando possível, trate comportamentos específicos de cada plataforma no backend.

<a name="-code-guidelines"></a>

## Diretrizes de código

### Go

- Escreva código claro e explícito. Siga as convenções do Go.
- Otimize as operações com muitas leituras, como a exibição do histórico de conversas.
- Observe as alocações de memória nos trechos executados com frequência.

<a name="ui-gtk"></a>

### Interface GTK

- Use `appName` (**Whats4Linux**) para o aplicativo de computador. Reserve **WhatsApp** para o serviço, o protocolo ou o aplicativo de celular.
- Mantenha os widgets pequenos. Coloque a lógica testável em `internal/view` ou em funções auxiliares independentes do GTK.
- Reutilize linhas com `GtkListView` em listas longas.
- Controle os redesenhos para manter o uso de CPU próximo de zero enquanto o aplicativo está ocioso.

<a name="-testing--validation"></a>

## Testes e validação

Antes de enviar um pull request, verifique se:

- `go vet ./...` e `go test -race ./...` passam.
- `go test ./internal/ui/gtk/` passa em uma sessão gráfica. Os testes que exigem uma janela são ignorados sem tela e ficam fora das compilações com `-race`.
- A inicialização, o carregamento da lista de conversas e a paginação das mensagens funcionam com `--fake default` e `--fake live`.
- O código inclui testes unitários para as mudanças e está livre de logs de depuração desnecessários.

<a name="profiling-memory-and-cpu"></a>

### Análise do uso de memória e CPU

- `W4L_PPROF=127.0.0.1:6060` habilita o `net/http/pprof` do Go no endereço indicado. Por padrão, ele fica desabilitado. O serviço escuta apenas em loopback (`localhost`, `127.0.0.0/8` ou `[::1]`) e só aceita requisições cujo nome de destino seja de loopback, o que bloqueia páginas que tentem usar DNS rebinding. Os perfis incluem pilhas das goroutines, pontos de alocação e a linha de comando, sem o conteúdo das mensagens. Programas locais podem ler os perfis enquanto o serviço está ativo, e o aplicativo registra um aviso ao habilitá-lo.

  ```bash
  W4L_PPROF=127.0.0.1:6060 whats4linux
  go tool pprof -sample_index=inuse_space http://127.0.0.1:6060/debug/pprof/heap
  go tool pprof -sample_index=alloc_space http://127.0.0.1:6060/debug/pprof/heap
  ```

- `GOMEMLIMIT=400MiB` configura o limite flexível de memória do Go (`runtime/debug.SetMemoryLimit`). O limite se aplica ao heap do Go. O GTK administra separadamente a memória que aloca em C.

Execute `W4L_MEM_BENCH=1 go test ./internal/ui/gtk/ -run TestMemProfile -v -timeout 30m` para medir o consumo de memória usando o backend de demonstração e fotos geradas de 12 MP. O teste registra o RSS e o heap do Go em cada etapa. Defina `W4L_MEM_BENCH_OUT=dir` para salvar os perfis do heap nesse diretório.

<a name="-commits--pull-requests"></a>

## Commits e pull requests

<a name="commit-messages"></a>

### Mensagens de commit

Use mensagens claras seguindo a convenção abaixo.

```
<type>(<scope>): <short summary>

feat: add media cache eviction logic
fix: resolve message ordering bug
docs: update contributing guidelines
refactor: simplify chat list rendering
chore: update dependencies
```

<a name="pull-requests"></a>

### Pull requests

- Limite cada pull request a uma única mudança lógica.
- Explique o que mudou e por quê.
- Faça referência às issues relacionadas quando for o caso.
- Evite reformatações ou refatorações fora do escopo.

<a name="-security-considerations"></a>

## Segurança

- Mantenha dados sensíveis dos usuários fora dos logs.
- Preserve as proteções de criptografia e do protocolo.
- Restrinja a exposição de APIs internas ao necessário.
- Relate problemas de segurança em privado, conforme a política em [SECURITY.md](SECURITY.md).

<a name="-what-not-to-do"></a>

## Restrições de arquitetura

- Evite runtimes baseados em Electron, Chromium ou Node.
- Mantenha o aplicativo livre de análises de uso e telemetria.
- Use a integração nativa existente, sem depender do WhatsApp Web ou de automação de navegador.
- Discuta a adoção de uma WebView ou de um framework de interface pesado antes de introduzi-lo.
