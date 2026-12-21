"use client";

import React from "react";
import Link from "next/link";
import { QelMark } from "./LineArt";

export function LandingFooter() {
  return (
    <footer className="bg-paper border-t border-[#171614]/[0.08] py-12 text-[13px] text-warmInk-muted">
      <div className="mx-auto max-w-6xl px-6">
        <div className="flex flex-col sm:flex-row items-start sm:items-center justify-between gap-6">
          <div className="flex items-center gap-3">
            <QelMark className="h-5 w-5 text-warmInk" />
            <span className="font-sans font-semibold text-warmInk">Qel</span>
            <span className="text-[#171614]/20">/</span>
            <span>Personal Cognitive OS &amp; Sovereign Thinking Partner</span>
          </div>

          <div className="flex flex-wrap items-center gap-6">
            <Link href="/app" className="hover:text-warmInk transition-colors">
              Web App
            </Link>
            <a
              href="https://og-auth.folabuilds.workers.dev"
              target="_blank"
              rel="noreferrer"
              className="hover:text-warmInk transition-colors"
            >
              OG Auth
            </a>
            <a
              href="https://qel-api.folabuilds.workers.dev/health"
              target="_blank"
              rel="noreferrer"
              className="hover:text-warmInk transition-colors"
            >
              API Health
            </a>
            <a
              href="https://github.com"
              target="_blank"
              rel="noreferrer"
              className="hover:text-warmInk transition-colors"
            >
              GitHub
            </a>
          </div>
        </div>

        <div className="mt-8 pt-6 border-t border-[#171614]/[0.06] flex flex-col sm:flex-row items-start sm:items-center justify-between gap-2 font-mono text-[11px] text-warmInk-faint">
          <p>© {new Date().getFullYear()} Qel · Ogment</p>
          <p>Remember everything. Organize nothing.</p>
        </div>
      </div>
    </footer>
  );
}
