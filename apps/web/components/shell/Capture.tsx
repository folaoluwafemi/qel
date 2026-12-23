"use client";

import React, { useEffect, useRef, useState } from "react";
import { ArrowUp, Mic, Paperclip, Square } from "lucide-react";
import { api } from "../../lib/qel-api";

/** One box for everything: type a thought, paste a link, drop a file, or record. */
export function Capture({ onCaptured }: { onCaptured: () => void }) {
  const [text, setText] = useState("");
  const [status, setStatus] = useState<{ kind: "busy" | "ok" | "error"; text: string } | null>(null);
  const [seconds, setSeconds] = useState<number | null>(null);
  const [over, setOver] = useState(false);
  const recorder = useRef<MediaRecorder | null>(null);
  const fileInput = useRef<HTMLInputElement>(null);
  const recording = seconds !== null;
  const busy = status?.kind === "busy";

  useEffect(() => {
    if (!recording) return;
    const t = setInterval(() => setSeconds((s) => (s === null ? s : s + 1)), 1000);
    return () => clearInterval(t);
  }, [recording]);

  useEffect(() => () => {
    const r = recorder.current;
    if (r) { r.onstop = null; r.stream.getTracks().forEach((t) => t.stop()); }
  }, []);

  useEffect(() => {
    if (status?.kind !== "ok") return;
    const t = setTimeout(() => setStatus(null), 3000);
    return () => clearTimeout(t);
  }, [status]);

  async function run(label: string, work: () => Promise<{ created: boolean }>) {
    setStatus({ kind: "busy", text: label });
    try {
      const { created } = await work();
      setStatus({ kind: "ok", text: created ? "Kept" : "You already have this one" });
      onCaptured();
      return true;
    } catch (e) {
      setStatus({ kind: "error", text: e instanceof Error ? e.message : "Couldn't save that" });
      return false;
    }
  }

  async function saveText() {
    if (!text.trim() || busy) return;
    if (await run("Keeping", () => api.capture(text))) setText("");
  }

  async function saveFiles(files: File[]) {
    for (const [i, file] of files.entries()) {
      const label = files.length > 1 ? `Uploading ${i + 1} of ${files.length}` : `Uploading ${file.name}`;
      if (!(await run(label, () => api.upload(file)))) return;
    }
  }

  async function startRecording() {
    let stream: MediaStream;
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: true });
    } catch {
      setStatus({ kind: "error", text: "Qel needs microphone access to record. Allow it in your browser and try again." });
      return;
    }
    const type = ["audio/webm;codecs=opus", "audio/mp4"].find((t) => MediaRecorder.isTypeSupported(t));
    const r = new MediaRecorder(stream, type ? { mimeType: type, audioBitsPerSecond: 48000 } : undefined);
    const chunks: Blob[] = [];
    r.ondataavailable = (e) => { if (e.data.size) chunks.push(e.data); };
    r.onstop = () => {
      stream.getTracks().forEach((t) => t.stop());
      recorder.current = null;
      setSeconds(null);
      const mime = (r.mimeType || "audio/webm").split(";")[0];
      const stamp = new Date().toLocaleString(undefined, { day: "numeric", month: "short", hour: "2-digit", minute: "2-digit" }).replace(/:/g, ".");
      void saveFiles([new File(chunks, `Voice memo, ${stamp}.${mime === "audio/mp4" ? "m4a" : "webm"}`, { type: mime })]);
    };
    recorder.current = r;
    r.start(1000);
    setStatus(null);
    setSeconds(0);
  }

  return (
    <section
      className="qs-capture" data-over={over || undefined} aria-label="Capture"
      onDragOver={(e) => { e.preventDefault(); setOver(true); }}
      onDragLeave={() => setOver(false)}
      onDrop={(e) => { e.preventDefault(); setOver(false); void saveFiles([...e.dataTransfer.files]); }}
    >
      {recording ? (
        <div className="qs-recording" aria-live="off">
          <span className="qs-wave" aria-hidden>{Array.from({ length: 24 }, (_, i) => <i key={i} style={{ animationDelay: `${(i * 137) % 900}ms` }} />)}</span>
          <span className="qs-timer">{Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, "0")}</span>
        </div>
      ) : (
        <textarea
          value={text} rows={3} aria-label="A thought, a link, anything"
          placeholder="A thought, a link, anything"
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => { if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) { e.preventDefault(); void saveText(); } }}
          onPaste={(e) => { const f = [...e.clipboardData.files]; if (f.length) { e.preventDefault(); void saveFiles(f); } }}
        />
      )}
      <div className="qs-capture-bar">
        <span className="qs-status" data-kind={status?.kind} role="status">{status?.text}</span>
        <input ref={fileInput} type="file" multiple hidden accept="audio/*,image/*,application/pdf,text/*"
          onChange={(e) => { void saveFiles([...(e.target.files ?? [])]); e.target.value = ""; }} />
        {!recording && <button type="button" className="qs-round" aria-label="Add a file" disabled={busy} onClick={() => fileInput.current?.click()}><Paperclip size={18} strokeWidth={1.6} /></button>}
        {recording
          ? <button type="button" className="qs-pill qs-pill-primary" onClick={() => recorder.current?.stop()}><Square size={14} fill="currentColor" /> Stop and keep</button>
          : <button type="button" className="qs-round" aria-label="Record a voice memo" disabled={busy} onClick={() => void startRecording()}><Mic size={18} strokeWidth={1.6} /></button>}
        {!recording && <button type="button" className="qs-round qs-round-primary" aria-label="Keep this" disabled={busy || !text.trim()} onClick={() => void saveText()}><ArrowUp size={18} strokeWidth={2} /></button>}
      </div>
    </section>
  );
}
