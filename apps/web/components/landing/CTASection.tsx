"use client";

import React from "react";
import Link from "next/link";
import { ArrowRight, ArrowUpRight } from "lucide-react";
import { ColophonCompassSvg } from "./LineArt";

export function CTASection() {
  return (
    <section className="bg-paper py-20 md:py-28">
      <div className="mx-auto max-w-6xl px-6">
        <div className="relative overflow-hidden rounded-2xl border border-[#171614]/15 bg-paper-elevated px-8 py-14 sm:px-14 sm:py-20">
          {/* Quiet geometric line-art watermark (zero glow) */}
          <div className="pointer-events-none hidden md:block absolute -right-12 top-1/2 -translate-y-1/2 w-[340px] text-warmInk">
            <ColophonCompassSvg className="w-full h-auto" />
          </div>

          <div className="relative max-w-xl">
            <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-warmInk-muted flex items-center gap-2">
              <span className="h-1.5 w-1.5 rounded-full bg-vermilion" />
              <span>Begin</span>
            </p>

            <h2 className="mt-4 font-serif text-[40px] sm:text-[56px] font-normal leading-[1.02] tracking-[-0.025em] text-warmInk">
              Close the distance between thought and action.
            </h2>

            <p className="mt-5 text-[15px] sm:text-[16px] leading-[1.65] text-warmInk-body">
              Start with an empty, calm stream. Drop your first voice note,
              saved reference, or half-formed idea—and let Qel build a memory
              that is unmistakably yours.
            </p>

            <div className="mt-8 flex flex-col sm:flex-row items-stretch sm:items-center gap-3">
              <Link
                href="/app"
                className="inline-flex items-center justify-center gap-2 rounded-full bg-warmInk px-7 py-3.5 text-[14px] font-medium text-paper hover:bg-[#2C2A26] transition-colors"
              >
                <span>Open Qel</span>
                <ArrowRight className="h-4 w-4" />
              </Link>

              <a
                href="https://og-auth.folabuilds.workers.dev/login"
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center justify-center gap-2 rounded-full border border-[#171614]/15 bg-paper px-6 py-3.5 text-[14px] font-medium text-warmInk hover:border-[#171614]/35 transition-colors"
              >
                <span>Sign in with OG Auth</span>
                <ArrowUpRight className="h-3.5 w-3.5 text-warmInk-muted" />
              </a>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
