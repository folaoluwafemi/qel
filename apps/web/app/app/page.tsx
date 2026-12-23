"use client";

import React, { useEffect, useState } from "react";
import { apiKey } from "../../lib/qel-api";
import { BriefView, Briefs, Chat, Conversations, Home, Library, Reader, SettingsView, Unlock } from "../../components/shell/views";
import "../../components/shell/shell.css";

/** Hash routes, because the site ships as a static export with no dynamic paths. */
export default function QelApp() {
  const [unlocked, setUnlocked] = useState<boolean | null>(null);
  const [route, setRoute] = useState<string[]>([]);

  useEffect(() => {
    const read = () => { setRoute(window.location.hash.replace(/^#\/?/, "").split("/").filter(Boolean)); window.scrollTo(0, 0); };
    read();
    setUnlocked(!!apiKey.get());
    window.addEventListener("hashchange", read);
    return () => window.removeEventListener("hashchange", read);
  }, []);

  if (unlocked === null) return <div className="qs" />;
  return <div className="qs">{unlocked ? <Route route={route} onLock={() => setUnlocked(false)} /> : <Unlock onUnlock={() => setUnlocked(true)} />}</div>;
}

function Route({ route: [name, id], onLock }: { route: string[]; onLock: () => void }) {
  if (name === "chat" && id) return <Chat key={id} id={id} />;
  if (name === "object" && id) return <Reader key={id} id={id} />;
  if (name === "brief" && id) return <BriefView key={id} id={id} />;
  if (name === "chats") return <Conversations />;
  if (name === "briefs") return <Briefs />;
  if (name === "library") return <Library />;
  if (name === "settings") return <SettingsView onLock={onLock} />;
  return <Home />;
}
