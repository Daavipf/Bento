package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/Daavipf/bentopacker/backend/internal/config"
	"github.com/Daavipf/bentopacker/backend/internal/formatter"
	"github.com/Daavipf/bentopacker/backend/internal/scanner"
	"github.com/Daavipf/bentopacker/backend/internal/server"
)

func main() {
	pathFlag := flag.String("path", ".", "Caminho do repositório alvo")
	formatFlag := flag.String("format", "xml", "Formato de saída: xml ou markdown")
	outFlag := flag.String("out", "", "Arquivo de saída (ex: context.xml). Se vazio, imprime no stdout")
	compressFlag := flag.Bool("compress", false, "Compacta linhas em branco e espaços à direita")
	hiddenFlag := flag.Bool("hidden", false, "Inclui arquivos ocultos")
	noGitignore := flag.Bool("no-gitignore", false, "Não aplica regras do .gitignore")
	ignoreFlag := flag.String("ignore", "", "Padrões extras separados por vírgula")
	maxSizeFlag := flag.Int64("max-size", 512, "Tamanho máximo por arquivo em KB")
	metaFlag := flag.Bool("meta", false, "Inclui descrições e símbolos extraídos na estrutura de diretórios")

	// Flags do modo Servidor Web
	serveFlag := flag.Bool("serve", false, "Inicia o servidor HTTP para a interface Web")
	portFlag := flag.Int("port", 8080, "Porta do servidor HTTP")

	flag.Parse()

	if *serveFlag {
		addr := fmt.Sprintf(":%d", *portFlag)
		log.Printf("RepoPacker API rodando em http://localhost%s (raiz padrão: %s)", addr, *pathFlag)
		if err := http.ListenAndServe(addr, server.NewRouter(*pathFlag)); err != nil {
			log.Fatal(err)
		}
		return
	}

	opts := config.DefaultOptions(*pathFlag)
	opts.Format = config.OutputFormat(strings.ToLower(*formatFlag))
	opts.CompressSpaces = *compressFlag
	opts.IncludeHidden = *hiddenFlag
	opts.RespectGitignore = !*noGitignore
	opts.MaxFileSizeKB = *maxSizeFlag
	opts.IncludeMetadata = *metaFlag

	if *ignoreFlag != "" {
		for _, item := range strings.Split(*ignoreFlag, ",") {
			if trimmed := strings.TrimSpace(item); trimmed != "" {
				opts.CustomIgnores = append(opts.CustomIgnores, trimmed)
			}
		}
	}

	res, err := scanner.Scan(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao escanear repositório: %v\n", err)
		os.Exit(1)
	}

	fmtr, err := formatter.GetFormatter(opts.Format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
		os.Exit(1)
	}

	output, err := fmtr.Format(res)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao formatar saída: %v\n", err)
		os.Exit(1)
	}

	if *outFlag != "" {
		if err := os.WriteFile(*outFlag, []byte(output), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao salvar arquivo: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Contexto gerado em %s (%d arquivos | ~%d tokens)\n", *outFlag, res.TotalFiles, res.EstimatedTkns)
		return
	}

	fmt.Print(output)
}
