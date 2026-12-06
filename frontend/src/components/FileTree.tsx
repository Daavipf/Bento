import React, { useMemo, useState } from "react";
import {
  ChevronDown,
  ChevronRight,
  Folder,
  FileCode,
  CheckSquare,
  Square,
  Search,
  X,
  Pencil,
  Check,
  FileText,
} from "lucide-react";
import { type FileNode } from "../types";

interface FileTreeProps {
  node: FileNode;
  selectedPaths: Set<string>;
  onTogglePaths: (paths: string[], checked: boolean) => void;
  onSaveDescription: (path: string, description: string, methods?: string[]) => Promise<void>;
}

interface TreeNodeProps {
  node: FileNode;
  selectedPaths: Set<string>;
  onTogglePaths: (paths: string[], checked: boolean) => void;
  onSaveDescription: (path: string, description: string, methods?: string[]) => Promise<void>;
  depth: number;
  isSearching: boolean;
}

function collectAllFilePaths(node: FileNode): string[] {
  if (!node.isDir) return [node.path];
  return (node.children || []).flatMap(collectAllFilePaths);
}

function filterTree(node: FileNode, query: string): FileNode | null {
  if (!query) return node;

  const q = query.toLowerCase();
  const selfMatches =
    node.name.toLowerCase().includes(q) ||
    node.path.toLowerCase().includes(q) ||
    (node.description?.toLowerCase().includes(q) ?? false);

  if (!node.isDir) {
    return selfMatches ? node : null;
  }

  const filteredChildren = (node.children || [])
    .map((child) => filterTree(child, q))
    .filter((child): child is FileNode => child !== null);

  if (filteredChildren.length > 0) {
    return {
      ...node,
      children: filteredChildren,
    };
  }

  if (selfMatches) {
    return node;
  }

  return null;
}

const TreeNode: React.FC<TreeNodeProps> = ({
  node,
  selectedPaths,
  onTogglePaths,
  onSaveDescription,
  depth,
  isSearching,
}) => {
  const [expanded, setExpanded] = useState(depth < 2);
  const [editing, setEditing] = useState(false);
  const [draftDesc, setDraftDesc] = useState(node.description || "");
  const [saving, setSaving] = useState(false);

  const isExpanded = isSearching ? true : expanded;

  const descendantFiles = useMemo(() => collectAllFilePaths(node), [node]);
  const selectedCount = descendantFiles.filter((p) => selectedPaths.has(p)).length;
  const isAllSelected = descendantFiles.length > 0 && selectedCount === descendantFiles.length;
  const isPartiallySelected = selectedCount > 0 && !isAllSelected;

  const handleToggle = (e: React.MouseEvent) => {
    e.stopPropagation();
    onTogglePaths(descendantFiles, !isAllSelected);
  };

  const handleStartEdit = (e: React.MouseEvent) => {
    e.stopPropagation();
    setDraftDesc(node.description || "");
    setEditing(true);
  };

  const handleCommitEdit = async () => {
    setSaving(true);
    try {
      await onSaveDescription(node.path, draftDesc, node.methods);
      setEditing(false);
    } finally {
      setSaving(false);
    }
  };

  const handleCancelEdit = () => {
    setDraftDesc(node.description || "");
    setEditing(false);
  };

  return (
    <div>
      <div
        onClick={() => node.isDir && !isSearching && !editing && setExpanded((prev) => !prev)}
        style={{ paddingLeft: `${(depth - 1) * 14}px` }}
        title={node.description ? `${node.path} — ${node.description}` : node.path}
        className="flex items-center justify-between py-1 px-2 rounded hover:bg-slate-800/70 cursor-pointer group"
      >
        <div className="flex items-center gap-1.5 min-w-0 flex-1">
          {node.isDir ? (
            <span className="text-slate-400 w-4 shrink-0">
              {isExpanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
            </span>
          ) : (
            <span className="w-4 shrink-0" />
          )}

          <button
            type="button"
            onClick={handleToggle}
            className="text-amber-400 hover:text-amber-300 focus:outline-none shrink-0"
            title="Incluir/Excluir compartimento"
          >
            {isAllSelected ? (
              <CheckSquare size={15} />
            ) : isPartiallySelected ? (
              <CheckSquare size={15} className="opacity-50" />
            ) : (
              <Square size={15} className="text-slate-500" />
            )}
          </button>

          {node.isDir ? (
            <Folder size={15} className="text-amber-500/90 shrink-0" />
          ) : (
            <FileCode size={15} className="text-sky-400 shrink-0" />
          )}

          <span className="truncate text-slate-200">{node.name}</span>

          {node.description && !editing && (
            <span
              className="inline-flex items-center gap-1 text-[10px] px-1.5 py-0.2 rounded bg-amber-500/10 text-amber-300/90 truncate max-w-[140px]"
              title={node.description}
            >
              <FileText size={10} className="shrink-0" />
              <span className="truncate">{node.description}</span>
            </span>
          )}
        </div>

        <div className="flex items-center gap-1.5 ml-2 shrink-0">
          <button
            type="button"
            onClick={handleStartEdit}
            title="Editar função/descrição no sistema (bento.meta.json)"
            className="opacity-0 group-hover:opacity-100 focus:opacity-100 p-1 rounded hover:bg-slate-700 text-slate-400 hover:text-amber-400 transition"
          >
            <Pencil size={12} />
          </button>

          {!node.isDir && <span className="text-xs text-slate-500 font-mono">~{node.tokens} tk</span>}
        </div>
      </div>

      {/* Editor inline de metadados do arquivo/pasta */}
      {editing && (
        <div
          onClick={(e) => e.stopPropagation()}
          style={{ paddingLeft: `${(depth - 1) * 14 + 24}px` }}
          className="pr-2 py-1.5 flex items-center gap-1.5"
        >
          <input
            type="text"
            autoFocus
            disabled={saving}
            value={draftDesc}
            onChange={(e) => setDraftDesc(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                handleCommitEdit();
              } else if (e.key === "Escape") {
                e.preventDefault();
                handleCancelEdit();
              }
            }}
            placeholder="Função deste arquivo/diretório no sistema..."
            className="flex-1 px-2 py-1 text-xs bg-slate-950 border border-amber-500/60 rounded text-slate-200 placeholder:text-slate-600 focus:outline-none"
          />
          <button
            type="button"
            disabled={saving}
            onClick={handleCommitEdit}
            title="Salvar descrição (Enter)"
            className="p-1 rounded bg-amber-500 hover:bg-amber-400 text-slate-950 disabled:opacity-50"
          >
            <Check size={13} />
          </button>
          <button
            type="button"
            disabled={saving}
            onClick={handleCancelEdit}
            title="Cancelar (Esc)"
            className="p-1 rounded bg-slate-800 hover:bg-slate-700 text-slate-300 disabled:opacity-50"
          >
            <X size={13} />
          </button>
        </div>
      )}

      {node.isDir && isExpanded && node.children && (
        <div>
          {node.children.map((child) => (
            <TreeNode
              key={child.path}
              node={child}
              selectedPaths={selectedPaths}
              onTogglePaths={onTogglePaths}
              onSaveDescription={onSaveDescription}
              depth={depth + 1}
              isSearching={isSearching}
            />
          ))}
        </div>
      )}
    </div>
  );
};

