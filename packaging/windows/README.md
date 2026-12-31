# Pacotes para Windows

A compilação para Windows prepara uma pasta com o aplicativo e suas dependências. Essa pasta dá origem a dois downloads.

| Arquivo | Como é gerado | Uso |
| --- | --- | --- |
| `build/bin/Whats4-Windows-x64.zip` | `scripts/build-windows.sh` prepara a pasta. O CI compacta os arquivos com `7z a -tzip ../Whats4-Windows-x64.zip .` a partir de `build/bin/Whats4`. | Versão portátil. Extraia os arquivos e execute `bin/Whats4.exe`. |
| `build/bin/Whats4-Setup-x64.exe` | `scripts/build-installer.ps1` | Instalador por usuário, com atalhos e desinstalador. |

<a name="the-staged-runtime"></a>

## Estrutura do pacote

Executado no shell MSYS2 UCRT64 com o Go para Windows, o script `scripts/build-windows.sh` monta a pasta `build/bin/Whats4/` com a estrutura padrão do GTK.

```
Whats4/
  LICENSE
  bin/     Whats4.exe, ffmpeg.exe (when available), every redistributed DLL
  lib/     girepository, gtk-4.0, gdk-pixbuf, gio modules, gstreamer plugins
  libexec/ gstreamer plugin scanner
  share/   icons, glib schemas (compiled), licenses
```

O executável procura as dependências em caminhos relativos a `bin/`. Por isso, mantenha toda a estrutura de pastas junta. O instalador copia a estrutura completa.

<a name="building-the-installer"></a>

## Compilar o instalador

1. Prepare a pasta `build/bin/Whats4`, conforme a seção anterior.
2. Instale o NSIS (`makensis`) com `choco install nsis` ou `winget install NSIS.NSIS`.
3. Tenha o Go instalado. O `scripts/windows-icon.go` gera um arquivo `.ico` com várias resoluções a partir de `build/appicon.png`, o mesmo ícone que o executável incorpora.

Na raiz do repositório, execute:

```powershell
./scripts/build-installer.ps1
```

Você pode passar os parâmetros `-Version`, `-PayloadDir` e `-OutFile`. A versão aparece na interface e em Adicionar ou Remover Programas. Partes não numéricas são omitidas da versão numérica do arquivo.

O script executa `makensis` com `packaging/windows/installer.nsi` e informa o caminho dos arquivos, a saída, o ícone e a versão por meio das definições `/D`. O arquivo `.nsi` também aceita a execução direta com os valores padrão.

```powershell
makensis packaging/windows/installer.nsi
```

<a name="what-the-installer-does"></a>

## O que o instalador faz

- Instala apenas para o usuário atual em `%LOCALAPPDATA%\Programs\Whats4`, sem solicitar elevação via UAC.
- Aceita outra pasta se ela for nova, estiver vazia ou contiver uma instalação anterior (`bin\Whats4.exe`). Uma atualização substitui `bin`, `lib`, `libexec` e `share`. O desinstalador remove a pasta inteira, então reserve-a para o Whats4.
- Cria um atalho no Menu Iniciar e, opcionalmente, na área de trabalho. Ambos apontam para `bin\Whats4.exe`.
- Cria uma entrada em Adicionar ou Remover Programas, em `HKCU`. O desinstalador também remove `HKCU\Software\Classes\AppUserModelId\Whats4`, criada pelo aplicativo na primeira notificação.
- Depois de remover a pasta de instalação, o desinstalador avisa e pergunta se deve apagar os dados da conta:
  - `%APPDATA%\whats4` (sessão, mensagens e configurações).
  - `%LOCALAPPDATA%\whats4` (cache de mídias e miniaturas).

  Responda **Não** para manter esses dados para uma futura reinstalação.

A opção `/S` permite instalar e desinstalar em modo silencioso. A desinstalação silenciosa ignora o aviso para fechar o aplicativo e a pergunta sobre os dados. Para apagar também a conta local, remova manualmente `%APPDATA%\whats4` e `%LOCALAPPDATA%\whats4`.

O instalador e o executável portátil são distribuídos sem assinatura. O Windows SmartScreen pode mostrar um aviso na primeira execução. Os binários são nativos no Windows x64 e rodam por emulação no Windows 11 ARM64.

<a name="ci"></a>

## Integração contínua

No job `windows`, o workflow `.github/workflows/build.yaml` monta a versão portátil, instala o NSIS com o Chocolatey e disponibiliza `Whats4-Setup-x64.exe` como artefato. O workflow `.github/workflows/release.yaml` valida a assinatura de formato PE do arquivo, adiciona a soma a `SHA256SUMS` e anexa o instalador ao lançamento.
