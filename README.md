# claude-status-line

Barra de status para o [Claude Code](https://claude.com/claude-code) que funciona em **Windows, macOS e Linux**. É um único executável, sem dependências (não precisa de Node, Python nem .NET).

[English version](README.en.md)

```
meu-projeto │ ⎇ main │ Opus 5.5 │ ctx 42% │ cache 42.5k expira 3m20s │ 5h 23% reseta 2h10m │ 7d 61% reseta 3d0h │ $1.23
```

| Segmento | O que mostra |
|---|---|
| `dir` | Pasta de trabalho (só o nome, ou o caminho completo com `~`) |
| `git` | Branch atual (hash curto em HEAD destacado); `*` se houver alterações (opcional) |
| `model` | Modelo em uso, colorido por família (Opus / Sonnet / Haiku) |
| `ctx` | % da janela de contexto usada — verde até 50%, amarelo até 80%, vermelho acima |
| `cache` | Tokens no *prompt cache* e **quanto tempo falta para ele expirar** |
| `five_hour` | Uso do limite de 5 horas e tempo até o reset |
| `seven_day` | Uso do limite semanal (7 dias) e tempo até o reset |
| `cost` | Custo acumulado da sessão em USD |
| `duration` | Duração da sessão |
| `lines` | Linhas adicionadas / removidas na sessão |
| `version` | Versão do Claude Code |

Por padrão aparecem `dir`, `git`, `model`, `ctx`, `cache`, `five_hour`, `seven_day` e `cost`; `duration`, `lines` e `version` são extras que você ativa na configuração. Você escolhe quais segmentos aparecem e em que ordem. Segmentos cujo dado não existe (por exemplo limites de uso, quando o seu plano não os informa) simplesmente não aparecem.

## Instalação

### 1. Baixe o binário

Na página de [Releases](../../releases), baixe o arquivo do seu sistema:

| Sistema | Arquivo |
|---|---|
| Windows (Intel/AMD) | `claude-status-line_<versão>_windows_amd64.zip` |
| Windows (ARM) | `claude-status-line_<versão>_windows_arm64.zip` |
| macOS Apple Silicon (M1/M2/M3/M4) | `claude-status-line_<versão>_darwin_arm64.tar.gz` |
| macOS Intel | `claude-status-line_<versão>_darwin_amd64.tar.gz` |
| Linux x86_64 | `claude-status-line_<versão>_linux_amd64.tar.gz` |
| Linux ARM64 | `claude-status-line_<versão>_linux_arm64.tar.gz` |

Não sabe qual é o seu Mac? Rode `uname -m`: `arm64` = Apple Silicon, `x86_64` = Intel.

Extraia o arquivo (`tar -xzf arquivo.tar.gz` no macOS/Linux; botão direito → Extrair tudo no Windows).

### 2. Execute o instalador embutido

**macOS / Linux**

```sh
./claude-status-line install
```

> **macOS:** se o arquivo foi baixado pelo navegador, o Gatekeeper pode bloqueá-lo ("desenvolvedor não identificado"). Libere antes de instalar:
> ```sh
> xattr -d com.apple.quarantine ./claude-status-line
> ```

**Windows (PowerShell)**

```powershell
.\claude-status-line.exe install
```

O comando `install`:

1. copia o executável para `~/.claude/claude-status-line/` (no Windows, `%USERPROFILE%\.claude\claude-status-line\`);
2. adiciona a chave `statusLine` ao `~/.claude/settings.json`, **preservando** o restante das suas configurações;
3. faz um backup do `settings.json` original (`settings.json.bak-AAAAMMDD-HHMMSS`).

Se já existir uma `statusLine` de outra ferramenta, ele **recusa** e avisa; use `install --force` para substituí-la (o backup continua sendo criado).

### 3. Reinicie o Claude Code

Pronto. Para testar sem abrir o Claude Code: `./claude-status-line --demo`.

### Instalação manual

Se preferir não usar o instalador, coloque o executável onde quiser e adicione ao `settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "/caminho/para/claude-status-line"
  }
}
```

No Windows use barras normais (`C:/Users/voce/.claude/claude-status-line/claude-status-line.exe`) e coloque o caminho entre aspas se ele tiver espaços.

### Compilar a partir do código-fonte

Requer [Go](https://go.dev/dl/) 1.22 ou superior.

```sh
git clone https://github.com/isaahmdantas/claude-status-line-multiplataforma.git
cd claude-status-line-multiplataforma
go build -o claude-status-line .
./claude-status-line install
```

Para gerar os pacotes de todas as plataformas: `scripts/build.sh v1.0.0` (saída em `dist/`).

### Desinstalar

```sh
claude-status-line uninstall
```

Remove a `statusLine` do `settings.json` (só se for a desta ferramenta), o binário e o arquivo de estado do cache. Seu arquivo de configuração é mantido.

## Configuração

Tudo é opcional. Para criar um arquivo de exemplo:

```sh
claude-status-line init-config
```

Ele cria `~/.claude/claude-status-line.json`:

```json
{
  "segments": ["dir", "git", "model", "ctx", "cache", "five_hour", "seven_day", "cost"],
  "separator": " │ ",
  "language": "pt-BR",
  "cache_ttl_seconds": 300,
  "dir_style": "base",
  "git_dirty": false
}
```

| Campo | Valores | Padrão | Descrição |
|---|---|---|---|
| `segments` | lista de nomes da tabela acima | ver acima | Quais segmentos mostrar e em que ordem |
| `separator` | texto | `" │ "` | Separador entre segmentos |
| `language` | `"pt-BR"`, `"en"` | detecta por `LC_ALL`/`LANG`; senão `en` | Idioma dos rótulos (`expira`/`expires`, `reseta`/`resets`) |
| `color` | `true`, `false` | `true` | Cores ANSI. A variável `NO_COLOR` sempre desativa |
| `cache_ttl_seconds` | número | `300` | Validade do prompt cache: `300` (5 min) ou `3600` (1 h) |
| `dir_style` | `"base"`, `"full"` | `"base"` | Só o nome da pasta ou o caminho completo (com `~`) |
| `git_dirty` | `true`, `false` | `false` | Mostra `*` quando há alterações. Executa `git status` a cada atualização (limite de 0,8 s); deixe desligado em repositórios muito grandes |

### Variáveis de ambiente

| Variável | Efeito |
|---|---|
| `CLAUDE_STATUS_LINE_CONFIG` | Caminho alternativo do arquivo de configuração |
| `CLAUDE_STATUS_LINE_LANG` | Força o idioma (`pt-BR` ou `en`) |
| `CLAUDE_CONFIG_DIR` | Diretório de configuração do Claude Code (padrão `~/.claude`) |
| `NO_COLOR` | Desativa as cores |

Exemplo de linha enxuta:

```json
{ "segments": ["dir", "git", "model", "ctx", "cost"], "separator": " · " }
```

## Como funciona

O Claude Code executa o comando configurado em `statusLine` sempre que a interface é atualizada, enviando um JSON por **stdin** (modelo, pasta, uso de contexto, custo, limites…). O texto impresso em **stdout** vira a barra de status. Este programa só lê o JSON, monta a linha e imprime. Ele não faz chamadas de rede e **nunca falha**: se a entrada for inválida, imprime uma linha mínima para não atrapalhar sua sessão.

Para testar manualmente:

```sh
echo '{"model":{"display_name":"Opus"},"context_window":{"used_percentage":42}}' | claude-status-line
```

### O contador do cache

O prompt cache da Anthropic expira se ficar um tempo sem uso (5 minutos por padrão). O Claude Code não informa esse prazo, então o programa o **infere**: guarda, por sessão, quantos tokens estavam em cache; quando esse número muda, houve uma nova chamada à API e o relógio reinicia. O estado fica em `~/.claude/claude-status-line-cache-state.json` (entradas com mais de 24 h são descartadas).

Dois detalhes:

- o contador só atualiza quando o Claude Code redesenha a barra, então ele não é um cronômetro ao vivo;
- depois de `expirado`, a próxima mensagem reconstrói o cache (e custa mais tokens), por isso vale ficar de olho se você costuma deixar a sessão parada.

## Solução de problemas

| Sintoma | O que verificar |
|---|---|
| A barra não aparece | Reinicie o Claude Code; confira se `statusLine` está no `settings.json`; rode o comando manualmente |
| Aparecem caracteres estranhos (`⎇`, `│`) | Use uma fonte/terminal com suporte a Unicode, ou troque o `separator` na configuração |
| Cores estranhas ou códigos `[38;5;…` | Defina `"color": false` ou `NO_COLOR=1` |
| `5h` / `7d` não aparecem | O Claude Code só envia esses dados quando disponíveis para o seu plano |
| `cache` não aparece | Só aparece depois da primeira resposta da sessão que use cache |
| macOS: "não pode ser aberto" | `xattr -d com.apple.quarantine ./claude-status-line` |
| `install` diz que já existe outra statusLine | Use `install --force` (cria backup) |

## Desenvolvimento

```sh
go vet ./...
go test ./...
go run . --demo
```

Os testes não tocam no seu `settings.json` (usam diretórios temporários via `CLAUDE_CONFIG_DIR`). O CI roda em Linux, macOS e Windows; ao criar uma tag `vX.Y.Z`, o GitHub Actions compila e publica os binários na página de Releases:

```sh
git tag v1.0.0 && git push origin v1.0.0
```

Para adicionar um segmento novo: implemente um método `segXxx` em `render.go`, registre o nome em `segment()` e em `allSegments` (`config.go`), e documente na tabela acima.

## Licença

[MIT](LICENSE)
