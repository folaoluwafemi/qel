"use client";

import React from "react";

export function EditorialStreamSection() {
  return (
    <section
      id="stream"
      className="bg-paper py-20 md:py-28 border-b border-[#171614]/[0.08]"
    >
      <div className="mx-auto max-w-6xl px-6">
        {/* Header */}
        <div className="flex flex-col md:flex-row md:items-end justify-between gap-6 mb-14">
          <div className="max-w-xl">
            <p className="font-mono text-[11px] uppercase tracking-[0.12em] text-warmInk-muted">
              04 · Visual Stream &amp; Serendipity
            </p>
            <h2 className="mt-3 font-serif text-[38px] sm:text-[50px] font-normal leading-[1.04] tracking-[-0.02em] text-warmInk">
              A calm place to live with your taste.
            </h2>
          </div>

          <p className="max-w-sm text-[14px] leading-relaxed text-warmInk-muted">
            Articles stripped to clean typography, visual references indexed by
            palette, and forgotten notes resurfaced right when they become
            relevant again.
          </p>
        </div>

        {/* Asymmetric editorial masonry showcase */}
        <div className="grid grid-cols-1 md:grid-cols-12 gap-6 items-stretch">
          {/* Large architectural visual plate */}
          <figure className="md:col-span-7 rounded-xl border border-[#171614]/12 bg-paper-elevated p-3 flex flex-col justify-between">
            <div className="aspect-[16/10] w-full overflow-hidden rounded-lg bg-paper-stone">
              <img
                src="/images/editorial-space.jpg"
                alt="Minimalist travertine staircase and warm plaster wall sliced by afternoon shadow"
                className="h-full w-full object-cover"
              />
            </div>
            <figcaption className="mt-3 px-1.5 flex items-center justify-between gap-4">
              <div>
                <p className="text-[13px] font-medium text-warmInk">
                  Light planes &amp; quiet geometry
                </p>
                <p className="font-mono text-[10px] uppercase tracking-[0.08em] text-warmInk-muted mt-0.5">
                  Visual Space · Architecture · Auto-Indexed
                </p>
              </div>
              <div className="flex items-center gap-1">
                {["#EAE5DC", "#C8B8A2", "#B56241", "#26231F"].map((hex) => (
                  <span
                    key={hex}
                    className="h-3.5 w-3.5 rounded-xs border border-[#171614]/15"
                    style={{ backgroundColor: hex }}
                  />
                ))}
              </div>
            </figcaption>
          </figure>

          {/* Right stacked cards: reading excerpt + still-life pin */}
          <div className="md:col-span-5 flex flex-col gap-6">
            {/* Serene reading / reflection card */}
            <article className="rounded-xl border border-[#171614]/12 bg-paper-elevated p-6 flex-1 flex flex-col justify-between">
              <div>
                <div className="flex items-center justify-between font-mono text-[10px] uppercase tracking-[0.1em] text-warmInk-faint">
                  <span>Serendipity Spark</span>
                  <span>Saved 4 months ago</span>
                </div>
                <p className="mt-4 font-serif text-[25px] leading-[1.24] text-warmInk">
                  &ldquo;You don&apos;t need a better filing system. You need a
                  surface that lets unfinished thoughts stay alive until they
                  meet each other.&rdquo;
                </p>
              </div>
              <div className="mt-5 pt-4 border-t border-[#171614]/[0.08] flex items-center justify-between font-mono text-[10px] text-warmInk-muted">
                <span>VOICE MEMO · 01:14 AM</span>
                <span className="text-vermilion">CONNECTED TO 2 NOTES</span>
              </div>
            </article>

            {/* Still-life material pin */}
            <figure className="rounded-xl border border-[#171614]/12 bg-paper-elevated p-3 flex items-center gap-4">
              <img
                src="/images/editorial-taste.jpg"
                alt="Matte ceramic bowl, terracotta cylinder, and cedar wood on pale linen"
                className="h-24 w-28 rounded-lg object-cover shrink-0"
              />
              <figcaption className="min-w-0 pr-2">
                <p className="font-mono text-[10px] uppercase tracking-[0.1em] text-warmInk-faint">
                  Material Reference
                </p>
                <p className="mt-1 text-[14px] font-medium text-warmInk leading-snug">
                  Tactile ceramic &amp; linen palette study
                </p>
                <p className="mt-1.5 font-mono text-[10px] text-warmInk-muted">
                  #F3EFE8 · #A96342 · #2A2724
                </p>
              </figcaption>
            </figure>
          </div>
        </div>
      </div>
    </section>
  );
}
