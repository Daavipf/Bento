import React, { useMemo, useState } from "react";
import { Copy, Check, Download, Package, ListOrdered, WrapText } from "lucide-react";
import { type OutputFormat, type ScanResult } from "../types";

interface OutputPreviewProps {
  content: string;
  meta: ScanResult | null;
  format: OutputFormat;
  loading: boolean;
}

export const OutputPreview: React.FC<OutputPreviewProps> = ({ content, meta, format, loading }) => {
  const [copied, setCopied] = useState(false);
  const [showLineNumbers, setShowLineNumbers] = useState(true);
  const [wordWrap, setWordWrap] = useState(true);

  const lines = useMemo(() => {
    if (!content) return [];
    return content.split("\n");
  }, [content]);

  const totalLines = lines.length;

  const handleCopy = async () => {
    if (!content) return;
    await navigator.clipboard.writeText(content);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handleDownload = () => {
    if (!content || !meta) return;
    const ext = format === "xml" ? "xml" : "md";
    const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${meta.rootName}.bento.${ext}`;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="flex flex-col h-full min-h-0 bg-slate-900 border border-slate-800 rounded-xl overflow-hidden">
      {/* Cabeçalho fixo dentro do card */}
      <div className="shrink-0 flex flex-wrap items-center justify-between gap-2 px-4 py-3 border-b border-slate-800 bg-slate-900/95">
        <div className="flex items-center gap-3 min-w-0">
          <Package size={18} className="text-amber-400 shrink-0" />
          <span className="font-medium text-slate-200 truncate">Bento Box ({format.toUpperCase()})</span>
          {meta && (
            <div className="flex items-center gap-2 text-xs shrink-0">
              <span className="px-2 py-0.5 rounded-full bg-slate-800 text-slate-300">
                {meta.totalFiles} {meta.totalFiles === 1 ? "arquivo" : "arquivos"}
              </span>
              <span className="px-2 py-0.5 rounded-full bg-slate-800 text-slate-300 font-mono">
                {totalLines.toLocaleString()} {totalLines === 1 ? "linha" : "linhas"}
              </span>
              <span className="px-2 py-0.5 rounded-full bg-amber-500/10 text-amber-400 font-mono">
                ~{meta.estimatedTokens.toLocaleString()} tokens
              </span>
            </div>
          )}
        </div>

        {/* Controles de visualização e exportação */}
        <div className="flex items-center gap-2 shrink-0">
          <div className="inline-flex items-center rounded-lg bg-slate-950 p-0.5 gap-1 border border-slate-800">
            <button
              type="button"
              onClick={() => setShowLineNumbers((prev) => !prev)}
              disabled={!content || loading}
              title="Alternar numeração de linhas"
              aria-pressed={showLineNumbers}
              className={`flex items-center gap-1 px-2.5 py-1 text-xs font-medium rounded-md transition disabled:opacity-40 ${
                showLineNumbers ? "bg-slate-800 text-amber-400" : "text-slate-400 hover:text-slate-200"
              }`}
            >
              <ListOrdered size={14} />
            </button>

            <button
              type="button"
              onClick={() => setWordWrap((prev) => !prev)}
              disabled={!content || loading}
              title="Alternar quebra de linha (word-wrap)"
              aria-pressed={wordWrap}
              className={`flex items-center gap-1 px-2.5 py-1 text-xs font-medium rounded-md transition disabled:opacity-40 ${
                wordWrap ? "bg-slate-800 text-amber-400" : "text-slate-400 hover:text-slate-200"
              }`}
            >
              <WrapText size={14} />
            </button>
          </div>

          <div className="h-4 w-px bg-slate-800" />

          <button
            type="button"
            onClick={handleCopy}
            disabled={!content || loading}
            className="flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 disabled:opacity-40 transition"
          >
            {copied ? <Check size={14} className="text-emerald-400" /> : <Copy size={14} />}
            {copied ? "Copiado!" : "Copiar Contexto"}
          </button>

          <button
            type="button"
            onClick={handleDownload}
            disabled={!content || loading}
            className="flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg bg-amber-500 hover:bg-amber-400 text-slate-950 disabled:opacity-40 transition"
          >
            <Download size={14} />
            Baixar .{format === "xml" ? "xml" : "md"}
          </button>
        </div>
      </div>

      {/* Área de código com scroll interno independente */}
      <div className="flex-1 min-h-0 overflow-y-auto overflow-x-auto bg-slate-950 font-mono text-xs text-slate-300 leading-relaxed">
        {loading ? (
          <div className="flex items-center justify-center h-full text-slate-400 p-4">
            Atualizando compartimentos do Bento...
          </div>
        ) : !content ? (
          <div className="flex items-center justify-center h-full text-slate-500 p-4">
            Nenhum compartimento selecionado. Marque arquivos na árvore lateral para gerar o contexto.
          </div>
        ) : showLineNumbers ? (
          <div className="py-3 min-w-full inline-block">
            {lines.map((line, index) => (
              <div key={index} className="flex hover:bg-slate-900/70 px-4 group">
                <span className="w-12 shrink-0 pr-4 text-right text-slate-600 group-hover:text-slate-400 select-none">
                  {index + 1}
                </span>
                <span className={`flex-1 min-w-0 ${wordWrap ? "whitespace-pre-wrap break-words" : "whitespace-pre"}`}>
                  {line || " "}
                </span>
              </div>
            ))}
          </div>
        ) : (
          <pre className={`p-4 ${wordWrap ? "whitespace-pre-wrap break-words" : "whitespace-pre"}`}>{content}</pre>
        )}
      </div>
    </div>
  );
};
