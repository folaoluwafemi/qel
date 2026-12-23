"use client";

import React, { useEffect, useRef, useState } from "react";
import { ArrowUp, ExternalLink, Pause, Play, RotateCcw, RotateCw, Search, Settings, Trash2 } from "lucide-react";
import { api, apiKey, type Citation, type ImportReport, type Message } from "../../lib/qel-api";
import { Capture } from "./Capture";
import { Markdown } from "./Markdown";
import { MODALITY_LABEL, Notice, ObjectRow, TopBar, ago, bytes, go, host, statusLine, stillProcessing, useLoad } from "./ui";

const messageOf = (e: unknown) => (e instanceof Error ? e.message : "Something went wrong");

/* ---------- Home ---------- */

export function Home() {
  const { data, error, reload } = useLoad(api.dashboard, [], (d) => d.objects.some(stillProcessing));
  const [starting, setStarting] = useState(false);
  const [startError, setStartError] = useState<string | null>(null);

  async function startChat() {
    setStarting(true);
    setStartError(null);
    try {
      go(`/chat/${(await api.createConversation()).id}`);
    } catch (e) {
      setStartError(messageOf(e));
      setStarting(false);
    }
  }

  const empty = data && !data.objects.length && !data.conversations.length;
  return (
    <main className="qs-page qs-home">
      <header className="qs-top">
        <a className="qs-wordmark" href="#/">Qel</a>
        <div className="qs-top-actions">
          <button type="button" className="qs-round" aria-label="Search your vault" onClick={() => go("/library")}><Search size={18} strokeWidth={1.6} /></button>
          <button type="button" className="qs-round" aria-label="Settings" onClick={() => go("/settings")}><Settings size={18} strokeWidth={1.6} /></button>
        </div>
      </header>

      <div className="qs-home-grid">
        <div>
          <h1 className="qs-ask">What&rsquo;s on your mind?</h1>
          <Capture onCaptured={reload} />
          <button type="button" className="qs-pill qs-pill-primary qs-wide" disabled={starting} onClick={() => void startChat()}>Think it through with Qel</button>
          {startError && <Notice>{startError}</Notice>}
          {error && <Notice retry={reload}>{error}</Notice>}
          {empty && <p className="qs-empty">Nothing here yet. Keep a thought, a link or a voice memo above, and it becomes something you can talk to.</p>}

          {!!data?.conversations.length && (
            <Section title="Recent conversations" href="#/chats">
              {data.conversations.map((c) => (
                <a className="qs-row" key={c.id} href={`#/chat/${c.id}`}>
                  <span className="qs-row-main">
                    <span className="qs-row-title">{c.title}</span>
                    {c.last_message_preview && <span className="qs-row-sub">{c.last_message_preview}</span>}
                  </span>
                  <time className="qs-row-time">{ago(c.updated_at)}</time>
                </a>
              ))}
            </Section>
          )}
        </div>

        <div>
          {!!data?.briefs.length && (
            <a className="qs-brief-card" href={`#/brief/${data.briefs[0].id}`}>
              <span className="qs-brief-date">{data.briefs[0].title}</span>
              <span className="qs-brief-summary">{data.briefs[0].summary}</span>
              <span className="qs-brief-more">Read the brief</span>
            </a>
          )}
          {!!data?.objects.length && (
            <Section title="Kept" href="#/library">
              {data.objects.map((o) => <ObjectRow key={o.id} object={o} />)}
            </Section>
          )}
        </div>
      </div>
    </main>
  );
}

function Section({ title, href, children }: { title: string; href: string; children: React.ReactNode }) {
  return (
    <section className="qs-section">
      <div className="qs-section-head"><h2>{title}</h2><a href={href}>View all</a></div>
      {children}
    </section>
  );
}

export function Conversations() {
  const { data, error, reload } = useLoad(api.conversations, []);
  return (
    <main className="qs-page qs-narrow">
      <TopBar title="Conversations" />
      {error && <Notice retry={reload}>{error}</Notice>}
      {data?.length === 0 && <p className="qs-empty">No conversations yet.</p>}
      {data?.map((c) => (
        <a className="qs-row" key={c.id} href={`#/chat/${c.id}`}>
          <span className="qs-row-main"><span className="qs-row-title">{c.title}</span><span className="qs-row-sub">{c.last_message_preview}</span></span>
          <time className="qs-row-time">{ago(c.updated_at)}</time>
        </a>
      ))}
    </main>
  );
}

/* ---------- Chat ---------- */