export const FileTree: React.FC<FileTreeProps> = ({ node, selectedPaths, onTogglePaths, onSaveDescription }) => {
  const [searchQuery, setSearchQuery] = useState("");
  const trimmedQuery = searchQuery.trim();
  const isSearching = trimmedQuery.length > 0;

  const filteredRoot = useMemo(() => filterTree(node, trimmedQuery), [node, trimmedQuery]);

  const visibleFilesCount = useMemo(
    () => (filteredRoot ? collectAllFilePaths(filteredRoot).length : 0),
    [filteredRoot],
  );

  return (
    <div className="flex flex-col h-full min-h-0 gap-2">
      {/* Campo de busca em tempo real */}
      <div className="shrink-0 relative">
        <Search size={14} className="absolute left-2.5 top-2 text-slate-500 pointer-events-none" />
        <input
          type="text"
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Escape") setSearchQuery("");
          }}
          placeholder="Filtrar por nome, caminho ou descrição..."
          className="w-full pl-8 pr-7 py-1 text-xs bg-slate-950 border border-slate-800 rounded-lg text-slate-200 placeholder:text-slate-500 focus:outline-none focus:border-amber-500/70"
        />
        {isSearching && (
          <button
            type="button"
            onClick={() => setSearchQuery("")}
            title="Limpar filtro (Esc)"
            className="absolute right-2 top-1.5 text-slate-400 hover:text-slate-200"
          >
            <X size={14} />
          </button>
        )}
      </div>

      {isSearching && (
        <div className="shrink-0 flex items-center justify-between px-1 text-[11px] text-slate-400">
          <span>
            {visibleFilesCount} {visibleFilesCount === 1 ? "arquivo encontrado" : "arquivos encontrados"}
          </span>
          {filteredRoot && visibleFilesCount > 0 && (
            <button
              type="button"
              onClick={() => {
                const visiblePaths = collectAllFilePaths(filteredRoot);
                const allVisibleSelected = visiblePaths.every((p) => selectedPaths.has(p));
                onTogglePaths(visiblePaths, !allVisibleSelected);
              }}
              className="text-amber-400 hover:underline"
            >
              Alternar filtrados
            </button>
          )}
        </div>
      )}

      {/* Lista rolável da árvore */}
      <div className="flex-1 min-h-0 overflow-y-auto pr-1 space-y-0.5 text-sm select-none">
        {filteredRoot && filteredRoot.children && filteredRoot.children.length > 0 ? (
          filteredRoot.children.map((child) => (
            <TreeNode
              key={child.path}
              node={child}
              selectedPaths={selectedPaths}
              onTogglePaths={onTogglePaths}
              onSaveDescription={onSaveDescription}
              depth={1}
              isSearching={isSearching}
            />
          ))
        ) : (
          <p className="text-xs text-slate-500 py-6 text-center">
            Nenhum compartimento corresponde a "{trimmedQuery}".
          </p>
        )}
      </div>
    </div>
  );
};
