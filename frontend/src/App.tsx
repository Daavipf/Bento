import React, { useEffect, useState } from "react";
import { FolderSearch, RefreshCw, Sparkles, AlertCircle } from "lucide-react";
import { fetchDefaultInfo, packRepository, scanRepository } from "./api/bentoApi";
import { FileTree } from "./components/FileTree";
import { OutputPreview } from "./components/OutputPreview";
import { OptionsBar } from "./components/OptionsBar";
import { type OutputFormat, type PackOptions, type ScanResult } from "./types";

export function App() {
  const [rootPath, setRootPath] = useState(".");
  const [format, setFormat] = useState<OutputFormat>("xml");
  const [compressSpaces, setCompressSpaces] = useState(false);
  const [includeHidden, setIncludeHidden] = useState(false);
  const [respectGitignore, setRespectGitignore] = useState(true);
  const [customIgnoreText, setCustomIgnoreText] = useState("node_modules, .git, dist, build, vendor");

  const [scanData, setScanData] = useState<ScanResult | null>(null);
  const [selectedPaths, setSelectedPaths] = useState<Set<string>>(new Set());
  const [packedContent, setPackedContent] = useState("");
  const [packedMeta, setPackedMeta] = useState<ScanResult | null>(null);
  const [stripComments, setStripComments] = useState(false);
  const [maxFileSizeKB, setMaxFileSizeKB] = useState(512);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const buildOptions = (pathsOverride?: string[]): PackOptions => ({
    rootPath,
    format,
    includeHidden,
    respectGitignore,
    stripComments: false,
    compressSpaces,
    maxFileSizeKB: 512,
    customIgnores: customIgnoreText
      .split(",")
      .map((s) => s.trim())
      .filter(Boolean),
    selectedPaths: pathsOverride ?? Array.from(selectedPaths),
  });

  const handleScan = async (targetPath = rootPath) => {
    const cleanPath = targetPath.trim();
    if (!cleanPath) {
      setError("Informe o caminho completo de um diretório válido.");
      return;
    }

    setLoading(true);
    setError(null);
    try {
      const opts = { ...buildOptions([]), rootPath: cleanPath };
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

      if (safeFiles.length === 0) {
        setPackedContent("");
        setPackedMeta(safeRes);
        return;
      }

      const packed = await packRepository({
        ...opts,
        selectedPaths: Array.from(allPaths),
      });
      setPackedContent(packed?.content ?? "");
      setPackedMeta(packed?.meta ?? safeRes);
    } catch (err: any) {
      setError(err?.message || "Erro inesperado ao escanear o diretório.");
    } finally {
      setLoading(false);
    }
  };

  const handlePack = async () => {
    setLoading(true);
    setError(null);
    try {
      const packed = await packRepository(buildOptions());
      setPackedContent(packed.content);
      setPackedMeta(packed.meta);
    } catch (err: any) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchDefaultInfo()
      .then((info) => {
        setRootPath(info.defaultPath);
        handleScan(info.defaultPath);
      })
      .catch(() => handleScan("."));
  }, []);

  const togglePaths = (paths: string[], checked: boolean) => {
    setSelectedPaths((prev) => {
      const next = new Set(prev);
      paths.forEach((p) => (checked ? next.add(p) : next.delete(p)));
      return next;
    });
  };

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

        {/* Barra de Caminho */}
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
            disabled={loading}
            className="flex items-center gap-1.5 px-3.5 py-1.5 text-sm font-medium rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 transition"
          >
            <RefreshCw size={14} className={loading ? "animate-spin" : ""} />
            Escanear
          </button>
          <button
            type="button"
            onClick={handlePack}
            disabled={loading}
            className="flex items-center gap-1.5 px-4 py-1.5 text-sm font-medium rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 transition"
          >
            <Sparkles size={14} />
            Empacotar
          </button>
        </div>
      </header>

      {error && (
        <div className="shrink-0 flex items-center gap-2 px-4 py-2.5 rounded-xl bg-red-950/60 border border-red-800 text-red-200 text-sm">
          <AlertCircle size={16} />
          <span>{error}</span>
        </div>
      )}

      {/* Bento Grid Principal travado na altura restante */}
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
              {scanData && (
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
          <OutputPreview content={packedContent} meta={packedMeta} format={format} loading={loading} />
        </div>
      </main>
    </div>
  );
}

export default App;
