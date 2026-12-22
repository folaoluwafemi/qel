"use client";

import React, { useState } from "react";
import Link from "next/link";
import { ArrowRight } from "lucide-react";

export function CTASection() {
  const [spot, setSpot] = useState({ x: 50, y: 50 });

  const handleMove = (e: React.MouseEvent<HTMLDivElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    setSpot({
      x: ((e.clientX - rect.left) / rect.width) * 100,
      y: ((e.clientY - rect.top) / rect.height) * 100,
    });
  };

  return (
    <section className="flex-1 flex items-center bg-paper py-10 sm:py-16 border-t border-[#151412]/[0.06]">
      <div className="mx-auto w-full max-w-5xl px-4 sm:px-6">
        <div
          onMouseMove={handleMove}
          onMouseLeave={() => setSpot({ x: 50, y: 50 })}
          className="metallic-dark-shell relative overflow-hidden rounded-[24px] sm:rounded-[28px] px-6 py-12 sm:px-14 sm:py-20 text-center"
        >
          {/* Live pointer-tracking brushed-metal specular glint */}
          <div
            className="pointer-events-none absolute inset-0 transition-opacity duration-300"
            style={{
              background: `radial-gradient(460px circle at ${spot.x}% ${spot.y}%, rgba(255,255,255,0.12), rgba(255,92,36,0.08) 38%, transparent 70%)`,
            }}
          />

          <div className="relative z-10">
            <div className="inline-flex items-center gap-1.5 mb-5">
              <span className="h-2.5 w-2.5 rounded-full bg-vermilion" />
              <span className="h-2.5 w-2.5 rounded-full bg-amberGold" />
              <span className="h-2.5 w-2.5 rounded-full bg-sage" />
              <span className="h-2.5 w-2.5 rounded-full bg-cobalt" />
              <span className="h-2.5 w-2.5 rounded-full bg-iris" />
            </div>

            <h2 className="mx-auto max-w-xl font-serif text-[42px] sm:text-[64px] font-normal leading-[1.0] tracking-[-0.025em] text-white">
              An AI that actually{" "}
              <em className="italic text-[#E8E2D8]">knows you.</em>
            </h2>

            <div className="mt-9 flex flex-wrap items-center justify-center gap-3">
              <Link
                href="/app"
                className="group inline-flex items-center gap-2 rounded-full bg-paper px-8 py-3.5 text-[14px] font-semibold text-warmInk hover:bg-white transition-all active:scale-[0.97]"
              >
                <span>Try Qel</span>
                <ArrowRight className="h-4 w-4 transition-transform duration-200 group-hover:translate-x-1" />
              </Link>

              <a
                href="https://og-auth.folabuilds.workers.dev/login"
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1.5 rounded-full border border-white/20 bg-white/[0.06] px-6 py-3.5 text-[14px] font-medium text-white hover:bg-white/[0.14] transition-all active:scale-[0.97]"
              >
                <span>Sign in</span>
              </a>
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}
