"use client";

import React, { useState } from "react";
import { AcousticPlateSvg, EpistemicDiagramSvg } from "./LineArt";

type ModalityId = "give" | "receive" | "do";

interface ModalityItem {
  id: ModalityId;
  index: string;
  verb: string;
  title: string;
  summary: string;
  meta: string;
}

const MODALITIES: ModalityItem[] = [
  {
    id: "give",
    index: "01",
    verb: "Give → Qel",
    title: "Capture without structure",
    summary:
      "Drop raw voice memos, visual pins, screenshots, and web clippings the second they hit. Zero folders, zero naming anxiety.",
    meta: "Cmd+Shift+S · Voice · Browser · Mobile Share",
  },
  {
    id: "receive",
    index: "02",
    verb: "Receive ← Qel",
    title: "Recall with epistemic precision",
    summary:
      "Qel separates verified facts from humble inferences and tracks open questions silently—resolving them automatically when future notes arrive.",
    meta: "Semantic Recall · Color Index · Open Void Sockets",
  },
  {
    id: "do",
    index: "03",
    verb: "Do → with Qel",
    title: "Spar with a partner that knows you",
    summary:
      "No stateless generic prompts. Qel reasons over months of your actual voice notes, taste, and backlog to surface the next move.",
    meta: "Longitudinal Context · Backlog Triage · Drafting",
  },
];

