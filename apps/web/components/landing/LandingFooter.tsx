"use client";

import React from "react";
import Link from "next/link";
import { ArrowUp, ArrowUpRight } from "lucide-react";
import { QelMark } from "./LineArt";

export function LandingFooter() {
  const scrollToTop = () => {
    window.scrollTo({ top: 0, behavior: "smooth" });
  };

  return (
    <footer className="bg-paper text-warmInk border-t border-[#151412]/[0.08]">
      <div className="mx-auto max-w-5xl px-5 sm:px-6 pt-14 pb-10 sm:pt-16">
        {/* Minimalist Top Bar */}
        <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-8">
          <div className="flex items-center gap-3">
            <QelMark className="h-5 w-5 text-warmInk" />
            <span className="font-serif text-[20px] font-medium tracking-[-0.02em] text-warmInk">
              Qel
            </span>
            <span className="text-[#151412]/15">·</span>
            <span className="text-[14px] text-warmInk-muted">
              Personal AI that actually knows you.
            </span>
          </div>

          <div className="flex flex-wrap items-center gap-6 text-[13px] text-warmInk-muted">
            <Link
              href="/app"
              className="group inline-flex items-center gap-1 hover:text-warmInk transition-colors"
            >
              <span>Web App</span>
              <ArrowUpRight className="h-3.5 w-3.5 opacity-40 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:opacity-100" />
            </Link>
            <a
              href="https://og-auth.folabuilds.workers.dev/login"
              target="_blank"
              rel="noreferrer"
              className="group inline-flex items-center gap-1 hover:text-warmInk transition-colors"
            >
              <span>Sign in</span>
              <ArrowUpRight className="h-3.5 w-3.5 opacity-40 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:opacity-100" />
            </a>
            <a
              href="https://og-auth.folabuilds.workers.dev"
              target="_blank"
              rel="noreferrer"
              className="group inline-flex items-center gap-1 hover:text-warmInk transition-colors"
            >
              <span>Ogment</span>
              <ArrowUpRight className="h-3.5 w-3.5 opacity-40 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:opacity-100" />
            </a>
            <a
              href="https://qel-api.folabuilds.workers.dev/health"
              target="_blank"
              rel="noreferrer"
              className="group inline-flex items-center gap-1 hover:text-warmInk transition-colors"
            >
              <span>Status</span>
              <ArrowUpRight className="h-3.5 w-3.5 opacity-40 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:opacity-100" />
            </a>

            <button
              type="button"
              onClick={scrollToTop}
              aria-label="Back to top"
              className="group h-8 w-8 rounded-full border border-[#151412]/12 bg-paper-elevated hover:border-[#151412]/35 flex items-center justify-center transition-all duration-200 hover:-translate-y-0.5 active:scale-95"
            >
              <ArrowUp className="h-3.5 w-3.5 text-warmInk-muted group-hover:text-warmInk transition-colors" />
            </button>
          </div>
        </div>

        {/* Quiet, Oversized Etched-Paper Editorial Wordmark */}
        <div className="my-10 sm:my-14 select-none overflow-hidden text-center">
          <div
            className="font-serif text-[120px] sm:text-[196px] md:text-[240px] leading-[0.82] tracking-[-0.04em] font-normal bg-clip-text text-transparent"
            style={{
              backgroundImage:
                "linear-gradient(180deg, rgba(21,20,18,0.16) 0%, rgba(21,20,18,0.08) 55%, rgba(21,20,18,0.03) 100%)",
            }}
          >
            Qel
          </div>
        </div>

        {/* Hairline Colophon */}
        <div className="pt-6 border-t border-[#151412]/[0.07] flex flex-col sm:flex-row items-center justify-between gap-2 font-mono text-[11px] text-warmInk-faint">
          <p>© {new Date().getFullYear()} Qel · Ogment</p>
          <p>Remember everything. Organize nothing.</p>
        </div>
      </div>
    </footer>
  );
}
