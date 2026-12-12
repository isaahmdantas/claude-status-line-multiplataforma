# claude-status-line

Barra de status para o [Claude Code](https://claude.com/claude-code) que funciona em **Windows, macOS e Linux**. É um único executável, sem dependências (não precisa de Node, Python nem .NET).

[English version](README.en.md)

```
meu-projeto │ ⎇ main │ Opus 5.5 │ ctx 42% ███░░░ 83.5k/200k │ cache 42.5k expira 3m20s │ 5h 23% reseta 2h10m │ 7d 61% reseta 3d0h │ $1.23 │ $2.46/h │ ↓ 182k ↑ 41.5k
```

| Segmento | O que mostra |
|---|---|
| `dir` | Pasta de trabalho (só o nome, ou o caminho completo com `~`) |
| `git` | Branch atual (hash curto em HEAD destacado), `↑N` commits a enviar e `↓N` a baixar do remote (ex.: `⎇ main ↑2 ↓1`); `*` se houver alterações (opcional) |
| `model` | Modelo em uso, colorido por família (Opus / Sonnet / Haiku) |
| `ctx` | % da janela de contexto usada, barra de progresso e tokens usados/janela (ex.: `ctx 13% █░░░░░ 132.8k/1M`). Verde até 50%, amarelo até 80%, vermelho acima |
| `cache` | Tokens no *prompt cache* e **quanto tempo falta para ele expirar**. Fica amarelo no último minuto e, ao expirar, aparece em **vermelho e negrito** (`⚠ expirado`): a próxima mensagem vai custar mais |
| `five_hour` | Uso do limite de 5 horas e tempo até o reset |
| `seven_day` | Uso do limite semanal (7 dias) e tempo até o reset |
| `cost` | Custo acumulado da sessão em USD |
| `cost_rate` | Custo por hora (`$2.46/h`), calculado sobre a duração total da sessão (inclui pausas); só aparece depois de 1 minuto |
| `tokens` | Tokens de entrada (`↓`) e saída (`↑`) acumulados na sessão |
| `duration` | Duração da sessão |
| `lines` | Linhas adicionadas / removidas na sessão |
| `version` | Versão do Claude Code |
| `width` | Diagnóstico: largura do terminal detectada (`↔ 120`). Veja [Modo responsivo](#modo-responsivo-adapta-se-ao-tamanho-do-terminal) |

Por padrão aparecem `dir`, `git`, `model`, `ctx`, `cache`, `five_hour`, `seven_day`, `cost`, `cost_rate` e `tokens`; `duration`, `lines` e `version` são extras que você ativa na configuração. Você escolhe quais segmentos aparecem e em que ordem. Segmentos cujo dado não existe (por exemplo limites de uso, quando o seu plano não os informa) simplesmente não aparecem.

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

> **macOS:** se aparecer o aviso *"A Apple não pôde verificar…"*, veja [a solução abaixo](#macos-aviso-a-apple-não-pôde-verificar). Resumo: `xattr -d com.apple.quarantine ./claude-status-line`.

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

### macOS: aviso "A Apple não pôde verificar…"

Ao abrir ou instalar o binário baixado, o macOS pode mostrar:

> *A Apple não pôde verificar se o item "claude-status-line" está livre de malware capaz de danificar o Mac ou comprometer sua privacidade.*

**Isso é esperado e não indica problema no programa.** O macOS marca todo arquivo baixado pelo navegador como "em quarentena" e só deixa abrir sem aviso o que é assinado e notarizado pela Apple (o que exige uma conta Apple Developer paga). Este projeto é de código aberto, então você pode conferir o código e o `checksums.txt` do release. Escolha **uma** das opções abaixo.

**Opção 1: Terminal (mais rápida)**

Na pasta onde você extraiu o arquivo:

```sh
xattr -d com.apple.quarantine ./claude-status-line
./claude-status-line install
```

Se o aviso persistir (ou o `xattr` reclamar), remova a marca de tudo que foi extraído:

```sh
xattr -cr .
```

**Opção 2: Ajustes do Sistema (sem Terminal)**

1. Tente abrir/executar o `claude-status-line` uma vez, para o macOS registrar o bloqueio e fechar o aviso.
2. Abra **Ajustes do Sistema → Privacidade e Segurança**.
3. Role até a seção **Segurança**. Você verá a mensagem de que `claude-status-line` foi bloqueado: clique em **Abrir Mesmo Assim** e confirme com sua senha ou Touch ID.
4. Rode `./claude-status-line install` novamente e confirme se o macOS perguntar.

> Em versões antigas do macOS, o caminho é **Preferências do Sistema → Segurança e Privacidade → Geral → Abrir Mesmo Assim**.

**Opção 3: baixar pelo Terminal (não gera o aviso)**

Arquivos baixados com `curl` não recebem a marca de quarentena. Troque `v1.0.0` pela versão desejada e use `darwin_amd64` se o seu Mac for Intel (`uname -m` mostra `x86_64`):

```sh
curl -LO https://github.com/isaahmdantas/claude-status-line-multiplataforma/releases/download/v1.0.0/claude-status-line_v1.0.0_darwin_arm64.tar.gz
tar -xzf claude-status-line_v1.0.0_darwin_arm64.tar.gz
./claude-status-line install
```

O `install` já remove a quarentena da cópia que coloca em `~/.claude/claude-status-line/`, então depois de instalado o Claude Code a executa sem aviso. Terminou a instalação? Pode apagar o `.tar.gz` e a pasta extraída: o programa fica em `~/.claude/claude-status-line/`.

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

### Atualizar

> **Dica: o comando não é encontrado?** O instalador coloca o programa em `~/.claude/claude-status-line/`, que não está no `PATH`. Nos exemplos abaixo, use o caminho completo (macOS/Linux: `~/.claude/claude-status-line/claude-status-line`; Windows: `%USERPROFILE%\.claude\claude-status-line\claude-status-line.exe`) ou crie um atalho:
>
> ```sh
> # macOS (zsh)
> echo "alias claude-status-line='~/.claude/claude-status-line/claude-status-line'" >> ~/.zshrc && source ~/.zshrc
> # Linux (bash)
> echo "alias claude-status-line='~/.claude/claude-status-line/claude-status-line'" >> ~/.bashrc && source ~/.bashrc
> ```

```sh
claude-status-line update --check   # só verifica se existe versão nova
claude-status-line update           # baixa e instala a última versão
```

O comando consulta o último release no GitHub, baixa o pacote do seu sistema, **confere o SHA-256** com o `checksums.txt` do release e substitui o binário instalado em `~/.claude/claude-status-line/`. Seu `settings.json` e sua configuração não são alterados, e a nova versão passa a valer na próxima atualização da barra (não precisa reiniciar o Claude Code). Se a verificação do checksum falhar, nada é alterado. Use `update --force` para reinstalar a versão atual.

Detalhes:

- o `update` exige que a ferramenta já esteja instalada (`install`);
- no macOS, o binário baixado pelo `update` não recebe a marca de quarentena, então **não** aparece o aviso do Gatekeeper;
- no Windows pode sobrar um arquivo `claude-status-line.exe.old` (o executável em uso não pode ser apagado); ele é removido na próxima atualização.

> **Quem está na v1.0.0:** o comando `update` existe a partir da v1.1.0. Nessa transição, atualize manualmente uma única vez: baixe o pacote novo na página de [Releases](../../releases), extraia e rode `./claude-status-line install` (ele substitui o binário instalado e mantém suas configurações). Depois disso, use sempre `update`.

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
  "segments": ["dir", "git", "model", "ctx", "cache", "five_hour", "seven_day", "cost", "cost_rate", "tokens"],
  "separator": " │ ",
  "language": "pt-BR",
  "cache_ttl_seconds": 300,
  "dir_style": "base",
  "ctx_style": "full",
  "responsive": true,
  "git_ahead_behind": true,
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
| `ctx_style` | `"full"`, `"compact"` | `"full"` | `full`: porcentagem + barra + tokens (`13% █░░░░░ 132.8k/1M`); `compact`: só a porcentagem |
| `git_ahead_behind` | `true`, `false` | `true` | Mostra `↑N`/`↓N` ao lado da branch (só se ela tiver upstream). Executa `git status` a cada atualização (limite de 0,8 s); desligue em repositórios muito grandes |
| `git_dirty` | `true`, `false` | `false` | Mostra `*` quando há alterações. Executa `git status` a cada atualização (limite de 0,8 s); deixe desligado em repositórios muito grandes |

> **Atualizou de uma versão anterior e tem um arquivo de configuração?** Os segmentos novos (`cost_rate`, `tokens`) só aparecem se estiverem na sua lista `segments`; basta acrescentá-los. Sem arquivo de configuração, eles já aparecem por padrão.

### Modo responsivo (adapta-se ao tamanho do terminal)

A linha completa tem cerca de 160 colunas. Para não ser cortada em terminais menores, o programa descobre a largura do terminal e **adapta a linha**, nesta ordem:

1. **reduz os detalhes**: tira os tokens do `ctx` (`83.5k/200k`) e do `cache`, e o tempo de reset dos limites;
2. **simplifica o `ctx`** para só a porcentagem;
3. **descarta segmentos**, dos menos aos mais importantes: `version`, `lines`, `duration`, `tokens`, `cost_rate`, `seven_day`, `five_hour`, `cost`, `cache`, `git`, `dir`, `ctx`. O modelo é o último a ficar;
4. como último recurso, corta o texto com `…`.

Exemplo (o mesmo dado em larguras diferentes):

```
200 colunas: meu-projeto │ Opus 5.5 │ ctx 42% ███░░░ 83.5k/200k │ cache 42.5k expira 4m59s │ 5h 23% reseta 2h09m │ 7d 61% reseta 2d23h │ $1.23 │ $2.46/h │ ↓ 182k ↑ 41.5k
110 colunas: meu-projeto │ Opus 5.5 │ ctx 42% │ cache expira 5m00s │ 5h 23% │ 7d 61% │ $1.23 │ $2.46/h │ ↓ 182k ↑ 41.5k
 70 colunas: meu-projeto │ Opus 5.5 │ ctx 42% │ cache expira 5m00s │ $1.23
 30 colunas: Opus 5.5 │ ctx 42%
```

Ao redimensionar a janela, a linha se ajusta na próxima atualização da barra.

**Como a largura é descoberta.** O Claude Code não informa a largura ao programa, então ele consulta o terminal diretamente (`/dev/tty` no macOS/Linux, `CONOUT$` no Windows), com a variável `COLUMNS` como alternativa. É reservada uma margem de 6 colunas (`width_margin`), porque o Claude Code usa parte da linha. Se a largura não puder ser descoberta, a linha **não é alterada** (comportamento anterior).

**Conferir se está funcionando no seu terminal:**

```sh
~/.claude/claude-status-line/claude-status-line --width
# largura do terminal: 120 colunas (fonte: terminal de controle)
```

Para confirmar que a detecção também funciona *dentro* do Claude Code, adicione temporariamente o segmento `"width"` à lista `segments`: a barra passa a mostrar `↔ 120`. Se aparecer `↔ ?`, a largura não foi detectada ali; nesse caso defina `max_width` manualmente.

Ajustes (todos opcionais, no JSON de configuração):

| Campo | Padrão | O que faz |
|---|---|---|
| `responsive` | `true` | `false` desliga a adaptação |
| `max_width` | `0` (detectar) | Fixa a largura máxima em colunas (sem margem). Também pode ser feita com a variável `CLAUDE_STATUS_LINE_WIDTH` |
| `width_margin` | `6` | Colunas reservadas ao usar a largura detectada. Aumente se a linha ainda estiver sendo cortada pelo Claude Code; diminua para aproveitar mais espaço |

Para testar como a linha fica em outra largura: `CLAUDE_STATUS_LINE_WIDTH=80 claude-status-line --demo`.

### Variáveis de ambiente

| Variável | Efeito |
|---|---|
| `CLAUDE_STATUS_LINE_CONFIG` | Caminho alternativo do arquivo de configuração |
| `CLAUDE_STATUS_LINE_LANG` | Força o idioma (`pt-BR` ou `en`) |
| `CLAUDE_STATUS_LINE_WIDTH` | Força a largura em colunas (para testes ou quando a detecção não funciona) |
| `CLAUDE_CONFIG_DIR` | Diretório de configuração do Claude Code (padrão `~/.claude`) |
| `NO_COLOR` | Desativa as cores |

Exemplo de linha enxuta:

```json
{ "segments": ["dir", "git", "model", "ctx", "cost"], "separator": " · " }
```

## Como funciona

O Claude Code executa o comando configurado em `statusLine` sempre que a interface é atualizada, enviando um JSON por **stdin** (modelo, pasta, uso de contexto, custo, limites…). O texto impresso em **stdout** vira a barra de status. Este programa só lê o JSON, monta a linha e imprime. A barra em si nunca usa a rede (só o comando `update`, quando você o executa, consulta o GitHub) e **nunca falha**: se a entrada for inválida, imprime uma linha mínima para não atrapalhar sua sessão.

Para testar manualmente:

```sh
echo '{"model":{"display_name":"Opus"},"context_window":{"used_percentage":42}}' | claude-status-line
```

### O contador do cache

O prompt cache da Anthropic expira se ficar um tempo sem uso (5 minutos por padrão). O Claude Code não informa esse prazo, então o programa o **infere**: guarda, por sessão, quantos tokens estavam em cache; quando esse número muda, houve uma nova chamada à API e o relógio reinicia. O estado fica em `~/.claude/claude-status-line-cache-state.json` (entradas com mais de 24 h são descartadas).

Dois detalhes:

- o contador só atualiza quando o Claude Code redesenha a barra, então ele não é um cronômetro ao vivo;
- depois de `⚠ expirado`, a próxima mensagem reconstrói o cache (e custa mais tokens), por isso vale ficar de olho se você costuma deixar a sessão parada.

## Solução de problemas

| Sintoma | O que verificar |
|---|---|
| A linha é cortada ou quebra no terminal | Veja o [Modo responsivo](#modo-responsivo-adapta-se-ao-tamanho-do-terminal): rode `--width`, use o segmento `width` e ajuste `width_margin` ou `max_width` |
| A barra não aparece | Reinicie o Claude Code; confira se `statusLine` está no `settings.json`; rode o comando manualmente |
| Aparecem caracteres estranhos (`⎇`, `│`) | Use uma fonte/terminal com suporte a Unicode, ou troque o `separator` na configuração |
| Cores estranhas ou códigos `[38;5;…` | Defina `"color": false` ou `NO_COLOR=1` |
| `5h` / `7d` não aparecem | O Claude Code só envia esses dados quando disponíveis para o seu plano |
| `cache` não aparece | Só aparece depois da primeira resposta da sessão que use cache |
| macOS: "A Apple não pôde verificar…" | Veja [a seção do macOS](#macos-aviso-a-apple-não-pôde-verificar) (3 opções) |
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
