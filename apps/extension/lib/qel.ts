/** Shared client for the Qel server. The key lives only in this browser's local extension storage. */
export const API_URL = "https://qel-api.folabuilds.com";
export const APP_URL = "https://qel.folabuilds.com/app";
const KEY = "qel_api_key";

export interface Capture {
  modality?: "note" | "link" | "image";
  title?: string;
  raw_text?: string;
  source_url?: string;
  metadata?: Record<string, unknown>;
}

export async function getKey(): Promise<string> {
  const stored = await chrome.storage.local.get(KEY);
  return (stored[KEY] as string | undefined) ?? "";
}

export async function setKey(key: string): Promise<void> {
  await chrome.storage.local.set({ [KEY]: key.trim() });
}

export class NeedsKeyError extends Error {
  constructor() {
    super("Add your access key first");
  }
}

/** Saves one capture. Throws on any failure, so callers never report a save that didn't happen. */
export async function capture(item: Capture): Promise<{ created: boolean }> {
  const key = await getKey();
  if (!key) throw new NeedsKeyError();
  const res = await fetch(`${API_URL}/api/v1/vault/objects`, {
    method: "POST",
    headers: { "Content-Type": "application/json", Authorization: `Bearer ${key}` },
    body: JSON.stringify({ origin_surface: "extension", recorded_at: new Date().toISOString(), ...item }),
  });
  if (res.status === 401) {
    await chrome.storage.local.remove(KEY);
    throw new NeedsKeyError();
  }
  if (!res.ok) {
    const body = (await res.json().catch(() => null)) as { error?: string } | null;
    throw new Error(body?.error ?? `Qel returned ${res.status}`);
  }
  return (await res.json()) as { created: boolean };
}
