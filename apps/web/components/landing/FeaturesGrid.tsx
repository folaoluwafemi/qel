"use client";

import React from "react";
import {
  AcousticPlateSvg,
  MemoryGraphSvg,
  SpatialCanvasSvg,
  DreamOrbitSvg,
} from "./LineArt";

const ARCHITECTURE_PLATES = [
  {
    code: "MOD 01",
    title: "Acoustic & Prosody Pipeline",
    summary:
      "Ingests years of unconstrained voice memos via Whisper transcription while mapping speech rate, pause density, and late-night vocal fatigue.",
    specs: "Whisper Large v3 · WPM Telemetry · Pull Quotes",
    diagram: <AcousticPlateSvg dark className="w-full h-auto" />,
  },
  {
    code: "MOD 02",
    title: "Hindsight Memory Graph",
    summary:
      "Decomposes raw artifacts into sensory atoms, verified entities, and narrative episodes—resolving open epistemic voids asynchronously.",
    specs: "Go v1 Engine · Hindsight Graph · Precision Weighting",
    diagram: <MemoryGraphSvg dark className="w-full h-auto" />,
  },
  {
    code: "MOD 03",
    title: "2D Spatial Thinking Canvas",
    summary:
      "Arrange notes, web clips, and visual pins on a freeform spatial surface with directional Bézier edges synced in real time.",
    specs: "Durable Objects · CRDT Sync · Browser New Tab",
    diagram: <SpatialCanvasSvg dark className="w-full h-auto" />,
  },
  {
    code: "MOD 04",
    title: "Overnight Dream Consolidation",
    summary:
      "Scheduled background passes synthesize recurring themes across months of captures, surfacing unexpected cross-domain links by morning.",
    specs: "Scheduled Worker · Emergent Patterns · Zero Noise",
    diagram: <DreamOrbitSvg dark className="w-full h-auto" />,
  },
];

export function FeaturesGrid() {
  return (
    <section
      id="architecture"
      className="bg-graphite text-[#F4F1EA] py-20 md:py-28 border-b border-white/10"
    >
      <div className="mx-auto max-w-6xl px-6">
        {/* Header */}
        <div className="flex flex-col md:flex-row md:items-end justify-between gap-6 pb-12 border-b border-white/10">
          <div className="max-w-2xl">
            <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-[#9A9CA2]">
              03 · System Architecture
            </p>
            <h2 className="mt-3 font-serif text-[38px] sm:text-[52px] font-normal leading-[1.03] tracking-[-0.02em] text-[#F4F1EA]">
              Engineered like infrastructure.{" "}
              <em className="italic text-[#CFCAC0]">Quiet like paper.</em>
            </h2>
          </div>

          <p className="max-w-sm text-[14px] leading-relaxed text-[#9A9CA2]">
            Four decoupled layers handle capture, longitudinal memory, spatial
            reasoning, and overnight synthesis without getting in your way.
          </p>
        </div>

        {/* Swiss 2x2 hairline grid — crisp technical plates, zero glow */}
        <div className="grid grid-cols-1 md:grid-cols-2 border-l border-r border-b border-white/10 divide-y md:divide-y-0">
          {ARCHITECTURE_PLATES.map((plate, index) => {
            const borderClasses = [
              index % 2 === 0 ? "md:border-r md:border-white/10" : "",
              index < 2 ? "md:border-b md:border-white/10" : "",
            ].join(" ");

            return (
              <div
                key={plate.code}
                className={`p-7 sm:p-9 flex flex-col justify-between bg-graphite ${borderClasses}`}
              >
                <div>
                  <div className="flex items-center justify-between font-mono text-[10px] uppercase tracking-[0.12em] text-[#8E929B]">
                    <span>{plate.code}</span>
                    <span className="text-vermilion">●</span>
                  </div>

                  {/* Line-art drafting container */}
                  <div className="my-6 rounded-lg border border-white/[0.08] bg-[#0D0F14] p-4">
                    {plate.diagram}
                  </div>

                  <h3 className="font-sans text-[19px] font-medium tracking-[-0.015em] text-[#F4F1EA]">
                    {plate.title}
                  </h3>

                  <p className="mt-2.5 text-[14px] leading-[1.65] text-[#A2A5AC]">
                    {plate.summary}
                  </p>
                </div>

                <p className="mt-6 pt-4 border-t border-white/[0.08] font-mono text-[10px] uppercase tracking-[0.1em] text-[#7D8088]">
                  {plate.specs}
                </p>
              </div>
            );
          })}
        </div>

        {/* Bottom technical colophon strip */}
        <div className="mt-8 flex flex-wrap items-center justify-between gap-4 font-mono text-[11px] text-[#8E929B]">
          <span>STACK · GO V1 + POSTGRES + CLOUDFLARE EDGE + R2</span>
          <span>OWNERSHIP · FULL EXPORT · PRIVATE BY DEFAULT</span>
        </div>
      </div>
    </section>
  );
}
