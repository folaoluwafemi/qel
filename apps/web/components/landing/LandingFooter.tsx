"use client";

import React from "react";
import Link from "next/link";
import { ArrowUp, ArrowUpRight } from "lucide-react";
import { QelMark } from "./LineArt";

const FOOTER_LINKS = [
  { label: "Web App", href: "/app", internal: true },
  {
    label: "Sign in",
    href: "https://og-auth.folabuilds.workers.dev/login",
    internal: false,
  },
  {
    label: "Ogment",
    href: "https://og-auth.folabuilds.workers.dev",
    internal: false,
  },
  {
    label: "Status",
    href: "https://qel-api.folabuilds.workers.dev/health",
    internal: false,
  },
];

export function LandingFooter() {
  const scrollToTop = () => {
    window.scrollTo({ top: 0, behavior: "smooth" });
  };

  return (
    <footer className="bg-paper text-warmInk border-t border-[#151412]/[0.08] shrink-0">
      <div className="mx-auto max-w-5xl px-5 sm:px-6 pt-10 pb-8 sm:pt-14 sm:pb-10">
        {/* Top Brand + Links Row */}
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-7 sm:gap-8">
          <div className="flex items-start sm:items-center justify-between gap-4">
            <div>
              <div className="flex items-center gap-2.5">
                <QelMark className="h-5 w-5 text-warmInk shrink-0" />
                <span className="font-serif text-[22px] font-medium tracking-[-0.02em] text-warmInk leading-none">
                  Qel
                </span>
                <span className="hidden sm:inline text-[#151412]/15">·</span>
                <span className="hidden sm:inline text-[14px] text-warmInk-muted">
                  Personal AI that actually knows you.
                </span>
              </div>
              <p className="mt-1.5 sm:hidden text-[13px] text-warmInk-muted">
                Personal AI that actually knows you.
              </p>
            </div>

            <button
              type="button"
              onClick={scrollToTop}
              aria-label="Back to top"
              className="sm:hidden h-9 w-9 rounded-full border border-[#151412]/12 bg-paper-elevated active:scale-95 flex items-center justify-center shrink-0"
            >
              <ArrowUp className="h-4 w-4 text-warmInk-body" />
            </button>
          </div>

          {/* 2x2 balanced grid on mobile, clean horizontal row on desktop */}
          <div className="grid grid-cols-2 gap-x-8 gap-y-3 sm:flex sm:items-center sm:gap-6 text-[14px] sm:text-[13px] text-warmInk-body sm:text-warmInk-muted">
            {FOOTER_LINKS.map((link) =>
              link.internal ? (
                <Link
                  key={link.label}
                  href={link.href}
                  className="group inline-flex items-center justify-between sm:justify-start gap-1 py-1 sm:py-0 border-b border-[#151412]/[0.06] sm:border-0 hover:text-warmInk transition-colors"
                >
                  <span>{link.label}</span>
                  <ArrowUpRight className="h-3.5 w-3.5 opacity-45 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:opacity-100" />
                </Link>
              ) : (
                <a
                  key={link.label}
                  href={link.href}
                  target="_blank"
                  rel="noreferrer"
                  className="group inline-flex items-center justify-between sm:justify-start gap-1 py-1 sm:py-0 border-b border-[#151412]/[0.06] sm:border-0 hover:text-warmInk transition-colors"
                >
                  <span>{link.label}</span>
                  <ArrowUpRight className="h-3.5 w-3.5 opacity-45 transition-transform duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:opacity-100" />
                </a>
              )
            )}

            <button
              type="button"
              onClick={scrollToTop}
              aria-label="Back to top"
              className="hidden sm:flex group h-8 w-8 rounded-full border border-[#151412]/12 bg-paper-elevated hover:border-[#151412]/35 items-center justify-center transition-all duration-200 hover:-translate-y-0.5 active:scale-95"
            >
              <ArrowUp className="h-3.5 w-3.5 text-warmInk-muted group-hover:text-warmInk transition-colors" />
            </button>
          </div>
        </div>

        {/* Monumental Etched-Paper Editorial Wordmark */}
        <div className="mt-10 mb-7 sm:my-12 select-none overflow-hidden text-center">
          <div
            className="font-serif text-[148px] sm:text-[192px] md:text-[236px] leading-[0.8] tracking-[-0.04em] font-normal bg-clip-text text-transparent"
            style={{
              backgroundImage:
                "linear-gradient(180deg, rgba(21,20,18,0.17) 0%, rgba(21,20,18,0.08) 58%, rgba(21,20,18,0.025) 100%)",
            }}
          >
            Qel
          </div>
        </div>

        {/* Single-row Hairline Colophon */}
        <div className="pt-5 border-t border-[#151412]/[0.08] flex items-center justify-between gap-4 font-mono text-[11px] text-warmInk-muted">
          <p>© {new Date().getFullYear()} Qel</p>
          <p className="hidden sm:block text-warmInk-faint">
            Remember everything. Organize nothing.
          </p>
          <p>Ogment</p>
        </div>
      </div>
    </footer>
  );
}
