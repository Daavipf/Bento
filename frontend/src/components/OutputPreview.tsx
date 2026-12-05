import React, { useState } from "react";
import { Copy, Check, Download, Package } from "lucide-react";
import { type OutputFormat, type ScanResult } from "../types";

interface OutputPreviewProps {
  content: string;
  meta: ScanResult | null;
  format: OutputFormat;
  loading: boolean;
}

export const OutputPreview: React.FC<OutputPreviewProps> = ({
  content,
  meta,
  format,
  loading,
}) => {
  const [copied, setCopied] = useState(false);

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
    <div className="flex flex-col h-full bg-slate-900 border border-slate-800 rounded-xl overflow-hidden">
      <div className="flex items-center justify-between px-4 py-3 border-b border-slate-800 bg-slate-900/90">
        <div className="flex items-center gap-3">
          <Package size={18} className="text-amber-400" />
          <span className="font-medium text-slate-200">
            Bento Box ({format.toUpperCase()})
          </span>
          {meta && (
            <div className="flex items-center gap-2 text-xs">
              <span className="px-2 py-0.5 rounded-full bg-slate-800 text-slate-300">
                {meta.totalFiles} arquivos
              </span>
              <span className="px-2 py-0.5 rounded-full bg-amber-500/10 text-amber-400 font-mono">
                ~{meta.estimatedTokens.toLocaleString()} tokens
              </span>
            </div>
          )}
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={handleCopy}
            disabled={!content || loading}
            className="flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg bg-slate-800 hover:bg-slate-700 text-slate-200 disabled:opacity-40 transition"
          >
            {copied ? (
              <Check size={14} className="text-emerald-400" />
            ) : (
              <Copy size={14} />
            )}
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

      <div className="relative flex-1 overflow-auto p-4 bg-slate-950 font-mono text-xs text-slate-300 leading-relaxed">
        {loading ? (
          <div className="flex items-center justify-center h-full text-slate-400">
            Organizando compartimentos do repositório...
          </div>
        ) : content ? (
          <pre className="whitespace-pre-wrap break-words">{content}</pre>
        ) : (
          <div className="flex items-center justify-center h-full text-slate-500">
            Selecione um diretório e clique em "Empacotar Bento".
          </div>
        )}
      </div>
    </div>
  );
};