export function Chat({ id }: { id: string }) {
  const { data, error, reload, setData } = useLoad(() => api.conversation(id), [id]);
  const [draft, setDraft] = useState("");
  const [pending, setPending] = useState<string | null>(null);
  const [failure, setFailure] = useState<string | null>(null);
  const [switching, setSwitching] = useState(false);
  const end = useRef<HTMLDivElement>(null);
  const messages = data?.messages ?? [];

  useEffect(() => { end.current?.scrollIntoView({ block: "end" }); }, [messages.length, pending]);

  async function send() {
    const content = draft.trim();
    if (!content || pending || !data) return;
    setPending(content);
    setDraft("");
    setFailure(null);
    try {
      const turn = await api.send(id, content);
      setData((d) => d && {
        conversation: d.messages.length ? d.conversation : { ...d.conversation, title: content.slice(0, 56) },
        messages: [...d.messages, turn.user_message, turn.assistant_message],
      });
    } catch (e) {
      setFailure(messageOf(e));
      setDraft((d) => d || content); // give the words back, never lose them
    } finally {
      setPending(null);
    }
  }

  async function setRemember(remember: boolean) {
    setSwitching(true);
    setFailure(null);
    try {
      const conversation = await api.setRemember(id, remember);
      setData((d) => d && { ...d, conversation });
    } catch (e) {
      setFailure(messageOf(e));
    } finally {
      setSwitching(false);
    }
  }

  const remembers = data?.conversation.remember ?? true;

  return (
    <main className="qs-page qs-narrow qs-chat">
      <TopBar title={data?.conversation.title === "New conversation" ? "" : data?.conversation.title ?? ""}>
        {data && (
          <button type="button" className="qs-pill" disabled={switching} onClick={() => void setRemember(!remembers)}>
            {remembers ? "Don’t remember this" : "Remember this again"}
          </button>
        )}
      </TopBar>
      <div className="qs-thread">
        {error && <Notice retry={reload}>{error}</Notice>}
        {!remembers && <p className="qs-meta qs-offrecord" role="status">Off the record. Qel won&rsquo;t learn from this chat, and has forgotten anything it learned here.</p>}
        {data && !messages.length && !pending && <p className="qs-chat-open">Start anywhere. Qel answers from what you&rsquo;ve kept, and shows you where it looked.</p>}
        {messages.map((m) => (m.role === "user" ? <p key={m.id} className="qs-said">{m.content}</p> : <Reply key={m.id} message={m} />))}
        {pending && <><p className="qs-said">{pending}</p><p className="qs-thinking" role="status">Looking through what you&rsquo;ve kept</p></>}
        {failure && <Notice>{failure}</Notice>}
        <div ref={end} />
      </div>
      <form className="qs-ask-bar" onSubmit={(e) => { e.preventDefault(); void send(); }}>
        <textarea
          rows={1} value={draft} aria-label="Message" placeholder="Say it however it comes" autoFocus
          onChange={(e) => setDraft(e.target.value)}
          onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) { e.preventDefault(); void send(); } }}
        />
        <button className="qs-round qs-round-primary" aria-label="Send" disabled={!draft.trim() || !!pending || !data}><ArrowUp size={18} strokeWidth={2} /></button>
      </form>
    </main>
  );
}

function Reply({ message }: { message: Message }) {
  const [open, setOpen] = useState<number | null>(null);
  const active = message.citations.find((c) => c.index === open);
  return (
    <article className="qs-reply">
      <Markdown text={message.content} onCite={(n) => setOpen((o) => (o === n ? null : n))} />
      {active && <Source citation={active} />}
    </article>
  );
}

const CERTAINTY: Record<NonNullable<Citation["certainty"]>, string> = {
  stated: "You said this",
  tentative: "You were leaning this way",
  sourced: "From something you kept",
  inferred: "Qel’s guess",
};

function Source({ citation: c }: { citation: Citation }) {
  const times = (c.proof_count ?? 0) > 1 ? `, seen ${c.proof_count} times` : "";
  const link = c.conversation_id
    ? <a href={`#/chat/${c.conversation_id}`}>Open the chat</a>
    : c.document_id && <a href={`#/object/${c.document_id}`}>{c.source === "vault" ? `Open ${c.title || "original"}` : "Open original"}</a>;
  return (
    <aside className="qs-source">
      {c.source === "hindsight" && <span>{c.certainty ? CERTAINTY[c.certainty] : "From memory"}{times}</span>}
      <p>{c.snippet}</p>
      {link}
    </aside>
  );
}

/* ---------- Library ---------- */

