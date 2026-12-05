import { type PackOptions, type PackResponse, type ScanResult } from "../types";

export async function fetchDefaultInfo(): Promise<{ defaultPath: string }> {
  const res = await fetch("/api/info");
  if (!res.ok) throw new Error("Falha ao conectar com o servidor Bento");
  return res.json();
}

export async function scanRepository(
  options: Partial<PackOptions>,
): Promise<ScanResult> {
  const res = await fetch("/api/scan", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(options),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Erro ao escanear repositório");
  return data;
}

export async function packRepository(
  options: PackOptions,
): Promise<PackResponse> {
  const res = await fetch("/api/pack", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(options),
  });
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "Erro ao empacotar repositório");
  return data;
}
