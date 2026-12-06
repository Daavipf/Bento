import React from "react";
import { type OutputFormat } from "../types";

interface OptionsBarProps {
  format: OutputFormat;
  onFormatChange: (format: OutputFormat) => void;
  respectGitignore: boolean;
  onRespectGitignoreChange: (value: boolean) => void;
  compressSpaces: boolean;
  onCompressSpacesChange: (value: boolean) => void;
  includeHidden: boolean;
  onIncludeHiddenChange: (value: boolean) => void;
  stripComments: boolean;
  onStripCommentsChange: (value: boolean) => void;
  includeMetadata: boolean;
  onIncludeMetadataChange: (value: boolean) => void;
  maxFileSizeKB: number;
  onMaxFileSizeKBChange: (value: number) => void;
  customIgnoreText: string;
  onCustomIgnoreTextChange: (value: string) => void;
}

export const OptionsBar: React.FC<OptionsBarProps> = ({
  format,
  onFormatChange,
  respectGitignore,
  onRespectGitignoreChange,
  compressSpaces,
  onCompressSpacesChange,
  includeHidden,
  onIncludeHiddenChange,
  stripComments,
  onStripCommentsChange,
  includeMetadata,
  onIncludeMetadataChange,
  maxFileSizeKB,
  onMaxFileSizeKBChange,
  customIgnoreText,
  onCustomIgnoreTextChange,
}) => {
  return (
    <section className="bg-slate-900 border border-slate-800 rounded-xl p-4 space-y-3">
      <div className="flex items-center justify-between">
        <span className="text-xs font-semibold uppercase tracking-wider text-slate-400">Formato & Compactação</span>
        <div className="inline-flex rounded-lg bg-slate-950 p-0.5 border border-slate-800">
          {(["xml", "markdown"] as OutputFormat[]).map((fmt) => (
            <button
              key={fmt}
              type="button"
              onClick={() => onFormatChange(fmt)}
              className={`px-3 py-1 text-xs font-medium rounded-md uppercase transition ${
                format === fmt ? "bg-amber-500 text-slate-950" : "text-slate-400 hover:text-slate-200"
              }`}
            >
              {fmt}
            </button>
          ))}
        </div>
      </div>

      <div className="grid grid-cols-2 gap-2 text-xs text-slate-300">
        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={respectGitignore}
            onChange={(e) => onRespectGitignoreChange(e.target.checked)}
            className="accent-amber-500"
          />
          Respeitar .gitignore
        </label>

        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={compressSpaces}
            onChange={(e) => onCompressSpacesChange(e.target.checked)}
            className="accent-amber-500"
          />
          Compactar espaços
        </label>

        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={includeHidden}
            onChange={(e) => onIncludeHiddenChange(e.target.checked)}
            className="accent-amber-500"
          />
          Incluir ocultos
        </label>

        <label className="flex items-center gap-2 cursor-pointer">
          <input
            type="checkbox"
            checked={stripComments}
            onChange={(e) => onStripCommentsChange(e.target.checked)}
            className="accent-amber-500"
          />
          Remover comentários
        </label>

        <label className="col-span-2 flex items-center gap-2 cursor-pointer text-amber-300/90 font-medium">
          <input
            type="checkbox"
            checked={includeMetadata}
            onChange={(e) => onIncludeMetadataChange(e.target.checked)}
            className="accent-amber-500"
          />
          Incluir descrições e símbolos na estrutura
        </label>
      </div>

      <div className="grid grid-cols-3 gap-2 items-end">
        <div className="col-span-2">
          <label className="block text-xs text-slate-400 mb-1">Ignorar padrões (vírgula)</label>
          <input
            type="text"
            value={customIgnoreText}
            onChange={(e) => onCustomIgnoreTextChange(e.target.value)}
            className="w-full px-2.5 py-1.5 text-xs bg-slate-950 border border-slate-800 rounded-lg font-mono text-slate-300"
          />
        </div>

        <div>
          <label className="block text-xs text-slate-400 mb-1">Máx. arquivo (KB)</label>
          <input
            type="number"
            min={1}
            value={maxFileSizeKB}
            onChange={(e) => onMaxFileSizeKBChange(Number(e.target.value) || 512)}
            className="w-full px-2.5 py-1.5 text-xs bg-slate-950 border border-slate-800 rounded-lg font-mono text-slate-300"
          />
        </div>
      </div>
    </section>
  );
};
