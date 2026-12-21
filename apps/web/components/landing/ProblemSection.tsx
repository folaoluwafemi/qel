"use client";

import React from "react";

const COMPARISON_ROWS = [
  {
    dimension: "Capture",
    conventional: "Decide a folder, title, and tags before writing a sentence.",
    qel: "Drop raw voice, images, and links straight into one serene stream.",
  },
  {
    dimension: "Voice archives",
    conventional: "Hours of unlistened memos trapped in phone recordings.",
    qel: "Transcribed verbatim with prosody, pace, and pull quotes indexed.",
  },
  {
    dimension: "Context",
    conventional: "Every new AI chat starts from zero with generic answers.",
    qel: "Longitudinal graph remembers your taste, open loops, and projects.",
  },
  {
    dimension: "Organization",
    conventional: "Brittle databases and wiki maintenance that steals momentum.",
    qel: "Emergent connections and smart spaces assembled automatically.",
  },
];

export function ProblemSection() {
  return (
    <section
      id="philosophy"
      className="bg-paper-stone/55 py-20 md:py-28 border-b border-[#171614]/[0.08]"
    >
      <div className="mx-auto max-w-6xl px-6">
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-12 lg:gap-16 items-start">
          {/* Left editorial manifesto */}
          <div className="lg:col-span-5">
            <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-warmInk-muted">
              02 · Philosophy
            </p>
            <h2 className="mt-3 font-serif text-[38px] sm:text-[48px] font-normal leading-[1.05] tracking-[-0.02em] text-warmInk">
              AI has the whole internet.{" "}
              <em className="italic">It doesn&apos;t have your story.</em>
            </h2>
            <p className="mt-6 text-[15px] leading-[1.7] text-warmInk-body">
              Most productivity software mistakes filing for thinking. You spend
              your sharpest energy maintaining folders, tags, and templates—while
              your real ideas die in the distance between a raw spark and a
              finished move.
            </p>
            <p className="mt-4 text-[15px] leading-[1.7] text-warmInk-body">
              Qel flips the contract: remember everything, organize nothing.
              Your unfinished voice notes, visual obsessions, and half-formed
              hypotheses compound quietly until you&apos;re ready to build.
            </p>

            <blockquote className="mt-8 pt-6 border-t border-[#171614]/15">
              <p className="font-serif text-[22px] leading-[1.3] text-warmInk italic">
                &ldquo;Agency is the capacity to express intent and turn latent
                thought into reality—generatively.&rdquo;
              </p>
              <footer className="mt-3 font-mono text-[10px] uppercase tracking-[0.12em] text-warmInk-muted">
                First Principles · Qel
              </footer>
            </blockquote>
          </div>

          {/* Right tabular ledger */}
          <div className="lg:col-span-7">
            <div className="rounded-xl border border-[#171614]/12 bg-paper-elevated overflow-hidden">
              <div className="grid grid-cols-12 px-5 py-3.5 border-b border-[#171614]/[0.08] bg-paper font-mono text-[10px] uppercase tracking-[0.12em] text-warmInk-muted">
                <div className="col-span-3">Surface</div>
                <div className="col-span-4">Conventional Tools</div>
                <div className="col-span-5 text-warmInk">With Qel</div>
              </div>

              <div className="divide-y divide-[#171614]/[0.08]">
                {COMPARISON_ROWS.map((row) => (
                  <div
                    key={row.dimension}
                    className="grid grid-cols-1 sm:grid-cols-12 gap-2 sm:gap-4 px-5 py-5 text-[13px] leading-relaxed"
                  >
                    <div className="sm:col-span-3 font-mono text-[11px] uppercase tracking-[0.08em] text-warmInk-faint">
                      {row.dimension}
                    </div>
                    <div className="sm:col-span-4 text-warmInk-muted">
                      {row.conventional}
                    </div>
                    <div className="sm:col-span-5 text-warmInk font-medium flex items-start gap-2">
                      <span className="mt-2 h-1.5 w-1.5 rounded-full bg-vermilion shrink-0" />
                      <span>{row.qel}</span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
