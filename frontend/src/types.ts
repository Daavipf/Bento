export type OutputFormat = "xml" | "markdown";

export interface PackOptions {
  rootPath: string;
  format: OutputFormat;
  includeHidden: boolean;
  respectGitignore: boolean;
  stripComments: boolean;
  compressSpaces: boolean;
  maxFileSizeKB: number;
  customIgnores: string[];
  selectedPaths: string[];
}

export interface FileNode {
  name: string;
  path: string;
  isDir: boolean;
  size: number;
  tokens: number;
  language: string;
  children?: FileNode[];
}

export interface ScanResult {
  rootName: string;
  treeAscii: string;
  tree: FileNode;
  files: FileNode[];
  totalFiles: number;
  totalBytes: number;
  estimatedTokens: number;
  skippedFiles: string[];
}

export interface PackResponse {
  meta: ScanResult;
  content: string;
}
