import React, { useEffect, useState } from "react";
import { FolderSearch, RefreshCw, Sparkles, AlertCircle } from "lucide-react";
import { fetchDefaultInfo, packRepository, scanRepository } from "./api/bentoApi";
import { FileTree } from "./components/FileTree";
import { OptionsBar } from "./components/OptionsBar";
import { OutputPreview } from "./components/OutputPreview";
import { type OutputFormat, type PackOptions, type ScanResult } from "./types";

export function App() {
  const [rootPath, setRootPath] = useState(".");
  const [activeScannedPath, setActiveScannedPath] = useState<string | null>(null);

  const [format, setFormat] = useState<OutputFormat>("xml");
  const [compressSpaces, setCompressSpaces] = useState(false);
  const [includeHidden, setIncludeHidden] = useState(false);
  const [respectGitignore, setRespectGitignore] = useState(true);
  const [stripComments, setStripComments] = useState(false);
  const [maxFileSizeKB, setMaxFileSizeKB] = useState(512);
  const [customIgnoreText, setCustomIgnoreText] = useState("node_modules, .git, dist, build, vendor");

  const [scanData, setScanData] = useState<ScanResult | null>(null);
  const [selectedPaths, setSelectedPaths] = useState<Set<string>>(new Set());
  const [packedContent, setPackedContent] = useState("");
  const [packedMeta, setPackedMeta] = useState<ScanResult | null>(null);
  const [scanning, setScanning] = useState(false);
  const [packing, setPacking] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const buildOptions = (targetPath: string, pathsOverride?: string[]): PackOptions => ({
    rootPath: targetPath,
    format,
    includeHidden,
    respectGitignore,
    stripComments,
    compressSpaces,
    maxFileSizeKB,
    customIgnores: customIgnoreText
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean),
    selectedPaths: pathsOverride ?? Array.from(selectedPaths),
  });

  // Disparado APENAS inicialmente ou ao clicar em "Escanear" / pressionar Enter
  const handleScan = async (targetPath = rootPath) => {
    const cleanPath = targetPath.trim();
    if (!cleanPath) {
      setError("Informe o caminho completo de um diretório válido.");
      return;
    }

    setScanning(true);
    setError(null);
    try {
      const opts = buildOptions(cleanPath, []);
      const res = await scanRepository(opts);

      const safeFiles = Array.isArray(res?.files) ? res.files : [];
      const safeRes: ScanResult = {
        ...res,
        files: safeFiles,
        totalFiles: res?.totalFiles ?? safeFiles.length,
        estimatedTokens: res?.estimatedTokens ?? 0,
      };

      setScanData(safeRes);
      const allPaths = new Set(safeFiles.map((f) => f.path));
      setSelectedPaths(allPaths);
      setActiveScannedPath(cleanPath);
    } catch (err: any) {
      setError(err?.message || "Erro inesperado ao escanear o diretório.");
    } finally {
      setScanning(false);
    }
  };

  // Carga inicial
  useEffect(() => {
    fetchDefaultInfo()
      .then((info) => {
        setRootPath(info.defaultPath);
        handleScan(info.defaultPath);
      })
      .catch(() => handleScan("."));
  }, []);

  // Atualização em tempo real ao marcar/desmarcar arquivos ou trocar XML/Markdown
  useEffect(() => {
    if (!activeScannedPath || !scanData) return;

    // Se todos os arquivos foram desmarcados, limpa imediatamente sem chamar a API
    if (selectedPaths.size === 0) {
      setPackedContent("");
      setPackedMeta({
        ...scanData,
        files: [],
        totalFiles: 0,
        totalBytes: 0,
        estimatedTokens: 0,
      });
      return;
    }

    let cancelled = false;
    const timer = setTimeout(async () => {
      setPacking(true);
      setError(null);
      try {
        const opts = buildOptions(activeScannedPath, Array.from(selectedPaths));
        const packed = await packRepository(opts);
        if (!cancelled) {
          setPackedContent(packed?.content ?? "");
          setPackedMeta(packed?.meta ?? null);
        }
      } catch (err: any) {
        if (!cancelled) {
          setError(err?.message || "Erro ao atualizar pacote.");
        }
      } finally {
        if (!cancelled) {
          setPacking(false);
        }
      }
    }, 120);

    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [activeScannedPath, scanData, selectedPaths, format, compressSpaces, stripComments]);

  const togglePaths = (paths: string[], checked: boolean) => {
    setSelectedPaths((prev) => {
      const next = new Set(prev);
      paths.forEach((p) => (checked ? next.add(p) : next.delete(p)));
      return next;
    });
  };

  const isLoading = scanning || packing;

  return (
    <div className="h-screen overflow-hidden bg-slate-950 text-slate-100 flex flex-col p-4 gap-4">
      {/* Header Bento fixo */}
      <header className="shrink-0 flex flex-wrap items-center justify-between gap-4 bg-slate-900 border border-slate-800 rounded-xl px-5 py-3.5">
        <div className="flex items-center gap-3">
          <div className="w-9 h-9 rounded-lg bg-amber-500/15 border border-amber-500/30 flex items-center justify-center text-amber-400 font-bold text-lg">
            弁当
          </div>
          <div>
            <h1 className="font-semibold text-base tracking-tight text-slate-100">
              Bento <span className="text-xs font-normal text-slate-400">Repository Context Packer</span>
            </h1>
            <p className="text-xs text-slate-400">
              Compartimentalize arquitetura e código-fonte em XML ou Markdown para IA
            </p>
          </div>
        </div>

        {/* Barra de Caminho (atualiza apenas ao clicar em Escanear ou Enter) */}
        <div className="flex items-center gap-2 flex-1 max-w-2xl">
          <div className="relative flex-1">
            <FolderSearch size={16} className="absolute left-3 top-2.5 text-slate-400" />
            <input
              type="text"
              value={rootPath}
              onChange={(e) => setRootPath(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  handleScan();
                }
              }}
              placeholder="Ex: C:\projetos\meu-repo ou /home/usuario/meu-repo"
              className="w-full pl-9 pr-3 py-1.5 text-sm bg-slate-950 border border-slate-700 rounded-lg focus:outline-none focus:border-amber-500 font-mono"
            />
          </div>
          <button
            type="button"
            onClick={() => handleScan()}
            disabled={scanning}
            className="flex items-center gap-1.5 px-4 py-1.5 text-sm font-medium rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 disabled:opacity-50 transition"
          >
            <RefreshCw size={14} className={scanning ? "animate-spin" : ""} />
            Escanear
          </button>
        </div>
      </header>

      {error && (
        <div className="shrink-0 flex items-center gap-2 px-4 py-2.5 rounded-xl bg-red-950/60 border border-red-800 text-red-200 text-sm">
          <AlertCircle size={16} />
          <span>{error}</span>
        </div>
      )}

      {/* Bento Grid Principal */}
      <main className="grid grid-cols-1 lg:grid-cols-12 gap-4 flex-1 min-h-0 overflow-hidden">
        {/* Coluna Esquerda: Opções fixas + Árvore com scroll próprio */}
        <div className="lg:col-span-4 flex flex-col gap-4 h-full min-h-0">
          <div className="shrink-0">
            <OptionsBar
              format={format}
              onFormatChange={setFormat}
              respectGitignore={respectGitignore}
              onRespectGitignoreChange={setRespectGitignore}
              compressSpaces={compressSpaces}
              onCompressSpacesChange={setCompressSpaces}
              includeHidden={includeHidden}
              onIncludeHiddenChange={setIncludeHidden}
              stripComments={stripComments}
              onStripCommentsChange={setStripComments}
              maxFileSizeKB={maxFileSizeKB}
              onMaxFileSizeKBChange={setMaxFileSizeKB}
              customIgnoreText={customIgnoreText}
              onCustomIgnoreTextChange={setCustomIgnoreText}
            />
          </div>

          <section className="flex-1 min-h-0 bg-slate-900 border border-slate-800 rounded-xl p-4 flex flex-col">
            <div className="shrink-0 flex items-center justify-between mb-2 pb-2 border-b border-slate-800">
              <span className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                Compartimentos ({selectedPaths.size}/{scanData?.totalFiles ?? 0})
              </span>
              {scanData && scanData.files.length > 0 && (
                <button
                  type="button"
                  onClick={() =>
                    setSelectedPaths(
                      selectedPaths.size === scanData.files.length
                        ? new Set()
                        : new Set(scanData.files.map((f) => f.path)),
                    )
                  }
                  className="text-xs text-amber-400 hover:underline"
                >
                  {selectedPaths.size === scanData.files.length ? "Desmarcar todos" : "Selecionar todos"}
                </button>
              )}
            </div>

            <div className="flex-1 min-h-0">
              {scanData?.tree ? (
                <FileTree node={scanData.tree} selectedPaths={selectedPaths} onTogglePaths={togglePaths} />
              ) : (
                <p className="text-xs text-slate-500 py-4 text-center">Nenhum arquivo carregado.</p>
              )}
            </div>
          </section>
        </div>

        {/* Coluna Direita: Preview fixo na tela com scroll interno */}
        <div className="lg:col-span-8 h-full min-h-0">
          <OutputPreview content={packedContent} meta={packedMeta} format={format} loading={isLoading} />
        </div>
      </main>
    </div>
  );
}

export default App;
