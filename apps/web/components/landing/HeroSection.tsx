"use client";

import React from "react";
import Link from "next/link";
import { ArrowRight, ArrowUpRight } from "lucide-react";

const EXTRACTED_SWATCHES = ["#E7E1D6", "#C2B6A4", "#B8643E", "#2A2622"];

export function HeroSection() {
  return (
    <section className="relative bg-paper pt-8 pb-20 md:pt-12 md:pb-28 border-b border-[#171614]/[0.08]">
      <div className="mx-auto max-w-6xl px-6">
        {/* Top technical index bar */}
        <div className="flex flex-wrap items-center justify-between gap-2 pb-6 mb-10 md:mb-14 border-b border-[#171614]/[0.08] font-mono text-[11px] uppercase tracking-[0.12em] text-warmInk-muted">
          <span className="flex items-center gap-2">
            <span className="inline-block h-1.5 w-1.5 rounded-full bg-vermilion" />
            <span>Index 00 — Personal Cognitive OS</span>
          </span>
          <span className="hidden sm:inline">
            Sovereign Memory · Zero Folders · Active Sparring
          </span>
        </div>

        {/* 12-column asymmetric editorial split */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 lg:gap-10 items-start">
          {/* Left column: Editorial serif display & intent */}
          <div className="lg:col-span-7 flex flex-col justify-between lg:pt-4">
            <div>
              <h1 className="font-serif text-[52px] sm:text-[68px] lg:text-[80px] font-normal leading-[0.96] tracking-[-0.025em] text-warmInk">
                Your mind,
                <br />
                without the{" "}
                <em className="italic text-warmInk">filing tax.</em>
              </h1>

              <p className="mt-7 max-w-xl text-[16px] sm:text-[17px] leading-[1.6] text-warmInk-body font-normal">
                Qel is a sovereign memory layer and thinking partner. Pour in
                2am voice memos, visual references, links, and half-formed
                notes—it connects the longitudinal story of your thinking and
                helps you act on what matters.
              </p>

              {/* Action pair */}
              <div className="mt-9 flex flex-col sm:flex-row items-stretch sm:items-center gap-3">
                <Link
                  href="/app"
                  className="inline-flex items-center justify-center gap-2 rounded-full bg-warmInk px-6 py-3.5 text-[14px] font-medium text-paper hover:bg-[#2C2A26] transition-colors"
                >
                  <span>Start in Qel</span>
                  <ArrowRight className="h-4 w-4" />
                </Link>

                <a
                  href="https://og-auth.folabuilds.workers.dev/login"
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center justify-center gap-2 rounded-full border border-[#171614]/15 bg-paper-elevated px-6 py-3.5 text-[14px] font-medium text-warmInk hover:border-[#171614]/35 transition-colors"
                >
                  <span>Sign in with OG Auth</span>
                  <ArrowUpRight className="h-3.5 w-3.5 text-warmInk-muted" />
                </a>
              </div>
            </div>

            {/* Quiet 3-column architectural spec strip */}
            <div className="mt-14 lg:mt-20 pt-7 border-t border-[#171614]/[0.08] grid grid-cols-1 sm:grid-cols-3 gap-6">
              <div>
                <p className="font-mono text-[10px] uppercase tracking-[0.12em] text-warmInk-faint">
                  01 · Acoustic
                </p>
                <p className="mt-1.5 text-[13px] font-medium text-warmInk">
                  Voice &amp; prosody archive
                </p>
                <p className="mt-0.5 text-[12px] leading-relaxed text-warmInk-muted">
                  Verbatim transcripts plus cadence, pause density, and energy.
                </p>
              </div>
              <div>
                <p className="font-mono text-[10px] uppercase tracking-[0.12em] text-warmInk-faint">
                  02 · Aesthetic
                </p>
                <p className="mt-1.5 text-[13px] font-medium text-warmInk">
                  Visual taste indexing
                </p>
                <p className="mt-0.5 text-[12px] leading-relaxed text-warmInk-muted">
                  Search saved references by mood, palette, or screenshot OCR.
                </p>
              </div>
              <div>
                <p className="font-mono text-[10px] uppercase tracking-[0.12em] text-warmInk-faint">
                  03 · Sovereign
                </p>
                <p className="mt-1.5 text-[13px] font-medium text-warmInk">
                  Zero folder hierarchy
                </p>
                <p className="mt-0.5 text-[12px] leading-relaxed text-warmInk-muted">
                  No manual tagging. Emergent graph built on your own history.
                </p>
              </div>
            </div>
          </div>

          {/* Right column: Editorial framed plate */}
          <div className="lg:col-span-5">
            <div className="relative rounded-xl border border-[#171614]/12 bg-paper-elevated p-3">
              {/* Top plate registration header */}
              <div className="flex items-center justify-between px-1.5 pb-2.5 font-mono text-[10px] uppercase tracking-[0.1em] text-warmInk-muted">
                <span>Plate 01 · Captured Reference</span>
                <span>02:40 AM</span>
              </div>

              {/* Curated editorial photo */}
              <div className="relative aspect-[4/5] w-full overflow-hidden rounded-lg bg-paper-stone">
                <img
                  src="/images/editorial-hero.jpg"
                  alt="Sunlit travertine studio ledge with an open sketchbook, black fine-liner pen, and terracotta cup"
                  className="h-full w-full object-cover"
                />

                {/* Minimal drafting corner ticks (no blur, no glow) */}
                <div className="pointer-events-none absolute inset-3 border border-white/25 rounded-sm" />
              </div>

              {/* Clean indexed telemetry footer */}
              <div className="mt-3 pt-3 border-t border-[#171614]/[0.08] px-1.5 flex items-center justify-between gap-4">
                <div className="min-w-0">
                  <p className="text-[12px] font-medium text-warmInk truncate">
                    Studio direction &amp; quiet paper surfaces
                  </p>
                  <p className="mt-0.5 font-mono text-[10px] text-warmInk-muted">
                    LINKED TO 3 VOICE NOTES · Π 1.00
                  </p>
                </div>

                {/* Extracted 4-color earthy palette */}
                <div
                  className="flex items-center gap-1 shrink-0"
                  aria-label="Extracted color palette"
                >
                  {EXTRACTED_SWATCHES.map((hex) => (
                    <span
                      key={hex}
                      title={hex}
                      className="h-4 w-4 rounded-sm border border-[#171614]/15"
                      style={{ backgroundColor: hex }}
                    />
                  ))}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
