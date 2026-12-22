"use client";

import React, { useState, useEffect } from "react";
import Link from "next/link";
import {
  ArrowRight,
  Check,
  Mic,
  Pause,
  Play,
  Plus,
  Search,
  Sparkles,
  X,
} from "lucide-react";
import { DesktopAppFrame } from "./DeviceFrames";
import { MarkerSweepBg } from "./MarkerScribble";

type FilterTab = "all" | "voice" | "visuals" | "reads";

const COLOR_DOTS = [
  { id: "vermilion", hex: "#FF4D00", label: "Vermilion" },
  { id: "amber", hex: "#E8A828", label: "Amber" },
  { id: "sage", hex: "#84A564", label: "Sage" },
  { id: "cobalt", hex: "#3B82F6", label: "Cobalt" },
];

const SWATCH_HEXES = ["#EFECE6", "#C46A47", "#2A2724"];
const WAVE_BARS = [30, 62, 46, 92, 68, 38, 84, 100, 54, 76, 38, 86, 58, 44, 72];

export function HeroSection() {
  const [activeTab, setActiveTab] = useState<FilterTab>("all");
  const [activeColor, setActiveColor] = useState<string | null>(null);
  const [isPlayingVoice, setIsPlayingVoice] = useState(false);
  const [voiceSeconds, setVoiceSeconds] = useState(14);
  const [hoveredBar, setHoveredBar] = useState<number | null>(null);
  const [draft, setDraft] = useState("");
  const [customNotes, setCustomNotes] = useState<string[]>([
    "Weekend Kyoto itinerary + coffee spots",
  ]);
  const [notePulseKey, setNotePulseKey] = useState(0);
  const [savedToast, setSavedToast] = useState<string | null>(null);
  const [copiedHex, setCopiedHex] = useState<string | null>(null);
  const [showAskBar, setShowAskBar] = useState(false);
  const [btnOffset, setBtnOffset] = useState({ x: 0, y: 0 });

  // Live voice playback counter
  useEffect(() => {
    if (!isPlayingVoice) return;
    const timer = window.setInterval(() => {
      setVoiceSeconds((s) => (s >= 160 ? 0 : s + 1));
    }, 1000);
    return () => window.clearInterval(timer);
  }, [isPlayingVoice]);

  // Real Cmd+K / Ctrl+K shortcut opens the inline Ask Qel palette
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setShowAskBar((v) => !v);
      } else if (e.key === "Escape") {
        setShowAskBar(false);
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, []);

  const flashToast = (msg: string) => {
    setSavedToast(msg);
    window.setTimeout(() => setSavedToast(null), 1800);
  };

  const addQuickNote = (text: string) => {
    const cleaned = text.trim();
    if (!cleaned) return;
    setCustomNotes((prev) => [cleaned, ...prev.slice(0, 2)]);
    setNotePulseKey((k) => k + 1);
    setDraft("");
    setActiveTab("all");
    setActiveColor(null);
    flashToast("Saved to stream");
  };

  const handleAddNote = (e: React.FormEvent) => {
    e.preventDefault();
    addQuickNote(draft);
  };

  const handleCopyHex = (hex: string) => {
    setCopiedHex(hex);
    if (typeof navigator !== "undefined" && navigator.clipboard) {
      navigator.clipboard.writeText(hex).catch(() => {});
    }
    window.setTimeout(() => setCopiedHex(null), 1400);
  };

  const formatSec = (sec: number) => {
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${m}:${s < 10 ? "0" : ""}${s}`;
  };

  const isHighlighted = (cardCategory: FilterTab, cardColor: string) => {
    if (activeColor) return activeColor === cardColor;
    if (activeTab === "all") return true;
    return activeTab === cardCategory;
  };

  const handleMagneticMove = (e: React.MouseEvent<HTMLAnchorElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    const x = ((e.clientX - rect.left) / rect.width - 0.5) * 10;
    const y = ((e.clientY - rect.top) / rect.height - 0.5) * 8;
    setBtnOffset({ x, y });
  };

  return (
    <section className="relative overflow-hidden bg-paper min-h-[calc(100dvh-var(--nav-h))] flex flex-col justify-center py-4 sm:py-8">
      {/* Background-only sweeping translucent cobalt marker scribble */}
      <MarkerSweepBg
        variant="hero"
        color="#3B82F6"
        opacity={0.13}
        className="absolute inset-0 h-full w-full"
      />

      <div className="relative z-10 mx-auto w-full max-w-5xl px-4 sm:px-6 flex flex-col items-center">
        <div className="mx-auto max-w-2xl text-center">
          <h1 className="font-serif text-[38px] sm:text-[58px] lg:text-[68px] font-normal leading-[0.95] tracking-[-0.025em] text-warmInk">
            Your mind,{" "}
            <em className="italic font-normal">alive and ready.</em>
          </h1>

          <div className="mt-2.5 sm:mt-4 flex flex-col sm:flex-row items-center justify-center gap-2.5 sm:gap-5">
            <p className="text-[14px] sm:text-[16px] text-warmInk-muted">
              Personal AI that actually knows you.
            </p>

            {/* Magnetic metallic CTA pill */}
            <Link
              href="/app"
              onMouseMove={handleMagneticMove}
              onMouseLeave={() => setBtnOffset({ x: 0, y: 0 })}
              style={{
                transform: `translate3d(${btnOffset.x}px, ${btnOffset.y}px, 0)`,
              }}
              className="metallic-pill group inline-flex items-center gap-2 rounded-full px-5 py-2 text-[13px] font-medium text-paper transition-transform duration-150 ease-out active:scale-[0.96]"
            >
              <span>Try Qel</span>
              <ArrowRight className="h-3.5 w-3.5 text-vermilion-coral transition-transform duration-200 group-hover:translate-x-1" />
            </Link>
          </div>
        </div>

        {/* Interactive Hardware Desktop App Window */}
        <div className="mt-4 sm:mt-8 w-full">
          <DesktopAppFrame url="qel.app" metallic>
            <div className="bg-[#FAF9F6] text-warmInk relative">
              {/* App Header — single clean row on mobile and desktop */}
              <div className="flex items-center justify-between gap-2 px-3 sm:px-5 py-2 sm:py-2.5 border-b border-[#151412]/[0.07] bg-white">
                <div className="flex items-center gap-2 sm:gap-3 min-w-0">
                  <span className="hidden sm:inline font-sans text-[13px] font-bold tracking-tight">
                    Qel
                  </span>
                  <div className="flex items-center gap-0.5 sm:gap-1 text-[11px] sm:text-[12px]">
                    {(["all", "voice", "visuals", "reads"] as FilterTab[]).map(
                      (tab) => {
                        const selected = activeTab === tab && !activeColor;
                        return (
                          <button
                            key={tab}
                            type="button"
                            onClick={() => {
                              setActiveTab(tab);
                              setActiveColor(null);
                            }}
                            className={`rounded-full px-2 sm:px-2.5 py-0.5 capitalize transition-all duration-200 active:scale-95 ${
                              selected
                                ? "bg-[#151412] text-white font-medium shadow-xs"
                                : "text-[#6D6962] hover:bg-[#F3F1EC] hover:text-warmInk"
                            }`}
                          >
                            {tab}
                          </button>
                        );
                      }
                    )}
                  </div>
                </div>

                <div className="flex items-center gap-2 sm:gap-2.5 shrink-0">
                  {savedToast && (
                    <span className="animate-pop-in hidden md:inline-flex items-center gap-1 rounded-full bg-sage-soft text-sage-deep px-2.5 py-0.5 text-[11px] font-medium">
                      <Check className="h-3 w-3" />
                      <span>{savedToast}</span>
                    </span>
                  )}

                  <button
                    type="button"
                    onClick={() => setShowAskBar((v) => !v)}
                    className="hidden sm:flex items-center gap-2 rounded-full bg-[#F3F1EC] hover:bg-[#EAE7DF] px-3 py-1 text-[11px] text-[#6D6962] transition-all active:scale-95"
                  >
                    <Search className="h-3 w-3" />
                    <span>Search or ask…</span>
                    <kbd className="font-mono text-[10px] opacity-60">⌘K</kbd>
                  </button>

                  {/* Interactive Color Filter Dots */}
                  <div
                    className="flex items-center gap-1 sm:gap-1.5"
                    aria-label="Filter by color"
                  >
                    {COLOR_DOTS.map((c) => {
                      const selected = activeColor === c.id;
                      return (
                        <button
                          key={c.id}
                          type="button"
                          onClick={() =>
                            setActiveColor(selected ? null : c.id)
                          }
                          title={`Filter by ${c.label}`}
                          className={`h-3 w-3 sm:h-3.5 sm:w-3.5 rounded-full transition-all duration-200 hover:scale-125 active:scale-90 ${
                            selected
                              ? "ring-2 ring-offset-1 sm:ring-offset-2 ring-[#151412] scale-110"
                              : ""
                          }`}
                          style={{ backgroundColor: c.hex }}
                        />
                      );
                    })}
                  </div>
                </div>
              </div>

              {/* Interactive Ask Qel Command Overlay (triggered via button or real ⌘K) */}
              {showAskBar && (
                <div className="animate-pop-in absolute inset-x-4 top-12 z-20 mx-auto max-w-md rounded-xl bg-[#14171F]/95 backdrop-blur-md text-white p-3.5 shadow-2xl border border-white/15">
                  <div className="flex items-center justify-between text-[11px] text-white/60 mb-2">
                    <span className="inline-flex items-center gap-1.5">
                      <Sparkles className="h-3 w-3 text-vermilion-coral" />
                      <span>Qel Command</span>
                    </span>
                    <button
                      type="button"
                      onClick={() => setShowAskBar(false)}
                      className="text-white/50 hover:text-white transition-colors"
                      aria-label="Close"
                    >
                      <X className="h-3.5 w-3.5" />
                    </button>
                  </div>
                  <p className="text-[12.5px] text-white/90 leading-snug mb-2.5">
                    1 voice memo, 2 visual pins, and {customNotes.length}{" "}
                    {customNotes.length === 1 ? "note" : "notes"} in your live
                    stream.
                  </p>
                  <div className="flex flex-wrap gap-1.5">
                    <button
                      type="button"
                      onClick={() => {
                        setIsPlayingVoice(true);
                        setActiveTab("voice");
                        setShowAskBar(false);
                      }}
                      className="rounded-full bg-sage/25 hover:bg-sage/40 text-[#C3DFAA] px-2.5 py-1 text-[11px] transition-colors"
                    >
                      Play voice note
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        setActiveColor("vermilion");
                        setShowAskBar(false);
                      }}
                      className="rounded-full bg-vermilion/25 hover:bg-vermilion/40 text-vermilion-coral px-2.5 py-1 text-[11px] transition-colors"
                    >
                      Show warm visuals
                    </button>
                    <button
                      type="button"
                      onClick={() => {
                        addQuickNote("Book Kyoto morning Shinkansen");
                        setShowAskBar(false);
                      }}
                      className="rounded-full bg-white/10 hover:bg-white/20 text-white px-2.5 py-1 text-[11px] transition-colors"
                    >
                      + Drop sample note
                    </button>
                  </div>
                </div>
              )}

              {/* App Masonry Stream — compact 2-col mobile bento, 3-col desktop bento */}
              <div className="p-2.5 sm:p-4 grid grid-cols-2 sm:grid-cols-12 gap-2.5 sm:gap-3 items-stretch">
                {/* Col 1: Interactive Soundboard Voice Card + Spring-Animated Note Card */}
                <div className="col-span-1 sm:col-span-4 flex flex-col gap-2.5 sm:gap-3">
                  <div
                    role="button"
                    tabIndex={0}
                    onClick={() => setIsPlayingVoice((p) => !p)}
                    onKeyDown={(e) => {
                      if (e.key === "Enter" || e.key === " ") {
                        e.preventDefault();
                        setIsPlayingVoice((p) => !p);
                      }
                    }}
                    onMouseLeave={() => setHoveredBar(null)}
                    className={`cursor-pointer select-none rounded-xl bg-sage text-white p-3 sm:p-3.5 transition-all duration-300 hover:-translate-y-0.5 hover:shadow-md active:scale-[0.985] ${
                      isHighlighted("voice", "sage")
                        ? "opacity-100 scale-100"
                        : "opacity-25 scale-[0.97]"
                    }`}
                  >
                    <div className="flex items-center justify-between text-[10.5px] sm:text-[11px] text-white/90">
                      <span className="inline-flex items-center gap-1 sm:gap-1.5 font-medium">
                        {isPlayingVoice ? (
                          <Pause className="h-3 w-3" />
                        ) : (
                          <Play className="h-3 w-3 fill-white" />
                        )}
                        <span>{isPlayingVoice ? "Playing" : "Voice"}</span>
                      </span>
                      <span className="font-mono text-[10px]">
                        {formatSec(voiceSeconds)}
                      </span>
                    </div>

                    {/* Cursor-reactive soundboard waveform */}
                    <div className="mt-2.5 sm:mt-3 flex items-end gap-[2px] sm:gap-[2.5px] h-6 sm:h-8">
                      {WAVE_BARS.map((h, i) => {
                        const dist =
                          hoveredBar === null ? 99 : Math.abs(hoveredBar - i);
                        const boost =
                          dist === 0 ? 1.25 : dist === 1 ? 1.12 : 1;
                        return (
                          <span
                            key={i}
                            onMouseEnter={() => setHoveredBar(i)}
                            style={{
                              height: `${Math.min(100, h * boost)}%`,
                              animationDelay: `${i * 65}ms`,
                            }}
                            className={`flex-1 rounded-full transition-all duration-150 ${
                              dist === 0 ? "bg-white" : "bg-white/85"
                            } ${isPlayingVoice ? "animate-wave-bar" : ""}`}
                          />
                        );
                      })}
                    </div>
                  </div>

                  <div
                    key={notePulseKey}
                    className={`animate-pop-in rounded-xl bg-[#FDF4DF] border border-amberGold/30 p-3 sm:p-3.5 flex-1 transition-all duration-300 hover:-translate-y-0.5 hover:shadow-sm ${
                      isHighlighted("all", "amber")
                        ? "opacity-100 scale-100"
                        : "opacity-25 scale-[0.97]"
                    }`}
                  >
                    <p className="text-[11.5px] sm:text-[12.5px] font-medium text-warmInk leading-snug line-clamp-2">
                      {customNotes[0]}
                    </p>
                    <div className="mt-1.5 sm:mt-2 flex items-center justify-between text-[10px] sm:text-[10.5px] text-[#8E6107]">
                      <span>
                        {customNotes.length > 1
                          ? `Saved · ${customNotes.length}`
                          : "Note · 4 items"}
                      </span>
                      <span className="h-1.5 w-1.5 rounded-full bg-amberGold" />
                    </div>
                  </div>
                </div>

                {/* Col 2: Tactile Visual Photo Pin */}
                <div
                  className={`col-span-1 sm:col-span-4 rounded-xl bg-white border border-[#151412]/[0.08] p-1.5 sm:p-2 transition-all duration-300 hover:-translate-y-0.5 hover:shadow-md ${
                    isHighlighted("visuals", "vermilion")
                      ? "opacity-100 scale-100"
                      : "opacity-25 scale-[0.97]"
                  }`}
                >
                  <div className="h-full min-h-[152px] sm:min-h-[168px] max-h-[210px] overflow-hidden rounded-lg group">
                    <img
                      src="/images/editorial-hero.jpg"
                      alt="Saved sketchbook and sunlit desk"
                      className="h-full w-full object-cover transition-transform duration-500 ease-out group-hover:scale-105"
                    />
                  </div>
                </div>

                {/* Col 3: Read + Click-to-Copy Swatch Pin + Interactive Ask Button */}
                <div className="col-span-2 sm:col-span-4 grid grid-cols-2 sm:flex sm:flex-col justify-between gap-2.5 sm:gap-3">
                  <div
                    className={`rounded-xl bg-[#EAF2FF] border border-cobalt/20 p-2.5 sm:p-3 transition-all duration-300 hover:-translate-y-0.5 hover:shadow-sm ${
                      isHighlighted("reads", "cobalt")
                        ? "opacity-100 scale-100"
                        : "opacity-25 scale-[0.97]"
                    }`}
                  >
                    <span className="text-[10px] sm:text-[10.5px] font-semibold text-cobalt">
                      Read · Saved
                    </span>
                    <p className="mt-0.5 text-[11.5px] sm:text-[12.5px] font-medium text-warmInk leading-snug">
                      Good design is unobtrusive
                    </p>
                  </div>

                  <div
                    className={`hidden sm:flex rounded-xl bg-white border border-[#151412]/[0.08] p-2 items-center justify-between gap-2 transition-all duration-300 hover:-translate-y-0.5 hover:shadow-sm ${
                      isHighlighted("visuals", "vermilion")
                        ? "opacity-100 scale-100"
                        : "opacity-25 scale-[0.97]"
                    }`}
                  >
                    <div className="flex items-center gap-2.5">
                      <img
                        src="/images/editorial-taste.jpg"
                        alt="Saved stoneware study"
                        className="h-11 w-11 rounded-lg object-cover shrink-0"
                      />
                      <div className="flex gap-1.5">
                        {SWATCH_HEXES.map((hex) => (
                          <button
                            key={hex}
                            type="button"
                            onClick={() => handleCopyHex(hex)}
                            title={`Copy ${hex}`}
                            className="h-4 w-4 rounded-full border border-black/10 transition-transform duration-150 hover:scale-125 active:scale-90"
                            style={{ backgroundColor: hex }}
                          />
                        ))}
                      </div>
                    </div>

                    {copiedHex && (
                      <span className="animate-pop-in font-mono text-[10px] text-warmInk-muted pr-1">
                        {copiedHex}
                      </span>
                    )}
                  </div>

                  <button
                    type="button"
                    onClick={() => setShowAskBar((v) => !v)}
                    className="group rounded-xl bg-[#15171E] hover:bg-[#1E222D] text-white px-3 sm:px-3.5 py-2.5 flex items-center justify-between transition-all duration-200 hover:-translate-y-0.5 active:scale-[0.98]"
                  >
                    <span className="inline-flex items-center gap-1.5 sm:gap-2 text-[11.5px] sm:text-[12px] font-medium">
                      <Sparkles className="h-3.5 w-3.5 text-vermilion-coral transition-transform duration-300 group-hover:rotate-12" />
                      <span>Ask Qel</span>
                    </span>
                    <span className="font-mono text-[10px] text-white/50 group-hover:text-white/80 transition-colors">
                      ⌘K
                    </span>
                  </button>
                </div>
              </div>

              {/* Functional Quick-Capture Input Bar */}
              <form
                onSubmit={handleAddNote}
                className="px-3 sm:px-4 pb-3 sm:pb-3.5 pt-0.5 flex justify-center"
              >
                <div className="w-full max-w-md rounded-full bg-white border border-[#151412]/12 focus-within:border-[#151412]/40 focus-within:shadow-md pl-4 pr-1.5 py-1 flex items-center justify-between shadow-sm transition-all">
                  <input
                    type="text"
                    value={draft}
                    onChange={(e) => setDraft(e.target.value)}
                    placeholder="Type a quick thought and press Enter…"
                    className="w-full bg-transparent text-[12px] text-warmInk placeholder:text-[#8A857C] focus:outline-none pr-2"
                  />
                  <div className="flex items-center gap-1 shrink-0">
                    <button
                      type="button"
                      onClick={() => setIsPlayingVoice((p) => !p)}
                      aria-label="Toggle voice preview"
                      className={`h-6 w-6 rounded-full flex items-center justify-center transition-all active:scale-90 ${
                        isPlayingVoice
                          ? "bg-sage text-white"
                          : "bg-sage-soft text-sage-deep hover:bg-sage hover:text-white"
                      }`}
                    >
                      <Mic className="h-3 w-3" />
                    </button>
                    <button
                      type="submit"
                      aria-label="Save note"
                      className="h-6 w-6 rounded-full bg-vermilion hover:bg-vermilion-hover text-white flex items-center justify-center transition-transform hover:scale-105 active:scale-90"
                    >
                      <Plus className="h-3 w-3" />
                    </button>
                  </div>
                </div>
              </form>
            </div>
          </DesktopAppFrame>
        </div>
      </div>
    </section>
  );
}