export function ModalitiesSection() {
  const [active, setActive] = useState<ModalityId>("give");

  return (
    <section
      id="workflow"
      className="bg-paper py-20 md:py-28 border-b border-[#171614]/[0.08]"
    >
      <div className="mx-auto max-w-6xl px-6">
        {/* Section header */}
        <div className="max-w-2xl mb-14">
          <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-warmInk-muted">
            01 · Three Modalities
          </p>
          <h2 className="mt-3 font-serif text-[38px] sm:text-[50px] font-normal leading-[1.04] tracking-[-0.02em] text-warmInk">
            Give, receive, and act—in one continuous loop.
          </h2>
        </div>

        {/* Interactive 12-col workbench */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-8 items-start">
          {/* Left rail: 3 numbered tabs */}
          <div className="lg:col-span-5 divide-y divide-[#171614]/[0.08] border-y border-[#171614]/[0.08]">
            {MODALITIES.map((item) => {
              const isSelected = active === item.id;
              return (
                <button
                  key={item.id}
                  type="button"
                  onClick={() => setActive(item.id)}
                  className={`w-full text-left py-6 pl-4 pr-3 transition-colors relative ${
                    isSelected ? "bg-paper-elevated" : "hover:bg-paper-elevated/60"
                  }`}
                >
                  {/* Sharp non-glowing vermilion active rule */}
                  <span
                    className={`absolute left-0 top-0 bottom-0 w-[2px] transition-colors ${
                      isSelected ? "bg-vermilion" : "bg-transparent"
                    }`}
                  />

                  <div className="flex items-center justify-between font-mono text-[11px] uppercase tracking-[0.1em]">
                    <span
                      className={
                        isSelected ? "text-vermilion font-medium" : "text-warmInk-faint"
                      }
                    >
                      {item.index} / {item.verb}
                    </span>
                  </div>

                  <h3 className="mt-2 font-sans text-[17px] font-medium tracking-[-0.015em] text-warmInk">
                    {item.title}
                  </h3>

                  <p className="mt-2 text-[14px] leading-relaxed text-warmInk-muted">
                    {item.summary}
                  </p>

                  <p className="mt-3 font-mono text-[10px] text-warmInk-faint">
                    {item.meta}
                  </p>
                </button>
              );
            })}
          </div>

          {/* Right stage: Specimen plate */}
          <div className="lg:col-span-7">
            <div className="rounded-xl border border-[#171614]/12 bg-paper-elevated overflow-hidden">
              {/* Plate header */}
              <div className="flex items-center justify-between px-5 py-3.5 border-b border-[#171614]/[0.08] bg-paper-stone/50 font-mono text-[11px] text-warmInk-muted">
                <span>
                  {active === "give" && "SPECIMEN 01 — MULTI-MODAL INGESTION"}
                  {active === "receive" && "SPECIMEN 02 — META-CONTEXT ENVELOPE"}
                  {active === "do" && "SPECIMEN 03 — SOVEREIGN SPARRING SESSION"}
                </span>
                <span className="text-warmInk-faint">LIVE MODEL</span>
              </div>

              {/* Stage body */}
              <div className="p-6 sm:p-8 min-h-[380px] flex flex-col justify-between">
                {active === "give" && (
                  <div className="space-y-6">
                    {/* Voice note contour card */}
                    <div className="rounded-lg border border-[#171614]/[0.09] bg-paper p-4">
                      <div className="flex items-center justify-between font-mono text-[10px] uppercase tracking-[0.1em] text-warmInk-muted mb-2">
                        <span>Voice Memo · Late Walk</span>
                        <span>02:40 · Verbatim</span>
                      </div>
                      <AcousticPlateSvg dark={false} className="w-full h-auto" />
                      <p className="mt-3 text-[13px] leading-relaxed text-warmInk-body">
                        &ldquo;Design in the age of AI is packaging the story of
                        your own taste and lived observations—not generating
                        averages from the internet.&rdquo;
                      </p>
                    </div>

                    {/* Paired visual pin + quick note */}
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                      <div className="rounded-lg border border-[#171614]/[0.09] bg-paper p-3 flex items-center gap-3">
                        <img
                          src="/images/editorial-taste.jpg"
                          alt="Minimalist ceramic vessels on linen"
                          className="h-16 w-16 rounded object-cover shrink-0"
                        />
                        <div className="min-w-0">
                          <p className="font-mono text-[10px] uppercase tracking-[0.08em] text-warmInk-faint">
                            Visual Pin
                          </p>
                          <p className="text-[13px] font-medium text-warmInk truncate mt-0.5">
                            Matte clay &amp; raw linen
                          </p>
                          <div className="mt-1.5 flex gap-1">
                            {["#EFECE6", "#C8BAA6", "#A96342", "#2C2925"].map(
                              (c) => (
                                <span
                                  key={c}
                                  className="h-2.5 w-2.5 rounded-xs border border-[#171614]/15"
                                  style={{ backgroundColor: c }}
                                />
                              )
                            )}
                          </div>
                        </div>
                      </div>

                      <div className="rounded-lg border border-[#171614]/[0.09] bg-paper p-3.5 flex flex-col justify-between">
                        <p className="font-mono text-[10px] uppercase tracking-[0.08em] text-warmInk-faint">
                          Web Clipping · Cmd+Shift+S
                        </p>
                        <p className="mt-1.5 text-[13px] text-warmInk leading-snug">
                          Dieter Rams — Ten principles for good design &amp;
                          unobtrusive instruments.
                        </p>
                      </div>
                    </div>
                  </div>
                )}

                {active === "receive" && (
                  <div className="space-y-6">
                    <div>
                      <p className="text-[14px] leading-relaxed text-warmInk-body">
                        Every memory in Qel is precision-weighted. Instead of
                        hallucinating certainty or interrupting you with
                        follow-up questions, Qel leaves open questions as quiet
                        sockets and closes them later when you naturally mention
                        the answer.
                      </p>
                    </div>

                    <div className="rounded-lg border border-[#171614]/[0.09] bg-paper p-4">
                      <EpistemicDiagramSvg className="w-full h-auto" />
                    </div>

                    <div className="grid grid-cols-3 gap-3 pt-2 border-t border-[#171614]/[0.08] font-mono text-[10px] text-warmInk-muted">
                      <div>
                        <span className="block text-warmInk font-medium">
                          Π = 1.00
                        </span>
                        Direct verbatim fact
                      </div>
                      <div>
                        <span className="block text-warmInk font-medium">
                          Π ≈ 0.88
                        </span>
                        Cross-episode inference
                      </div>
                      <div>
                        <span className="block text-vermilion font-medium">
                          OPEN SOCKET
                        </span>
                        Resolved asynchronously
                      </div>
                    </div>
                  </div>
                )}

                {active === "do" && (
                  <div className="rounded-lg bg-graphite text-[#F4F1EA] p-5 sm:p-6 border border-white/10 space-y-5 font-mono text-[12px]">
                    <div className="flex items-center justify-between text-[10px] uppercase tracking-[0.1em] text-[#9A9CA2] pb-3 border-b border-white/10">
                      <span className="flex items-center gap-2">
                        <span className="h-1.5 w-1.5 rounded-full bg-vermilion" />
                        <span>Thinking Partner · Grounded</span>
                      </span>
                      <span>142 ARTIFACTS IN SCOPE</span>
                    </div>

                    <div className="space-y-4 leading-relaxed">
                      <div>
                        <span className="text-[#8E929B] block text-[10px] uppercase mb-1">
                          You
                        </span>
                        <p className="font-sans text-[14px] text-[#F4F1EA]">
                          I want to rethink the Qel homepage. Everything feels
                          too loud and generic right now.
                        </p>
                      </div>

                      <div className="border-l border-vermilion pl-4 space-y-2.5">
                        <span className="text-vermilion block text-[10px] uppercase">
                          Qel · Synthesizing 3 past checkpoints
                        </span>
                        <p className="font-sans text-[14px] text-[#E6E2DA] leading-relaxed">
                          Look at your October voice note and the architectural
                          references you pinned—you consistently gravitate
                          toward warm paper surfaces, serif editorial pacing,
                          and quiet hairlines with a single vermilion accent.
                        </p>
                        <div className="rounded border border-white/10 bg-graphite-elevated p-3 text-[11px] text-[#C8C4BC] space-y-1">
                          <p className="text-[#F4F1EA]">
                            Suggested direction:
                          </p>
                          <p>
                            1. Strip neon gradients &amp; glowing status dots.
                          </p>
                          <p>
                            2. Lead with editorial paper + one dark technical
                            architecture band.
                          </p>
                          <p>
                            3. Use crisp 1px architectural diagrams instead of
                            generic icon cards.
                          </p>
                        </div>
                      </div>
                    </div>
                  </div>
                )}
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
