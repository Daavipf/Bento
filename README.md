# 弁当 Bento — Repository Context Packer

**Bento** é uma ferramenta para análise, filtragem e compactação de repositórios de código-fonte em formatos estruturados (**XML** e **Markdown**), otimizada para servir como contexto para Modelos de Linguagem (LLMs) durante o desenvolvimento assistido por IA.

Inspirado nas lancheiras japonesas compartimentalizadas (_bentō_), o projeto organiza cada diretório e arquivo do repositório em compartimentos isolados, leves e semanticamente delimitados, acompanhados da árvore arquitetural completa e estimativa de tokens.

---

## Funcionalidades

- **Dupla Interface (CLI + Web UI):**
  - **CLI nativa em Go:** Rápida, sem dependências externas em tempo de execução, ideal para pipelines, scripts ou redirecionamento direto para a área de transferência (`pbcopy` / `xclip` / `clip`).
  - **Interface Web (React + Vite + Tailwind):** Layout estilo _Bento Grid_ fixo na viewport (`100vh`) com rolagem independente por painel.
- **Filtragem Inteligente:**
  - Leitura nativa de regras do `.gitignore`.
  - Lista personalizável de padrões ignorados (ex.: `node_modules`, `vendor`, `dist`, lockfiles).
  - Detecção heurística de arquivos binários (amostragem de bytes nulos e validação UTF-8) e limite configurável de tamanho máximo por arquivo (`maxFileSizeKB`).
- **Seleção Granular de Compartimentos (Web UI):**
  - Árvore interativa com checkboxes por arquivo ou diretório inteiro.
  - Busca em tempo real por nome ou caminho completo com expansão automática das pastas correspondentes e seleção em lote dos resultados filtrados.