const FILTERS = [["", "Everything"], ["note", "Notes"], ["voice_memo", "Voice"], ["link", "Links"], ["image", "Images"], ["pdf", "PDFs"], ["youtube", "YouTube"], ["instagram", "Instagram"]] as const;
const PAGE = 40;

export function Library() {
  const [text, setText] = useState("");
  const [q, setQ] = useState("");
  const [modality, setModality] = useState("");
  const [limit, setLimit] = useState(PAGE);
  useEffect(() => { const t = setTimeout(() => { setQ(text.trim()); setLimit(PAGE); }, 250); return () => clearTimeout(t); }, [text]);
  const { data, error, reload } = useLoad(() => api.objects({ q, modality, limit }), [q, modality, limit], (d) => d.some(stillProcessing));

  return (
    <main className="qs-page qs-narrow">
      <TopBar title="Everything you've kept" />
      <label className="qs-search"><Search size={18} strokeWidth={1.6} aria-hidden /><input type="search" value={text} autoFocus placeholder="Search words, people, places" aria-label="Search" onChange={(e) => setText(e.target.value)} /></label>
      <div className="qs-filters" role="group" aria-label="Filter by type">
        {FILTERS.map(([value, label]) => (
          <button key={value} type="button" className="qs-pill" aria-pressed={modality === value} onClick={() => { setModality(value); setLimit(PAGE); }}>{label}</button>
        ))}
      </div>
      {error && <Notice retry={reload}>{error}</Notice>}
      {data?.length === 0 && <p className="qs-empty">{q ? `Nothing matches “${q}”.` : "Nothing kept here yet."}</p>}
      {data?.map((o) => <ObjectRow key={o.id} object={o} />)}
      {data && data.length === limit && limit < 100 && <button type="button" className="qs-pill qs-wide" onClick={() => setLimit(100)}>Show more</button>}
    </main>
  );
}

/* ---------- Reader ---------- */

export function Reader({ id }: { id: string }) {
  const { data: o, error, reload } = useLoad(() => api.object(id), [id], stillProcessing);
  const [failure, setFailure] = useState<string | null>(null);
  const [confirming, setConfirming] = useState(false);
  const voice = o?.modality === "voice_memo";

  async function act(work: () => Promise<void>, then: () => void) {
    setFailure(null);
    try { await work(); then(); } catch (e) { setFailure(messageOf(e)); }
  }

  return (
    <main className={voice ? "qs-page qs-listen" : "qs-page qs-narrow"}>
      <TopBar title={o ? MODALITY_LABEL[o.modality] : ""}>
        {o?.source_url && <a className="qs-round" href={o.source_url} target="_blank" rel="noreferrer" aria-label="Open the original"><ExternalLink size={18} strokeWidth={1.6} /></a>}
        {o && <button type="button" className="qs-round" aria-label="Delete" onClick={() => setConfirming(true)}><Trash2 size={18} strokeWidth={1.6} /></button>}
      </TopBar>
      {confirming && (
        <div className="qs-notice" role="alertdialog" aria-label="Delete this?">
          <span>Delete this for good? The file and what Qel learned from it go too.</span>
          <button type="button" onClick={() => setConfirming(false)}>Keep it</button>
          <button type="button" onClick={() => void act(() => api.deleteObject(id), () => go("/"))}>Delete</button>
        </div>
      )}
      {error && <Notice retry={reload}>{error}</Notice>}
      {failure && <Notice>{failure}</Notice>}
      {o && (
        <div className={voice ? "qs-listen-grid" : undefined}>
          <article className="qs-read">
            <h2>{o.title || (o.source_url ? host(o.source_url) : "Note")}</h2>
            <p className="qs-meta">
              {new Date(o.recorded_at).toLocaleString(undefined, { dateStyle: "long", timeStyle: "short" })}
              {o.size_bytes > 0 && ` · ${bytes(o.size_bytes)}`}{o.processing_status === "processed" && o.dream_status === "dreamed" && " · Remembered"}
            </p>
            {o.modality === "image" && o.media_url && <img src={o.media_url} alt={o.extracted_text || o.title} />}
            {o.modality === "pdf" && o.media_url && <a className="qs-pill" href={o.media_url} target="_blank" rel="noreferrer">Open the PDF</a>}
            {stillProcessing(o) && <p className="qs-thinking" role="status">{statusLine(o)}</p>}
            {o.processing_status === "failed" && <Notice retry={() => void act(() => api.retryObject(id), reload)}>Qel couldn&rsquo;t read this one. The original is safe.</Notice>}
            {o.raw_text && <div className="qs-body">{o.raw_text}</div>}
            {o.extracted_text && <div className="qs-body">{o.extracted_text}</div>}
            {o.metadata.has_text_layer === false && <p className="qs-meta">This PDF is a scan without readable text, so only its title is searchable.</p>}
          </article>
          {voice && o.media_url && <Player src={o.media_url} />}
        </div>
      )}
    </main>
  );
}

