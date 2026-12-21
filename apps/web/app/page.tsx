"use client";

import React from "react";
import { LandingNav } from "../components/landing/LandingNav";
import { HeroSection } from "../components/landing/HeroSection";
import { ModalitiesSection } from "../components/landing/ModalitiesSection";
import { ProblemSection } from "../components/landing/ProblemSection";
import { FeaturesGrid } from "../components/landing/FeaturesGrid";
import { EditorialStreamSection } from "../components/landing/EditorialStreamSection";
import { CTASection } from "../components/landing/CTASection";
import { LandingFooter } from "../components/landing/LandingFooter";

export default function LandingPage() {
  return (
    <div className="min-h-screen bg-paper text-warmInk antialiased selection:bg-vermilion/15 selection:text-warmInk">
      <LandingNav />
      <main>
        <HeroSection />
        <ModalitiesSection />
        <ProblemSection />
        <FeaturesGrid />
        <EditorialStreamSection />
        <CTASection />
      </main>
      <LandingFooter />
    </div>
  );
}
