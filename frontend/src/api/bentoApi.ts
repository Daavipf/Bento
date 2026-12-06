import { type PackOptions, type PackResponse, type ScanResult, type UpdateMetadataPayload } from "../types";

async function parseJsonSafely<T>(res: Response, fallbackError: string): Promise<T> {
  const text = await res.text();

  if (!text) {
    throw new Error(`${fallbackError} (HTTP ${res.status} - resposta vazia. Verifique se o backend Go está rodando)`);
  }

  let data: any;
  try {
    data = JSON.parse(text);
  } catch {
    throw new Error(`Resposta inválida do servidor (HTTP ${res.status}): ${text.slice(0, 120)}`);
  }

  if (!res.ok) {
    throw new Error(data?.error || `${fallbackError} (HTTP ${res.status})`);
  }

  return data as T;
}

export async function fetchDefaultInfo(): Promise<{ defaultPath: string }> {
  const res = await fetch("/api/info");
  return parseJsonSafely(res, "Falha ao conectar com o servidor Bento");
}

export async function scanRepository(options: Partial<PackOptions>): Promise<ScanResult> {
  const res = await fetch("/api/scan", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(options),
  });
  return parseJsonSafely(res, "Erro ao escanear repositório");
}

export async function packRepository(options: PackOptions): Promise<PackResponse> {
  const res = await fetch("/api/pack", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(options),
  });
  return parseJsonSafely(res, "Erro ao empacotar repositório");
}

export async function updateFileMetadata(payload: UpdateMetadataPayload): Promise<void> {
  const res = await fetch("/api/metadata", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  await parseJsonSafely(res, "Erro ao salvar metadados do arquivo");
}
