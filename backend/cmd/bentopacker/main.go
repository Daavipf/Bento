package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/Daavipf/bentopacker/backend/internal/config"
	"github.com/Daavipf/bentopacker/backend/internal/formatter"
	"github.com/Daavipf/bentopacker/backend/internal/scanner"
	"github.com/Daavipf/bentopacker/backend/internal/server"
)

const version = "v1.0.0"

func main() {
	pathFlag := flag.String("path", ".", "Caminho do repositório alvo")
	formatFlag := flag.String("format", "xml", "Formato de saída: xml ou markdown")
	outFlag := flag.String("out", "", "Arquivo de saída CLI (ex: context.bento.xml)")
	stdoutFlag := flag.Bool("stdout", false, "Imprime o pacote no stdout (modo CLI)")
	compressFlag := flag.Bool("compress", false, "Compacta linhas em branco e espaços à direita")
	hiddenFlag := flag.Bool("hidden", false, "Inclui arquivos ocultos")
	noGitignore := flag.Bool("no-gitignore", false, "Não aplica regras do .gitignore")
	metaFlag := flag.Bool("meta", true, "Inclui descrições e símbolos na estrutura de diretórios")
	ignoreFlag := flag.String("ignore", "", "Padrões extras separados por vírgula")
	maxSizeFlag := flag.Int64("max-size", 512, "Tamanho máximo por arquivo em KB")

	// Flags do modo Web UI
	serveFlag := flag.Bool("serve", false, "Inicia o servidor HTTP com a Web UI embarcada")
	portFlag := flag.Int("port", 8080, "Porta do servidor HTTP")
	openFlag := flag.Bool("open", true, "Abre a Web UI automaticamente no navegador ao iniciar")

	flag.Parse()

	// Se -serve for passado OU nenhuma saída CLI (-out / -stdout) for solicitada, inicia a Web UI
	runWebServer := *serveFlag || (*outFlag == "" && !*stdoutFlag)

	if runWebServer {
		startWebServer(*pathFlag, *portFlag, *openFlag)
		return
	}

	// Modo CLI
	opts := config.DefaultOptions(*pathFlag)
	opts.Format = config.OutputFormat(strings.ToLower(*formatFlag))
	opts.CompressSpaces = *compressFlag
	opts.IncludeHidden = *hiddenFlag
	opts.RespectGitignore = !*noGitignore
	opts.IncludeMetadata = *metaFlag
	opts.MaxFileSizeKB = *maxSizeFlag

	if *ignoreFlag != "" {
		for _, item := range strings.Split(*ignoreFlag, ",") {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				opts.CustomIgnores = append(opts.CustomIgnores, trimmed)
			}
		}
	}

	res, err := scanner.Scan(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[ERRO] Falha ao escanear repositório: %v\n", err)
		os.Exit(1)
	}

	fmtr, err := formatter.GetFormatter(opts.Format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[ERRO] %v\n", err)
		os.Exit(1)
	}

	output, err := fmtr.Format(res)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[ERRO] Falha ao formatar saída: %v\n", err)
		os.Exit(1)
	}

	if *outFlag != "" {
		if err := os.WriteFile(*outFlag, []byte(output), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "[ERRO] Falha ao salvar arquivo: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("弁当 Bento %s | Pacote gerado em %s (%d arquivos | ~%d tokens)\n",
			version, *outFlag, res.TotalFiles, res.EstimatedTkns)
		return
	}

	fmt.Print(output)
}

func startWebServer(defaultRoot string, port int, autoOpen bool) {
	absRoot, err := filepath.Abs(defaultRoot)
	if err != nil {
		absRoot = defaultRoot
	}

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[ERRO] Não foi possível iniciar na porta %d (%v).\n", port, err)
		fmt.Fprintf(os.Stderr, "       Tente outra porta usando: bento -port 8081\n")
		os.Exit(1)
	}

	url := fmt.Sprintf("http://localhost:%d", port)

	fmt.Println("┌──────────────────────────────────────────────────────────────┐")
	fmt.Printf("│  弁当  BENTO — Repository Context Packer (%s)              │\n", version)
	fmt.Println("├──────────────────────────────────────────────────────────────┤")
	fmt.Printf("│  Status    : ● Online (Backend + Web UI Embarcada)           │\n")
	fmt.Printf("│  Web UI    : %-47s │\n", url)
	fmt.Printf("│  Diretório : %-47s │\n", truncatePath(absRoot, 47))
	fmt.Println("│  Encerrar  : Pressione Ctrl+C                                │")
	fmt.Println("└──────────────────────────────────────────────────────────────┘")
	fmt.Println()

	srv := &http.Server{
		Handler:           server.NewRouter(absRoot),
		ReadHeaderTimeout: 10 * time.Second,
	}

	if autoOpen {
		go func() {
			time.Sleep(300 * time.Millisecond)
			openBrowser(url)
		}()
	}

	// Captura Ctrl+C para encerramento limpo
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := srv.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "[ERRO] Servidor HTTP interrompido: %v\n", err)
			os.Exit(1)
		}
	}()

	<-stop
	fmt.Println("\n[STATUS] Encerrando servidor Bento...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	fmt.Println("[STATUS] Bento finalizado com sucesso.")
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		return
	}
	_ = cmd.Start()
}

func truncatePath(p string, max int) string {
	if len(p) <= max {
		return p
	}
	return "..." + p[len(p)-(max-3):]
}