- **Formatação Otimizada para LLMs:**
  - **XML (`<bento_box>`):** Delimita cada arquivo em tags `<compartment>` utilizando blocos `<![CDATA[...]]>` para evitar a expansão de entidades XML (`&lt;`, `&amp;`), preservando a integridade do código e economizando tokens.
  - **Markdown:** Gera blocos de código com cercas dinâmicas (` ``` ` ou ` ```` `) para impedir que arquivos Markdown internos quebrem a formatação do pacote.
- **Otimização e Inspeção de Tokens:**
  - Compactação opcional de espaços em branco à direita e linhas em branco consecutivas.
  - Estimativa de tokens por arquivo individual e total do pacote.
  - Preview com numeração de linhas não-selecionável (`select-none`), alternância de quebra de linha (_word-wrap_), cópia com um clique e download direto (`.bento.xml` / `.bento.md`).

---

## Arquitetura e Decisões Técnicas

### 1. Estrutura Monorepo

O projeto é dividido em dois domínios desacoplados que compartilham contratos JSON bem definidos:

```text
bento/
├── Makefile
├── README.md
├── backend/                     # Core Engine, CLI e API REST em Go
│   ├── cmd/bento/main.go        # Ponto de entrada unificado (CLI & HTTP Server)
│   └── internal/
│       ├── config/              # Parâmetros e padrões de exclusão
│       ├── filter/              # Motor de .gitignore, globs e detecção de binários
│       ├── scanner/             # Travessia de diretórios, árvore ASCII e contagem de tokens
│       ├── formatter/           # Estratégias de serialização (XML e Markdown)
│       └── server/              # Endpoints REST (/api/info, /api/scan, /api/pack)
└── frontend/                    # Interface Web interativa
    └── src/
        ├── api/                 # Cliente HTTP com parsing defensivo
        └── components/          # FileTree, OptionsBar e OutputPreview

```

### 2. Principais Decisões Arquiteturais

- **Backend em Go (`io/fs` + `net/http` padrão):**
- Escolhido pela velocidade de I/O na travessia recursiva de árvores de arquivos (`filepath.WalkDir`), baixo consumo de memória e capacidade de compilar a CLI e o servidor da interface web em um único executável multiplataforma.
- Uso predominante da biblioteca padrão do Go, mantendo apenas `go-gitignore` como dependência externa para compatibilidade fiel com especificações Git.

- **Uso de `CDATA` no Formatador XML:**
- Modelos como Claude e GPT interpretam tags XML estruturadas com alta precisão. O encapsulamento do código-fonte em `<![CDATA[...]]>` evita o escape de caracteres especiais (`<`, `>`, `&`), reduzindo o desperdício de tokens e mantendo o código legível.

- **Separação entre `Scan` e `Pack`:**
- A rota `POST /api/scan` retorna apenas a árvore hierárquica e os metadados (tamanho e tokens estimados), permitindo que o usuário navegue e filtre compartimentos na interface antes ou durante a geração completa do payload via `POST /api/pack`.

- **Contratos Seguros entre Go e TypeScript:**
- Slices retornados pela API são sempre inicializados (evitando `null` no JSON) e o cliente frontend utiliza parsing defensivo para reportar falhas de rede ou portas ocupadas com clareza.

- **Viewport Fixa (_Bento Grid_):**
- A interface web trava a altura em `100vh` (`overflow-hidden`), isolando a rolagem dentro da árvore de arquivos e do painel de preview para que os controles de exportação e métricas de tokens permaneçam sempre acessíveis.

---

## Como Utilizar

### Pré-requisitos

- **Go** 1.22 ou superior
- **Node.js** 18+ e **npm** (apenas para rodar ou compilar a interface web)

---

### Modo 1: Interface de Linha de Comando (CLI)

Entre no diretório `backend` ou compile o binário:

```bash
cd backend
go mod tidy
go build -o ../bin/bento ./cmd/bento

```

#### Exemplos de uso via CLI:

```bash
# Gerar contexto XML do diretório atual e salvar em arquivo
./bin/bento -path . -format xml -out contexto.bento.xml

# Gerar contexto Markdown compactando espaços em branco
./bin/bento -path /caminho/do/projeto -format markdown -compress -out contexto.bento.md

# Ignorar padrões adicionais e limitar arquivos a 256 KB
./bin/bento -path . -ignore "*.test.ts,fixtures,docs" -max-size 256 -out contexto.xml

# Enviar diretamente para o clipboard (macOS / Linux / Windows)
./bin/bento -path . -format xml | pbcopy        # macOS
./bin/bento -path . -format xml | xclip -sel c  # Linux
./bin/bento -path . -format xml | clip          # Windows

```

#### Flags disponíveis na CLI:

| Flag            | Padrão  | Descrição                                                   |
| --------------- | ------- | ----------------------------------------------------------- |
| `-path`         | `.`     | Caminho local do repositório a ser empacotado               |
| `-format`       | `xml`   | Formato de saída (`xml` ou `markdown`)                      |
| `-out`          | `""`    | Arquivo de destino. Se omitido, imprime no `stdout`         |
| `-compress`     | `false` | Remove espaços à direita e reduz linhas em branco múltiplas |
| `-hidden`       | `false` | Inclui arquivos e diretórios ocultos (iniciados com `.`)    |
| `-no-gitignore` | `false` | Desativa a leitura automática do `.gitignore`               |
| `-ignore`       | `""`    | Lista extra de padrões ignorados separados por vírgula      |
| `-max-size`     | `512`   | Tamanho máximo permitido por arquivo em KB                  |
| `-serve`        | `false` | Inicia o servidor HTTP para a interface web                 |
| `-port`         | `8080`  | Porta utilizada pelo servidor HTTP                          |

---

### Modo 2: Interface Web (React + Vite)

1. **Inicie o servidor Backend (Terminal 1):**

```bash
cd backend
go run ./cmd/bento -serve -port 8081

```

_(Certifique-se de que a porta configurada no `frontend/vite.config.ts` corresponde à porta informada em `-port`.)_ 2. **Inicie o Frontend (Terminal 2):**

```bash
cd frontend
npm install
npm run dev

```

3. **Acesse no navegador:**
   Abra `http://localhost:5173`.

- Informe o caminho absoluto ou relativo do repositório na barra superior e pressione **Enter** (ou clique em **Escanear**).
- Utilize a barra de busca lateral para filtrar arquivos e marque/desmarque os compartimentos desejados.
- Ajuste o formato (`XML` ou `Markdown`) e clique em **Empacotar** para copiar ou baixar o contexto gerado.
