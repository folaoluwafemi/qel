"use client";

import React, { useCallback, useEffect, useRef, useState } from "react";
import { AudioLines, ChevronLeft, FileText, Image as ImageIcon, Instagram, Link2, PenLine, Shapes, Youtube } from "lucide-react";
import type { Modality, VaultObject } from "../../lib/qel-api";

const ICONS: Record<Modality, React.ComponentType<{ size?: number; strokeWidth?: number }>> = {
  note: PenLine, voice_memo: AudioLines, link: Link2, youtube: Youtube, instagram: Instagram,
  image: ImageIcon, pdf: FileText, board: Shapes, other: FileText,
};

export const MODALITY_LABEL: Record<Modality, string> = {
  note: "Note", voice_memo: "Voice memo", link: "Link", youtube: "YouTube", instagram: "Instagram",
  image: "Image", pdf: "PDF", board: "Board", other: "File",
};

export function go(path: string) {
  window.location.hash = path;
}

export function Glyph({ modality }: { modality: Modality }) {
  const Icon = ICONS[modality] ?? FileText;
  return <span className="qs-glyph" aria-hidden><Icon size={18} strokeWidth={1.6} /></span>;
}

export function ObjectRow({ object }: { object: VaultObject }) {
  const title = object.title || object.raw_text.trim().split("\n")[0] || object.source_url || MODALITY_LABEL[object.modality];
  return (
    <a className="qs-row" href={`#/object/${object.id}`}>
      <Glyph modality={object.modality} />
      <span className="qs-row-main">
        <span className="qs-row-title">{title}</span>
        <span className="qs-row-sub">{statusLine(object)}</span>
      </span>
      <time className="qs-row-time" dateTime={object.recorded_at}>{ago(object.recorded_at)}</time>
    </a>
  );
}

export function statusLine(o: VaultObject): string {
  if (o.processing_status === "failed") return "Couldn't be read. Open to retry";
  if (o.processing_status !== "processed") {
    return o.processing_error ? "Will try again shortly" : o.modality === "voice_memo" ? "Transcribing" : "Reading";
  }
  const parts = [MODALITY_LABEL[o.modality]];
  if (o.source_url) parts.push(host(o.source_url));
  else if (o.size_bytes) parts.push(bytes(o.size_bytes));
  if (o.dream_status === "dreamed") parts.push("Remembered");
  return parts.join(" · ");
}

export function host(url: string) {
  try { return new URL(url).hostname.replace(/^www\./, ""); } catch { return url; }
}

export function bytes(n: number) {
  return n < 1024 * 1024 ? `${Math.max(1, Math.round(n / 1024))} KB` : `${(n / 1024 / 1024).toFixed(1)} MB`;
}

export function ago(iso: string) {
  const then = new Date(iso);
  const mins = Math.floor((Date.now() - then.getTime()) / 60000);
  if (mins < 1) return "Now";
  if (mins < 60) return `${mins}m`;
  if (mins < 60 * 24) return `${Math.floor(mins / 60)}h`;
  const sameYear = then.getFullYear() === new Date().getFullYear();
  return then.toLocaleDateString(undefined, { day: "numeric", month: "short", ...(sameYear ? {} : { year: "numeric" }) });
}

export function TopBar({ title, children, back = "/" }: { title: string; children?: React.ReactNode; back?: string }) {
  return (
    <header className="qs-top">
      <button type="button" className="qs-round" aria-label="Back" onClick={() => go(back)}><ChevronLeft size={20} strokeWidth={1.6} /></button>
      <h1 className="qs-top-title">{title}</h1>
      <div className="qs-top-actions">{children}</div>
    </header>
  );
}

export function Notice({ children, retry }: { children: React.ReactNode; retry?: () => void }) {
  return (
    <div className="qs-notice" role="alert">
      <span>{children}</span>
      {retry && <button type="button" onClick={retry}>Try again</button>}
    </div>
  );
}

/** Loads data on mount, exposes reload, and polls quietly while `pollWhile` holds. */
export function useLoad<T>(load: () => Promise<T>, deps: React.DependencyList, pollWhile?: (data: T) => boolean) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<string | null>(null);
  const seq = useRef(0);
  // eslint-disable-next-line react-hooks/exhaustive-deps
  const fn = useCallback(load, deps);

  const reload = useCallback(async () => {
    const mine = ++seq.current;
    try {
      const next = await fn();
      if (mine === seq.current) { setData(next); setError(null); }
    } catch (e) {
      if (mine === seq.current) setError(e instanceof Error ? e.message : "Something went wrong");
    }
  }, [fn]);

  useEffect(() => {
    setData(null);
    void reload();
    return () => { seq.current++; };
  }, [reload]);

  const polling = data !== null && !!pollWhile?.(data);
  useEffect(() => {
    if (!polling) return;
    const t = setInterval(() => { if (!document.hidden) void reload(); }, 4000);
    return () => clearInterval(t);
  }, [polling, reload]);

  return { data, error, reload, setData };
}

export const stillProcessing = (o: VaultObject) => o.processing_status === "pending" || o.processing_status === "processing";
