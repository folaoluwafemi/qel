const API_URL = (process.env.NEXT_PUBLIC_API_URL ?? "https://qel-api.folabuilds.com").replace(/\/$/, "");
const KEY_STORAGE = "qel_api_key";

export type Modality =
  | "note" | "voice_memo" | "link" | "youtube" | "instagram" | "image" | "pdf" | "board" | "other";

export interface VaultObject {
  id: string;
  modality: Modality;
  title: string;
  raw_text: string;
  extracted_text: string;
  source_url: string;
  content_type: string;
  size_bytes: number;
  media_url?: string;
  metadata: Record<string, unknown>;
  processing_status: "pending" | "processing" | "processed" | "failed";
  processing_error?: string;
  dream_status: "pending" | "dreamed" | "skipped";
  ingested_at: string;
  recorded_at: string;
}

export interface Conversation {
  id: string;
  title: string;
  last_message_preview: string;
  last_dreamed_at?: string;
  remember: boolean;
  updated_at: string;
}

export interface Citation {
  index: number;
  source: "hindsight" | "vault";
  document_id?: string;
  /** Set instead of document_id when the memory came from a chat. */
  conversation_id?: string;
  certainty?: "stated" | "tentative" | "sourced" | "inferred";
  proof_count?: number;
  title?: string;
  snippet: string;
  url?: string;
}

export interface Message {
  id: string;
  role: "user" | "assistant";
  content: string;
  citations: Citation[];
  created_at: string;
}

export interface Brief {
  id: string;
  title: string;
  summary: string;
  body_markdown: string;
  source_object_ids: string[];
  created_at: string;
}

export interface Dashboard {
  conversations: Conversation[];
  objects: VaultObject[];
  briefs: Brief[];
}

export interface ImportReport {
  total: number;
  created: number;
  skipped: number;
  errors: number;
}

export class ApiError extends Error {
  constructor(readonly status: number, message: string) {
    super(message);
  }
}

export const apiKey = {
  get: () => localStorage.getItem(KEY_STORAGE) ?? "",
  set: (key: string) => localStorage.setItem(KEY_STORAGE, key),
  clear: () => localStorage.removeItem(KEY_STORAGE),
};

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  headers.set("Authorization", `Bearer ${apiKey.get()}`);
  if (typeof init.body === "string") headers.set("Content-Type", "application/json");

  let res: Response;
  try {
    res = await fetch(API_URL + path, { ...init, headers });
  } catch {
    throw new ApiError(0, "Can't reach Qel. Check your connection and try again.");
  }
  if (!res.ok) {
    const body = (await res.json().catch(() => null)) as { error?: string } | null;
    throw new ApiError(res.status, body?.error ?? `Request failed (${res.status})`);
  }
  return res.status === 204 ? (undefined as T) : ((await res.json()) as T);
}

const post = <T>(path: string, body?: unknown) =>
  request<T>(path, { method: "POST", body: body === undefined ? undefined : JSON.stringify(body) });

const fileForm = (file: File, fields: Record<string, string> = {}) => {
  const form = new FormData();
  form.append("file", file);
  for (const [k, v] of Object.entries(fields)) form.append(k, v);
  return form;
};

export const api = {
  dashboard: () => request<Dashboard>("/api/v1/dashboard"),

  /** A bare URL becomes a link; anything else is kept verbatim as a note. */
  capture(text: string) {
    const trimmed = text.trim();
    const isUrl = /^https?:\/\/\S+$/i.test(trimmed);
    return post<{ object: VaultObject; created: boolean }>("/api/v1/vault/objects", {
      origin_surface: "web",
      ...(isUrl ? { source_url: trimmed } : { modality: "note", raw_text: trimmed }),
    });
  },
  upload: (file: File) =>
    request<{ object: VaultObject; created: boolean }>("/api/v1/vault/upload", {
      method: "POST",
      body: fileForm(file, {
        origin_surface: "web",
        content_type: file.type.split(";")[0],
        recorded_at: new Date(file.lastModified).toISOString(),
      }),
    }),
  objects(params: { q?: string; modality?: string; limit?: number; offset?: number }) {
    const qs = new URLSearchParams();
    for (const [k, v] of Object.entries(params)) if (v) qs.set(k, String(v));
    return request<{ objects: VaultObject[] }>(`/api/v1/vault/objects?${qs}`).then((r) => r.objects);
  },
  object: (id: string) => request<{ object: VaultObject }>(`/api/v1/vault/objects/${id}`).then((r) => r.object),
  deleteObject: (id: string) => request<void>(`/api/v1/vault/objects/${id}`, { method: "DELETE" }),
  retryObject: (id: string) => post<void>(`/api/v1/vault/objects/${id}/retry`),

  createConversation: () => post<{ conversation: Conversation }>("/api/v1/conversations", {}).then((r) => r.conversation),
  conversations: () => request<{ conversations: Conversation[] }>("/api/v1/conversations?limit=50").then((r) => r.conversations),
  conversation: (id: string) => request<{ conversation: Conversation; messages: Message[] }>(`/api/v1/conversations/${id}`),
  send: (id: string, content: string) =>
    post<{ user_message: Message; assistant_message: Message }>(`/api/v1/conversations/${id}/messages`, { content }),
  setRemember: (id: string, remember: boolean) =>
    request<{ conversation: Conversation }>(`/api/v1/conversations/${id}`, { method: "PATCH", body: JSON.stringify({ remember }) }).then((r) => r.conversation),

  briefs: () => request<{ briefs: Brief[] }>("/api/v1/briefs?limit=50").then((r) => r.briefs),
  brief: (id: string) => request<{ brief: Brief }>(`/api/v1/briefs/${id}`).then((r) => r.brief),
  writeBrief: () => post<void>("/api/v1/dream/run", { generate_brief: true }),

  importHistory: (source: "youtube" | "instagram", file: File) =>
    request<ImportReport>(`/api/v1/ingest/import/${source}`, { method: "POST", body: fileForm(file) }),
};
