"use client";

import React from "react";
import Link from "next/link";
import { ArrowUpRight } from "lucide-react";
import { QelMark } from "./LineArt";

export function LandingNav() {
  return (
    <header className="sticky top-0 z-50 border-b border-[#171614]/[0.08] bg-paper/90 backdrop-blur-md">
      <div className="mx-auto flex max-w-6xl items-center justify-between px-6 py-4">
        <Link href="/" className="flex items-center gap-2.5 text-warmInk group">
          <QelMark className="h-6 w-6 transition-transform duration-300 group-hover:rotate-12" />
          <span className="font-sans text-[15px] font-semibold tracking-[-0.02em]">
            Qel
          </span>
        </Link>

        <nav className="hidden md:flex items-center gap-8 text-[13px] text-warmInk-muted">
          <a href="#workflow" className="hover:text-warmInk transition-colors">
            Workflow
          </a>
          <a href="#philosophy" className="hover:text-warmInk transition-colors">
            Philosophy
          </a>
          <a href="#architecture" className="hover:text-warmInk transition-colors">
            Architecture
          </a>
          <a href="#stream" className="hover:text-warmInk transition-colors">
            Visual Stream
          </a>
        </nav>

        <div className="flex items-center gap-4">
          <a
            href="https://og-auth.folabuilds.workers.dev/login"
            target="_blank"
            rel="noreferrer"
            className="hidden sm:inline-block text-[13px] text-warmInk-muted hover:text-warmInk transition-colors"
          >
            Sign in
          </a>

          <Link
            href="/app"
            className="inline-flex items-center gap-1.5 rounded-full bg-warmInk px-4 py-2 text-[13px] font-medium text-paper hover:bg-[#2C2A26] transition-colors"
          >
            <span>Open Qel</span>
            <ArrowUpRight className="h-3.5 w-3.5" />
          </Link>
        </div>
      </div>
    </header>
  );
}
