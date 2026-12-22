"use client";

import React, { useEffect } from "react";
import Link from "next/link";
import { ArrowUpRight } from "lucide-react";
import { QelMark } from "./LineArt";

function scrollToTarget(id: string, chapterIndex?: number) {
  const el = document.getElementById(id);
  if (!el) return;

  if (typeof chapterIndex === "number") {
    const navH = 57;
    const viewportH = window.innerHeight - navH;
    const top = el.getBoundingClientRect().top + window.scrollY - navH;
    const trackScrollable = Math.max(el.offsetHeight - viewportH, 1);
    const totalChapters = 4;
    const targetScroll =
      top + (chapterIndex / (totalChapters - 1)) * trackScrollable;
    window.scrollTo({ top: targetScroll, behavior: "smooth" });
    return;
  }

  const navH = 57;
  const top = el.getBoundingClientRect().top + window.scrollY - navH;
  window.scrollTo({ top: Math.max(0, top), behavior: "smooth" });
}

export function LandingNav() {
  useEffect(() => {
    if (typeof window !== "undefined" && window.location.hash) {
      window.history.replaceState(null, "", window.location.pathname);
    }
  }, []);

  return (
    <header className="sticky top-0 z-50 h-[var(--nav-h)] border-b border-[#151412]/[0.06] bg-paper/95 backdrop-blur-md">
      <div className="mx-auto flex h-full max-w-5xl items-center justify-between px-5 sm:px-6">
        <Link href="/" className="flex items-center gap-2 text-warmInk group">
          <QelMark className="h-5 w-5 transition-transform duration-300 group-hover:rotate-12" />
          <span className="font-serif text-[22px] font-medium tracking-[-0.02em]">
            Qel
          </span>
        </Link>

        <nav className="hidden md:flex items-center gap-8 text-[14px] text-warmInk-muted">
          <button
            type="button"
            onClick={() => scrollToTarget("promise")}
            className="hover:text-warmInk transition-colors rounded focus:outline-none focus-visible:ring-1 focus-visible:ring-warmInk/30"
          >
            Why Qel
          </button>
          <button
            type="button"
            onClick={() => scrollToTarget("showcase", 0)}
            className="hover:text-warmInk transition-colors rounded focus:outline-none focus-visible:ring-1 focus-visible:ring-warmInk/30"
          >
            Product
          </button>
          <button
            type="button"
            onClick={() => scrollToTarget("showcase", 3)}
            className="hover:text-warmInk transition-colors rounded focus:outline-none focus-visible:ring-1 focus-visible:ring-warmInk/30"
          >
            Taste
          </button>
        </nav>

        <div className="flex items-center gap-3.5 sm:gap-4">
          <a
            href="https://og-auth.folabuilds.workers.dev/login"
            target="_blank"
            rel="noreferrer"
            className="hidden sm:inline-block text-[14px] text-warmInk-muted hover:text-warmInk transition-colors"
          >
            Sign in
          </a>

          <Link
            href="/app"
            className="metallic-pill inline-flex items-center gap-1.5 rounded-full px-4 py-1.5 text-[13px] font-medium text-paper transition-all active:scale-[0.97]"
          >
            <span>Try Qel</span>
            <ArrowUpRight className="h-3.5 w-3.5 text-vermilion-coral" />
          </Link>
        </div>
      </div>
    </header>
  );
}