const clock = (s: number) => (Number.isFinite(s) ? `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}` : "–:––");

function Player({ src }: { src: string }) {
  const audio = useRef<HTMLAudioElement>(null);
  const [url] = useState(src); // polling re-signs the URL; keep the first so playback isn't reset
  const [playing, setPlaying] = useState(false);
  const [time, setTime] = useState(0);
  const [length, setLength] = useState(NaN);
  const [rate, setRate] = useState(1);
  const [broken, setBroken] = useState(false);

  // Browser recordings carry no duration header; seeking far past the end makes it known.
  function onMeta() {
    const a = audio.current!;
    if (a.duration === Infinity) {
      a.ontimeupdate = () => { a.ontimeupdate = null; a.currentTime = 0; setLength(a.duration); };
      a.currentTime = 1e7;
    } else setLength(a.duration);
  }
  const skip = (by: number) => { const a = audio.current!; a.currentTime = Math.min(Math.max(0, a.currentTime + by), a.duration || 0); };

  return (
    <div className="qs-player">
      <audio ref={audio} src={url} preload="metadata" onLoadedMetadata={onMeta} onTimeUpdate={(e) => setTime(e.currentTarget.currentTime)}
        onPlay={() => setPlaying(true)} onPause={() => setPlaying(false)} onError={() => setBroken(true)} />
      {broken && <p role="alert">This recording won&rsquo;t play here. Reload the page to try again.</p>}
      <input type="range" aria-label="Position" min={0} max={Number.isFinite(length) ? length : 0} step={0.1} value={Math.min(time, length || 0)}
        style={{ "--at": `${length ? (time / length) * 100 : 0}%` } as React.CSSProperties}
        onChange={(e) => { audio.current!.currentTime = Number(e.target.value); }} />
      <div className="qs-player-times"><span>{clock(time)}</span><span>{clock(length)}</span></div>
      <div className="qs-player-controls">
        <button type="button" className="qs-rate" aria-label={`Speed ${rate} times`} onClick={() => { const next = rate === 1 ? 1.5 : rate === 1.5 ? 2 : 1; audio.current!.playbackRate = next; setRate(next); }}>{rate}×</button>
        <button type="button" aria-label="Back 15 seconds" onClick={() => skip(-15)}><RotateCcw size={26} strokeWidth={1.4} /></button>
        <button type="button" className="qs-play" aria-label={playing ? "Pause" : "Play"} disabled={broken} onClick={() => { const a = audio.current!; if (a.paused) void a.play().catch(() => setBroken(true)); else a.pause(); }}>
          {playing ? <Pause size={24} fill="currentColor" strokeWidth={0} /> : <Play size={24} fill="currentColor" strokeWidth={0} />}
        </button>
        <button type="button" aria-label="Forward 15 seconds" onClick={() => skip(15)}><RotateCw size={26} strokeWidth={1.4} /></button>
        <span className="qs-rate" aria-hidden />
      </div>
    </div>
  );
}

/* ---------- Briefs ---------- */

export function BriefView({ id }: { id: string }) {
  const { data, error, reload } = useLoad(() => api.brief(id), [id]);
  return (
    <main className="qs-page qs-narrow">
      <TopBar title="Brief" back="/briefs" />
      {error && <Notice retry={reload}>{error}</Notice>}
      {data && <article className="qs-read"><h2>{data.title}</h2><p className="qs-meta">Drawn from {data.source_object_ids.length} {data.source_object_ids.length === 1 ? "thing" : "things"} you kept</p><Markdown text={data.body_markdown} /></article>}
    </main>
  );
}

