import React, { useEffect, useState } from "react";
import { APP_URL, capture, getKey, NeedsKeyError, setKey } from "../../lib/qel";

export function App() {
  const [ready, setReady] = useState<"loading" | "key" | "save">("loading");
  const [tab, setTab] = useState({ title: "", url: "" });
  const [note, setNote] = useState("");
  const [keyDraft, setKeyDraft] = useState("");
  const [state, setState] = useState<{ kind: "idle" | "busy" | "done" | "error"; text?: string }>({ kind: "idle" });

  useEffect(() => {
    void getKey().then((k) => setReady(k ? "save" : "key"));
    void chrome.tabs.query({ active: true, currentWindow: true }).then(([t]) => setTab({ title: t?.title ?? "", url: t?.url ?? "" }));
  }, []);

  async function save() {
    setState({ kind: "busy" });
    try {
      const { created } = await capture({ title: tab.title, source_url: tab.url, raw_text: note.trim() });
      setState({ kind: "done", text: created ? "Kept" : "Already kept" });
      setTimeout(() => window.close(), 1000);
    } catch (err) {
      if (err instanceof NeedsKeyError) setReady("key");
      setState({ kind: "error", text: err instanceof Error ? err.message : "Couldn't save this page" });
    }
  }

  if (ready === "loading") return <div className="qel-popup" />;

  if (ready === "key") {
    return (
      <form className="qel-popup" onSubmit={(e) => { e.preventDefault(); void setKey(keyDraft).then(() => { setReady("save"); setState({ kind: "idle" }); }); }}>
        <h1>Qel</h1>
        <p>Paste your access key once to save from this browser.</p>
        <input type="password" value={keyDraft} onChange={(e) => setKeyDraft(e.target.value)} aria-label="Access key" placeholder="Access key" autoFocus />
        <button className="primary" disabled={!keyDraft.trim()}>Connect</button>
      </form>
    );
  }

  const savable = /^https?:/.test(tab.url);
  return (
    <form className="qel-popup" onSubmit={(e) => { e.preventDefault(); void save(); }}>
      <h1>{tab.title || "This page"}</h1>
      {savable
        ? <textarea rows={3} value={note} onChange={(e) => setNote(e.target.value)} aria-label="Why you're keeping it" placeholder="Why you're keeping it (optional)" autoFocus />
        : <p>Qel can only keep web pages.</p>}
      {state.kind === "error" && <p className="error" role="alert">{state.text}</p>}
      <button className="primary" disabled={!savable || state.kind === "busy" || state.kind === "done"}>
        {state.kind === "done" ? state.text : state.kind === "busy" ? "Keeping" : "Keep this page"}
      </button>
      <a href={APP_URL} target="_blank" rel="noreferrer">Open Qel</a>
    </form>
  );
}
