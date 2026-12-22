"use client";

import React from "react";
import { LandingNav } from "../components/landing/LandingNav";
import { HeroSection } from "../components/landing/HeroSection";
import { ProblemSection } from "../components/landing/ProblemSection";
import { ScrollShowcaseSection } from "../components/landing/ScrollShowcaseSection";
import { CTASection } from "../components/landing/CTASection";
import { LandingFooter } from "../components/landing/LandingFooter";

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-paper text-warmInk antialiased selection:bg-vermilion/15 selection:text-warmInk">
      <LandingNav />
      <main>
        {/* Frame 1: Single-screen Hero + Interactive Desktop App */}
        <HeroSection />

        {/* Frame 2: Single-screen Dark Promise + Kinetic Metallic Orbit */}
        <ProblemSection />

        {/* Frame 3: Scroll-Hijacked Sticky Showcase (Capture -> Listen -> Ask -> Taste) */}
        <ScrollShowcaseSection />

        {/* Frame 4: Balanced Single-Screen Closing CTA + Minimalist Footer */}
        <div className="min-h-[calc(100dvh-var(--nav-h))] flex flex-col justify-between bg-paper">
          <CTASection />
          <LandingFooter />
        </div>
      </main>
    </div>
  );
}