export function Briefs() {
  const [waitingFor, setWaitingFor] = useState<number | null>(null);
  const [note, setNote] = useState<string | null>(null);
  const { data, error, reload } = useLoad(api.briefs, [], (d) => waitingFor !== null && d.length <= waitingFor);

  useEffect(() => {
    if (waitingFor === null) return;
    if (data && data.length > waitingFor) { setWaitingFor(null); return; }
    const t = setTimeout(() => { setWaitingFor(null); setNote("No new brief yet. Qel needs a few remembered captures and a free model quota to write one."); }, 120000);
    return () => clearTimeout(t);
  }, [waitingFor, data]);

  async function write() {
    setNote(null);
    try { await api.writeBrief(); setWaitingFor(data?.length ?? 0); } catch (e) { setNote(messageOf(e)); }
  }

  return (
    <main className="qs-page qs-narrow">
      <TopBar title="Briefs"><button type="button" className="qs-pill" disabled={waitingFor !== null || !data} onClick={() => void write()}>{waitingFor !== null ? "Writing" : "Write one now"}</button></TopBar>
      {error && <Notice retry={reload}>{error}</Notice>}
      {note && <Notice>{note}</Notice>}
      {data?.length === 0 && <p className="qs-empty">Once a day, when there&rsquo;s enough new, Qel writes you a short brief connecting what you kept.</p>}
      {data?.map((b) => (
        <a key={b.id} className="qs-row" href={`#/brief/${b.id}`}><span className="qs-row-main"><span className="qs-row-title">{b.title}</span><span className="qs-row-sub">{b.summary}</span></span></a>
      ))}
    </main>
  );
}

/* ---------- Settings ---------- */

export function SettingsView({ onLock }: { onLock: () => void }) {
  return (
    <main className="qs-page qs-narrow">
      <TopBar title="Settings" />
      <section className="qs-section">
        <h2>Bring in your history</h2>
        <p className="qs-help">Qel reads these for patterns in your taste. Importing the same file twice is safe.</p>
        <Importer source="youtube" label="YouTube watch history" hint="Google Takeout, history as JSON: watch-history.json" />
        <Importer source="instagram" label="Instagram saves" hint="Meta export as JSON: saved_posts.json or saved_collections.json" />
      </section>
      <section className="qs-section">
        <h2>Briefs</h2>
        <a className="qs-row" href="#/briefs"><span className="qs-row-main"><span className="qs-row-title">All briefs</span></span></a>
      </section>
      <button type="button" className="qs-pill qs-wide" onClick={() => { apiKey.clear(); onLock(); }}>Lock Qel on this device</button>
    </main>
  );
}

function Importer({ source, label, hint }: { source: "youtube" | "instagram"; label: string; hint: string }) {
  const input = useRef<HTMLInputElement>(null);
  const [state, setState] = useState<{ busy?: boolean; report?: ImportReport; error?: string }>({});
  async function pick(file?: File) {
    if (!file) return;
    setState({ busy: true });
    try { setState({ report: await api.importHistory(source, file) }); } catch (e) { setState({ error: messageOf(e) }); }
  }
  const r = state.report;
  return (
    <div className="qs-row">
      <span className="qs-row-main">
        <span className="qs-row-title">{label}</span>
        <span className="qs-row-sub qs-wrap" role="status">{state.error ?? (state.busy ? "Importing. Large files take a few minutes" : r ? `${r.created} added, ${r.skipped} already here${r.errors ? `, ${r.errors} failed` : ""}` : hint)}</span>
      </span>
      <input ref={input} type="file" hidden accept="application/json,.json" onChange={(e) => { void pick(e.target.files?.[0]); e.target.value = ""; }} />
      <button type="button" className="qs-pill" disabled={state.busy} onClick={() => input.current?.click()}>Choose file</button>
    </div>
  );
}

/* ---------- Unlock ---------- */

export function Unlock({ onUnlock, notice }: { onUnlock: () => void; notice?: string }) {
  const [key, setKey] = useState("");
  const [error, setError] = useState<string | null>(notice ?? null);
  const [busy, setBusy] = useState(false);
  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    apiKey.set(key.trim());
    try {
      await api.dashboard();
      onUnlock();
    } catch (err) {
      apiKey.clear();
      setError((err as { status?: number }).status === 401 ? "That key doesn't match." : messageOf(err));
      setBusy(false);
    }
  }
  return (
    <main className="qs-unlock">
      <form onSubmit={(e) => void submit(e)}>
        <h1>Qel</h1>
        <p>This is a private space. Enter your access key to open it on this device.</p>
        <input type="password" autoComplete="current-password" value={key} onChange={(e) => setKey(e.target.value)} aria-label="Access key" placeholder="Access key" autoFocus />
        {error && <p className="qs-unlock-error" role="alert">{error}</p>}
        <button className="qs-pill qs-pill-primary qs-wide" disabled={!key.trim() || busy}>{busy ? "Opening" : "Open"}</button>
      </form>
    </main>
  );
}
