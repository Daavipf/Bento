import React, { useState } from "react";
import {
  ChevronDown,
  ChevronRight,
  Folder,
  FileCode,
  CheckSquare,
  Square,
} from "lucide-react";
import { type FileNode } from "../types";

interface FileTreeProps {
  node: FileNode;
  selectedPaths: Set<string>;
  onTogglePaths: (paths: string[], checked: boolean) => void;
  depth?: number;
}

function collectAllFilePaths(node: FileNode): string[] {
  if (!node.isDir) return [node.path];
  return (node.children || []).flatMap(collectAllFilePaths);
}

export const FileTree: React.FC<FileTreeProps> = ({
  node,
  selectedPaths,
  onTogglePaths,
  depth = 0,
}) => {
  const [expanded, setExpanded] = useState(depth < 2);

  const descendantFiles = collectAllFilePaths(node);
  const selectedCount = descendantFiles.filter((p) =>
    selectedPaths.has(p),
  ).length;
  const isAllSelected =
    descendantFiles.length > 0 && selectedCount === descendantFiles.length;
  const isPartiallySelected = selectedCount > 0 && !isAllSelected;

  const handleToggle = (e: React.MouseEvent) => {
    e.stopPropagation();
    onTogglePaths(descendantFiles, !isAllSelected);
  };

  if (depth === 0 && node.children) {
    return (
      <div className="space-y-0.5 text-sm select-none">
        {node.children.map((child) => (
          <FileTree
            key={child.path}
            node={child}
            selectedPaths={selectedPaths}
            onTogglePaths={onTogglePaths}
            depth={1}
          />
        ))}
      </div>
    );
  }

  return (
    <div>
      <div
        onClick={() => node.isDir && setExpanded(!expanded)}
        style={{ paddingLeft: `${(depth - 1) * 14}px` }}
        className="flex items-center justify-between py-1 px-2 rounded hover:bg-slate-800/70 cursor-pointer group"
      >
        <div className="flex items-center gap-1.5 min-w-0">
          {node.isDir ? (
            <span className="text-slate-400 w-4">
              {expanded ? (
                <ChevronDown size={14} />
              ) : (
                <ChevronRight size={14} />
              )}
            </span>
          ) : (
            <span className="w-4" />
          )}

          <button
            type="button"
            onClick={handleToggle}
            className="text-amber-400 hover:text-amber-300 focus:outline-none"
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
        </div>

        {!node.isDir && (
          <span className="text-xs text-slate-500 ml-2 shrink-0 font-mono">
            ~{node.tokens} tk
          </span>
        )}
      </div>

      {node.isDir && expanded && node.children && (
        <div>
          {node.children.map((child) => (
            <FileTree
              key={child.path}
              node={child}
              selectedPaths={selectedPaths}
              onTogglePaths={onTogglePaths}
              depth={depth + 1}
            />
          ))}
        </div>
      )}
    </div>
  );
};
