"use client";

import React, { useEffect, useRef, useState } from "react";
import {
  ArrowUp,
  Check,
  Mic,
  Pause,
  Play,
  RotateCcw,
  RotateCw,
  Search,
  SlidersHorizontal,
  Sparkles,
  Square,
} from "lucide-react";
import { DesktopAppFrame, MobileDeviceFrame } from "./DeviceFrames";
import { MarkerWordSwipe } from "./MarkerScribble";

const CHAPTERS = [
  { id: "capture", label: "Capture", color: "#FF4D00" },
  { id: "listen", label: "Listen", color: "#84A564" },
  { id: "ask", label: "Ask", color: "#3B82F6" },
  { id: "taste", label: "Taste", color: "#E8A828" },
] as const;

const READER_SEGMENTS = [
  "Start with one thing that matters.",
  "Everything else can wait until next week.",
  "Keep the rough edges—they hold the real idea.",
];

const CHAT_PRESETS: Record<
  string,
  { reply: string; sources: { label: string; detail: string; tint: string }[] }
> = {
  "Where did I leave off on the launch?": {
    reply:
      "You recorded a voice memo on Tuesday and saved 3 layout references. Ready to draft the announcement?",
    sources: [
      {
        label: "Tue voice note",
        detail: "“Keep the announcement short and warm—show the product first.”",
        tint: "bg-sage/20 text-[#B4D196]",
      },
      {
        label: "3 references",
        detail:
          "Saved travertine studio, linen ceramic study, warm paper palette.",
        tint: "bg-cobalt/20 text-[#93C5FD]",
      },
    ],
  },
  "What did I save for Kyoto?": {
    reply:
      "Four coffee shops, a ceramic studio in Higashiyama, and a voice note about booking morning trains.",
    sources: [
      {
        label: "Kyoto note",
        detail: "Kurasu, Weekenders Coffee, ceramic gallery open Tue–Sat.",
        tint: "bg-amberGold/20 text-[#F7CE76]",
      },
      {
        label: "Voice · Sep 28",
        detail: "“Take the 7am Shinkansen to catch soft morning light.”",
        tint: "bg-vermilion/20 text-vermilion-coral",
      },
    ],
  },
};

const TRIPTYCH_PHOTOS = [
  {
    src: "/images/editorial-hero.jpg",
    alt: "Sunlit notebook on stone desk",
    swatches: ["#EFEAE0", "#C9B9A3", "#B8643E", "#26231F"],
  },
  {
    src: "/images/editorial-taste.jpg",
    alt: "Matte ceramics in morning light",
    swatches: ["#F3EFE8", "#D2C5B3", "#B56A46", "#2A2724"],
  },
  {
    src: "/images/editorial-space.jpg",
    alt: "Warm travertine architecture in afternoon shadow",
    swatches: ["#EAE5DC", "#C2B29C", "#A85D3E", "#1F1E1C"],
  },
];

export function ScrollShowcaseSection() {
  const trackRef = useRef<HTMLDivElement>(null);
  const [activeIndex, setActiveIndex] = useState(0);
  const [scrollRatio, setScrollRatio] = useState(0);

  // Beat 1 (Phone) micro-interaction state
  const [isRecording, setIsRecording] = useState(false);
  const [recordSec, setRecordSec] = useState(0);
  const [phoneItems, setPhoneItems] = useState([
    { id: "1", title: "Late walk memo", meta: "02:40 · Ready", dot: "#FF4D00" },
    { id: "2", title: "Studio moodboard", meta: "14 photos", dot: "#3B82F6" },
    { id: "3", title: "Weekend trip notes", meta: "Updated today", dot: "#E8A828" },
  ]);
  const [checkedIds, setCheckedIds] = useState<string[]>([]);

  // Beat 2 (Sage Audio Reader) micro-interaction state
  const [isReading, setIsReading] = useState(false);
  const [readerProgress, setReaderProgress] = useState(34);
  const [readerSpeed, setReaderSpeed] = useState<1 | 1.5>(1);

  // Beat 3 (Dark Chat) micro-interaction state with live streaming reply
  const [prompt, setPrompt] = useState("Where did I leave off on the launch?");
  const [typedLength, setTypedLength] = useState(999);
  const [chatInput, setChatInput] = useState("");
  const [openSource, setOpenSource] = useState<string | null>(null);

  // Beat 4 (Photography Triptych) interactive state
  const [hoveredPhoto, setHoveredPhoto] = useState<number | null>(null);
  const [copiedSwatch, setCopiedSwatch] = useState<string | null>(null);

  // Scroll-hijacked sticky progress listener
  useEffect(() => {
    let rafId = 0;

    const update = () => {
      const el = trackRef.current;
      if (!el) return;
      const navH = 57;
      const rect = el.getBoundingClientRect();
      const scrollable = Math.max(
        el.offsetHeight - (window.innerHeight - navH),
        1
      );
      const passed = navH - rect.top;
      const ratio = Math.min(Math.max(passed / scrollable, 0), 1);

      setScrollRatio(ratio);
      const idx = Math.min(
        CHAPTERS.length - 1,
        Math.floor(ratio * CHAPTERS.length)
      );
      setActiveIndex(idx);
    };

    const onScroll = () => {
      cancelAnimationFrame(rafId);
      rafId = requestAnimationFrame(update);
    };

    update();
    window.addEventListener("scroll", onScroll, { passive: true });
    window.addEventListener("resize", onScroll);
    return () => {
      cancelAnimationFrame(rafId);
      window.removeEventListener("scroll", onScroll);
      window.removeEventListener("resize", onScroll);
    };
  }, []);

  // Phone recording timer
  useEffect(() => {
    if (!isRecording) return;
    const t = window.setInterval(() => setRecordSec((s) => s + 1), 1000);
    return () => window.clearInterval(t);
  }, [isRecording]);

  // Audio reader scrubber timer
  useEffect(() => {
    if (!isReading) return;
    const stepMs = readerSpeed === 1.5 ? 240 : 360;
    const t = window.setInterval(() => {
      setReaderProgress((p) => (p >= 100 ? 0 : p + 2));
    }, stepMs);
    return () => window.clearInterval(t);
  }, [isReading, readerSpeed]);

  // Live streaming typewriter animation when chat prompt changes
  const currentChat =
    CHAT_PRESETS[prompt] || CHAT_PRESETS["Where did I leave off on the launch?"];

  useEffect(() => {
    if (typedLength >= currentChat.reply.length) return;
    const t = window.setTimeout(() => {
      setTypedLength((n) => Math.min(currentChat.reply.length, n + 4));
    }, 18);
    return () => window.clearTimeout(t);
  }, [typedLength, currentChat.reply.length]);

  const switchPrompt = (nextPrompt: string) => {
    setPrompt(nextPrompt);
    setTypedLength(0);
    setOpenSource(null);
  };

  const jumpToChapter = (index: number) => {
    const el = trackRef.current;
    if (!el) return;
    const navH = 57;
    const top = el.getBoundingClientRect().top + window.scrollY - navH;
    const scrollable = Math.max(
      el.offsetHeight - (window.innerHeight - navH),
      1
    );
    const target = top + (index / (CHAPTERS.length - 1)) * scrollable;
    window.scrollTo({ top: target, behavior: "smooth" });
  };

  const handleToggleRecord = () => {
    if (!isRecording) {
      setRecordSec(1);
      setIsRecording(true);
    } else {
      const secs = Math.max(1, recordSec);
      const formatted = `00:${secs < 10 ? "0" : ""}${secs} · Saved`;
      setPhoneItems((prev) => [
        {
          id: `${Date.now()}`,
          title: "New voice drop",
          meta: formatted,
          dot: "#84A564",
        },
        ...prev.slice(0, 2),
      ]);
      setIsRecording(false);
      setRecordSec(0);
    }
  };

  const toggleCheck = (id: string) => {
    setCheckedIds((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]
    );
  };

  const handleChatSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    const q = chatInput.trim();
    if (!q) return;
    const nextPrompt =
      q.toLowerCase().includes("kyoto") || q.toLowerCase().includes("trip")
        ? "What did I save for Kyoto?"
        : "Where did I leave off on the launch?";
    switchPrompt(nextPrompt);
    setChatInput("");
  };

  const handleCopySwatch = (hex: string, e: React.MouseEvent) => {
    e.stopPropagation();
    setCopiedSwatch(hex);
    if (typeof navigator !== "undefined" && navigator.clipboard) {
      navigator.clipboard.writeText(hex).catch(() => {});
    }
    window.setTimeout(() => setCopiedSwatch(null), 1300);
  };

  const activeSegment =
    readerProgress < 38 ? 0 : readerProgress < 74 ? 1 : 2;

  return (
    <section id="showcase" ref={trackRef} className="relative h-[400vh] bg-paper">
      {/* Single locked viewport that hijacks the scroll across all 4 chapters */}
      <div className="sticky top-[var(--nav-h)] h-[calc(100dvh-var(--nav-h))] w-full overflow-hidden flex flex-col justify-between">
        {/* Razor-thin continuous scroll progress line */}
        <div className="relative z-10 h-[2px] w-full bg-[#151412]/[0.06] shrink-0">
          <div
            className="h-full transition-colors duration-300"
            style={{
              width: `${Math.max(4, scrollRatio * 100)}%`,
              backgroundColor: CHAPTERS[activeIndex].color,
            }}
          />
        </div>

        {/* Main centered stage — morphs cleanly between chapters */}
        <div className="relative z-10 flex-1 mx-auto w-full max-w-5xl px-5 sm:px-6 flex items-center">
          {/* CHAPTER 0: Capture (iPhone hardware frame with live voice recorder) */}
          <div
            className={`absolute inset-x-5 sm:inset-x-6 transition-all duration-500 ease-out ${
              activeIndex === 0
                ? "opacity-100 translate-y-0 pointer-events-auto"
                : activeIndex > 0
                  ? "opacity-0 -translate-y-6 pointer-events-none"
                  : "opacity-0 translate-y-6 pointer-events-none"
            }`}
          >
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 lg:gap-10 items-center">
              <div className="lg:col-span-5 text-center lg:text-left">
                <span className="inline-block h-2.5 w-2.5 rounded-full bg-vermilion mb-3" />
                <h2 className="font-serif text-[40px] sm:text-[52px] lg:text-[58px] font-normal leading-[0.98] tracking-[-0.02em] text-warmInk">
                  Drop it in.{" "}
                  <span className="relative inline-block">
                    <MarkerWordSwipe
                      color="#FF4D00"
                      opacity={0.18}
                      className="absolute -inset-x-3 -inset-y-1 h-[calc(100%+8px)] w-[calc(100%+24px)] -z-10"
                    />
                    <em className="italic relative">Never file.</em>
                  </span>
                </h2>
              </div>

              <div className="lg:col-span-7">
                <div className="scale-[0.88] sm:scale-100 origin-center">
                  <MobileDeviceFrame>
                    <div className="px-4 pt-2 pb-4 bg-[#FCFBF8] text-warmInk">
                      <div className="flex items-center justify-between mb-3.5">
                        <span className="font-sans text-[15px] font-bold tracking-tight">
                          Qel
                        </span>
                        <div className="flex items-center gap-1.5">
                          <span className="h-7 w-7 rounded-full border border-[#151412]/10 flex items-center justify-center text-[#6D6962]">
                            <Search className="h-3.5 w-3.5" />
                          </span>
                          <span className="h-7 w-7 rounded-full border border-[#151412]/10 flex items-center justify-center text-[#6D6962]">
                            <SlidersHorizontal className="h-3.5 w-3.5" />
                          </span>
                        </div>
                      </div>

                      <p className="text-[18px] font-semibold tracking-tight text-warmInk">
                        What&apos;s on your mind?
                      </p>

                      {/* Functional Live Record Button with animated equalizer */}
                      <button
                        type="button"
                        onClick={handleToggleRecord}
                        className={`mt-3 w-full rounded-full py-2.5 px-4 text-center text-[13px] font-medium flex items-center justify-center gap-2 transition-all duration-200 active:scale-[0.97] ${
                          isRecording
                            ? "bg-vermilion text-white shadow-md"
                            : "bg-sage hover:bg-sage-deep text-white"
                        }`}
                      >
                        {isRecording ? (
                          <>
                            <Square className="h-3 w-3 fill-white" />
                            <span className="font-mono text-[12px]">
                              00:{recordSec < 10 ? "0" : ""}
                              {recordSec}
                            </span>
                            <span className="flex items-end gap-[2px] h-3.5 ml-1">
                              {[50, 100, 70, 95].map((h, i) => (
                                <span
                                  key={i}
                                  style={{
                                    height: `${h}%`,
                                    animationDelay: `${i * 110}ms`,
                                  }}
                                  className="w-[2.5px] rounded-full bg-white animate-wave-bar"
                                />
                              ))}
                            </span>
                          </>
                        ) : (
                          <>
                            <Mic className="h-3.5 w-3.5" />
                            <span>Record voice</span>
                          </>
                        )}
                      </button>

                      {/* Live interactive list with spring-in items */}
                      <div className="mt-3.5 space-y-2">
                        {phoneItems.map((item) => {
                          const isChecked = checkedIds.includes(item.id);
                          return (
                            <button
                              key={item.id}
                              type="button"
                              onClick={() => toggleCheck(item.id)}
                              className={`animate-pop-in w-full text-left rounded-xl p-2.5 flex items-center justify-between transition-all duration-200 active:scale-[0.98] ${
                                isChecked
                                  ? "bg-[#E9E5DB]"
                                  : "bg-[#F4F2EC] hover:bg-[#ECE8DF]"
                              }`}
                            >
                              <div>
                                <p className="text-[12px] font-semibold text-warmInk">
                                  {item.title}
                                </p>
                                <p className="text-[11px] text-[#6D6962]">
                                  {item.meta}
                                </p>
                              </div>
                              {isChecked ? (
                                <span className="animate-pop-in h-5 w-5 rounded-full bg-sage text-white flex items-center justify-center">
                                  <Check className="h-3 w-3" />
                                </span>
                              ) : (
                                <span
                                  className="h-2.5 w-2.5 rounded-full"
                                  style={{ backgroundColor: item.dot }}
                                />
                              )}
                            </button>
                          );
                        })}
                      </div>
                    </div>
                  </MobileDeviceFrame>
                </div>
              </div>
            </div>
          </div>

          {/* CHAPTER 1: Listen (Desktop Sage Audio Reader) */}
          <div
            className={`absolute inset-x-5 sm:inset-x-6 transition-all duration-500 ease-out ${
              activeIndex === 1
                ? "opacity-100 translate-y-0 pointer-events-auto"
                : activeIndex > 1
                  ? "opacity-0 -translate-y-6 pointer-events-none"
                  : "opacity-0 translate-y-6 pointer-events-none"
            }`}
          >
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 lg:gap-10 items-center">
              <div className="lg:col-span-7 order-2 lg:order-1">
                <DesktopAppFrame url="qel.app/listen">
                  <div className="bg-sage text-white p-5 sm:p-8 grid grid-cols-1 sm:grid-cols-12 gap-5 sm:gap-6 items-center">
                    <div className="sm:col-span-7 space-y-2.5">
                      <div className="flex items-center gap-2 text-[11px] font-medium text-white/80">
                        <span>Late walk · Oct 14</span>
                        {isReading && (
                          <span className="inline-flex items-end gap-[2px] h-3">
                            {[55, 100, 65, 90].map((h, i) => (
                              <span
                                key={i}
                                style={{
                                  height: `${h}%`,
                                  animationDelay: `${i * 95}ms`,
                                }}
                                className="w-[2px] rounded-full bg-white animate-wave-bar"
                              />
                            ))}
                          </span>
                        )}
                      </div>
                      <p className="text-[17px] sm:text-[21px] font-medium leading-[1.35]">
                        {READER_SEGMENTS.map((seg, idx) => (
                          <span
                            key={seg}
                            onClick={() => {
                              setReaderProgress(
                                idx === 0 ? 12 : idx === 1 ? 52 : 84
                              );
                              setIsReading(true);
                            }}
                            className={`cursor-pointer transition-colors duration-300 ${
                              idx === activeSegment
                                ? "text-white"
                                : "text-white/45 hover:text-white/80"
                            }`}
                          >
                            {seg}{" "}
                          </span>
                        ))}
                      </p>
                    </div>

                    <div className="sm:col-span-5 rounded-2xl border border-white/20 bg-white/10 p-4 sm:p-5 space-y-4">
                      <div>
                        <button
                          type="button"
                          aria-label="Seek audio"
                          onClick={(e) => {
                            const rect =
                              e.currentTarget.getBoundingClientRect();
                            const pct = Math.round(
                              ((e.clientX - rect.left) / rect.width) * 100
                            );
                            setReaderProgress(Math.min(100, Math.max(0, pct)));
                          }}
                          className="group w-full py-2 flex items-center"
                        >
                          <div className="relative h-1.5 w-full rounded-full bg-white/25">
                            <div
                              className="h-full rounded-full bg-white transition-all duration-200 relative"
                              style={{ width: `${readerProgress}%` }}
                            >
                              <span className="absolute right-0 top-1/2 -translate-y-1/2 translate-x-1/2 h-3 w-3 rounded-full bg-white shadow-sm scale-0 group-hover:scale-100 transition-transform" />
                            </div>
                          </div>
                        </button>
                        <div className="flex items-center justify-between font-mono text-[10px] text-white/80">
                          <span>
                            0{Math.floor((readerProgress / 100) * 3)}:
                            {String(
                              Math.floor(((readerProgress / 100) * 180) % 60)
                            ).padStart(2, "0")}
                          </span>
                          <button
                            type="button"
                            onClick={() =>
                              setReaderSpeed((s) => (s === 1 ? 1.5 : 1))
                            }
                            className="rounded px-1.5 py-0.5 bg-white/15 hover:bg-white/25 transition-all active:scale-95"
                          >
                            {readerSpeed}x
                          </button>
                        </div>
                      </div>

                      <div className="flex items-center justify-center gap-5">
                        <button
                          type="button"
                          onClick={() =>
                            setReaderProgress((p) => Math.max(0, p - 18))
                          }
                          aria-label="Rewind"
                          className="text-white/80 hover:text-white transition-transform hover:-rotate-12 active:scale-90"
                        >
                          <RotateCcw className="h-4 w-4" />
                        </button>
                        <button
                          type="button"
                          onClick={() => setIsReading((r) => !r)}
                          aria-label={isReading ? "Pause" : "Play"}
                          className="h-11 w-11 rounded-full bg-[#FCFBF8] text-warmInk flex items-center justify-center shadow-sm transition-transform hover:scale-105 active:scale-95"
                        >
                          {isReading ? (
                            <Pause className="h-4 w-4" />
                          ) : (
                            <Play className="h-4 w-4 fill-warmInk ml-0.5" />
                          )}
                        </button>
                        <button
                          type="button"
                          onClick={() =>
                            setReaderProgress((p) => Math.min(100, p + 18))
                          }
                          aria-label="Forward"
                          className="text-white/80 hover:text-white transition-transform hover:rotate-12 active:scale-90"
                        >
                          <RotateCw className="h-4 w-4" />
                        </button>
                      </div>
                    </div>
                  </div>
                </DesktopAppFrame>
              </div>

              <div className="lg:col-span-5 order-1 lg:order-2 text-center lg:text-left">
                <span className="inline-block h-2.5 w-2.5 rounded-full bg-sage mb-3" />
                <h2 className="font-serif text-[40px] sm:text-[52px] lg:text-[58px] font-normal leading-[0.98] tracking-[-0.02em] text-warmInk">
                  Your thoughts,{" "}
                  <span className="relative inline-block">
                    <MarkerWordSwipe
                      color="#84A564"
                      opacity={0.24}
                      className="absolute -inset-x-3 -inset-y-1 h-[calc(100%+8px)] w-[calc(100%+24px)] -z-10"
                    />
                    <em className="italic relative">back in focus.</em>
                  </span>
                </h2>
              </div>
            </div>
          </div>

          {/* CHAPTER 2: Ask (Dark Desktop Chat with live streaming typewriter & expandable source pills) */}
          <div
            className={`absolute inset-x-5 sm:inset-x-6 transition-all duration-500 ease-out ${
              activeIndex === 2
                ? "opacity-100 translate-y-0 pointer-events-auto"
                : activeIndex > 2
                  ? "opacity-0 -translate-y-6 pointer-events-none"
                  : "opacity-0 translate-y-6 pointer-events-none"
            }`}
          >
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 lg:gap-10 items-center">
              <div className="lg:col-span-5 text-center lg:text-left">
                <span className="inline-block h-2.5 w-2.5 rounded-full bg-cobalt mb-3" />
                <h2 className="font-serif text-[40px] sm:text-[52px] lg:text-[58px] font-normal leading-[0.98] tracking-[-0.02em] text-warmInk">
                  Ask an AI that{" "}
                  <span className="relative inline-block">
                    <MarkerWordSwipe
                      color="#3B82F6"
                      opacity={0.22}
                      className="absolute -inset-x-3 -inset-y-1 h-[calc(100%+8px)] w-[calc(100%+24px)] -z-10"
                    />
                    <em className="italic relative">remembers.</em>
                  </span>
                </h2>

                <div className="mt-5 flex flex-wrap justify-center lg:justify-start gap-2">
                  {Object.keys(CHAT_PRESETS).map((q) => (
                    <button
                      key={q}
                      type="button"
                      onClick={() => switchPrompt(q)}
                      className={`rounded-full px-3.5 py-1.5 text-[12px] border transition-all active:scale-95 ${
                        prompt === q
                          ? "bg-warmInk text-paper border-warmInk"
                          : "bg-paper-elevated text-warmInk-muted border-[#151412]/12 hover:border-[#151412]/35 hover:text-warmInk"
                      }`}
                    >
                      {q === "What did I save for Kyoto?"
                        ? "Ask about Kyoto"
                        : "Ask about launch"}
                    </button>
                  ))}
                </div>
              </div>

              <div className="lg:col-span-7">
                <DesktopAppFrame url="qel.app/chat" metallic>
                  <div className="bg-[#12141B] text-white p-5 sm:p-6 space-y-4">
                    <div className="flex justify-end">
                      <div
                        key={prompt}
                        className="animate-pop-in rounded-2xl rounded-br-sm bg-white/10 px-4 py-2 text-[13px] text-white/95"
                      >
                        {prompt}
                      </div>
                    </div>

                    <div className="space-y-2.5 max-w-md min-h-[104px]">
                      <div className="flex items-center gap-1.5 text-[11px] text-white/60">
                        <Sparkles className="h-3 w-3 text-vermilion-coral" />
                        <span>Qel</span>
                      </div>
                      <p className="text-[13.5px] sm:text-[14px] leading-relaxed text-white/90">
                        {currentChat.reply.slice(0, typedLength)}
                        {typedLength < currentChat.reply.length && (
                          <span className="inline-block w-1.5 h-3.5 ml-0.5 bg-vermilion-coral align-middle animate-pulse" />
                        )}
                      </p>

                      {typedLength >= currentChat.reply.length && (
                        <div className="animate-pop-in flex flex-wrap gap-1.5 pt-0.5">
                          {currentChat.sources.map((src) => {
                            const isSelected = openSource === src.label;
                            return (
                              <button
                                key={src.label}
                                type="button"
                                onClick={() =>
                                  setOpenSource(isSelected ? null : src.label)
                                }
                                className={`rounded-full px-2.5 py-0.5 text-[11px] font-medium transition-all active:scale-95 ${
                                  src.tint
                                } ${
                                  isSelected
                                    ? "ring-1 ring-white/50 scale-105"
                                    : "hover:brightness-110"
                                }`}
                              >
                                {src.label}
                              </button>
                            );
                          })}
                        </div>
                      )}

                      {openSource && (
                        <div className="animate-pop-in rounded-xl bg-white/[0.06] border border-white/10 px-3 py-2 text-[12px] text-white/85">
                          {
                            currentChat.sources.find(
                              (s) => s.label === openSource
                            )?.detail
                          }
                        </div>
                      )}
                    </div>

                    <form
                      onSubmit={handleChatSubmit}
                      className="rounded-full border border-white/12 focus-within:border-white/35 bg-white/[0.04] pl-4 pr-1.5 py-1 flex items-center justify-between transition-colors"
                    >
                      <input
                        type="text"
                        value={chatInput}
                        onChange={(e) => setChatInput(e.target.value)}
                        placeholder="Ask about Kyoto or your launch…"
                        className="w-full bg-transparent text-[12px] text-white placeholder:text-white/40 focus:outline-none pr-2"
                      />
                      <button
                        type="submit"
                        aria-label="Send"
                        className="h-7 w-7 rounded-full bg-paper text-warmInk flex items-center justify-center shrink-0 transition-transform hover:scale-105 active:scale-90"
                      >
                        <ArrowUp className="h-3.5 w-3.5" />
                      </button>
                    </form>
                  </div>
                </DesktopAppFrame>
              </div>
            </div>
          </div>

          {/* CHAPTER 3: Pure Photography Triptych — 1-wide + 2-up editorial grid on mobile, 3-col triptych on desktop */}
          <div
            className={`absolute inset-x-4 sm:inset-x-6 transition-all duration-500 ease-out ${
              activeIndex === 3
                ? "opacity-100 translate-y-0 pointer-events-auto"
                : "opacity-0 translate-y-6 pointer-events-none"
            }`}
          >
            <div className="w-full">
              <div className="grid grid-cols-2 sm:grid-cols-3 gap-2.5 sm:gap-5">
                {TRIPTYCH_PHOTOS.map((photo, idx) => {
                  const isFocused = hoveredPhoto === idx;
                  const isDimmed = hoveredPhoto !== null && !isFocused;
                  const mobileSpanClass =
                    idx === 2 ? "col-span-2 sm:col-span-1" : "col-span-1";
                  const aspectClass =
                    idx === 2
                      ? "aspect-[16/9] sm:aspect-[4/5] max-h-[26vh] sm:max-h-[54vh]"
                      : "aspect-[4/4.3] sm:aspect-[4/5] max-h-[26vh] sm:max-h-[54vh]";
                  return (
                    <div
                      key={photo.src}
                      onMouseEnter={() => setHoveredPhoto(idx)}
                      onMouseLeave={() => setHoveredPhoto(null)}
                      onClick={() =>
                        setHoveredPhoto(hoveredPhoto === idx ? null : idx)
                      }
                      className={`${mobileSpanClass} cursor-pointer transition-all duration-300 ${
                        isDimmed
                          ? "opacity-45 scale-[0.98]"
                          : isFocused
                            ? "-translate-y-1.5 opacity-100"
                            : "opacity-100"
                      }`}
                    >
                      <div
                        className={`${aspectClass} w-full overflow-hidden rounded-sm bg-paper-stone shadow-sm transition-shadow duration-300 hover:shadow-xl`}
                      >
                        <img
                          src={photo.src}
                          alt={photo.alt}
                          className={`h-full w-full object-cover transition-transform duration-500 ease-out ${
                            isFocused ? "scale-[1.04]" : "scale-100"
                          }`}
                        />
                      </div>

                      {/* Click-to-copy film palette dots */}
                      <div
                        className={`mt-2 sm:mt-2.5 flex items-center justify-center gap-1.5 transition-opacity duration-300 ${
                          isFocused ? "opacity-100" : "opacity-55 sm:opacity-40"
                        }`}
                      >
                        {photo.swatches.map((hex) => (
                          <button
                            key={hex}
                            type="button"
                            onClick={(e) => handleCopySwatch(hex, e)}
                            title={`Copy ${hex}`}
                            className="h-2.5 w-2.5 sm:h-3 sm:w-3 rounded-full border border-[#151412]/20 transition-transform hover:scale-125 active:scale-90"
                            style={{ backgroundColor: hex }}
                          />
                        ))}
                      </div>
                    </div>
                  );
                })}
              </div>

              <div className="mt-4 sm:mt-8 text-center">
                <p className="font-serif italic text-[20px] sm:text-[30px] leading-snug text-warmInk-body">
                  Quiet enough to think in. Smart enough to keep up.
                </p>
                {copiedSwatch && (
                  <span className="animate-pop-in mt-1 inline-block font-mono text-[11px] text-warmInk-muted">
                    Copied {copiedSwatch}
                  </span>
                )}
              </div>
            </div>
          </div>
        </div>

        {/* Bottom Interactive Chapter Switcher Rail */}
        <div className="relative z-10 pb-4 sm:pb-5 pt-2 shrink-0 flex items-center justify-center gap-1.5 sm:gap-2 px-3 sm:px-5">
          {CHAPTERS.map((chapter, idx) => {
            const selected = activeIndex === idx;
            return (
              <button
                key={chapter.id}
                type="button"
                onClick={() => jumpToChapter(idx)}
                className={`inline-flex items-center gap-1.5 rounded-full px-2.5 sm:px-3.5 py-1 text-[11px] sm:text-[12px] transition-all duration-200 active:scale-95 focus:outline-none focus-visible:ring-1 focus-visible:ring-warmInk/30 ${
                  selected
                    ? "bg-warmInk text-paper font-medium scale-105 shadow-xs"
                    : "bg-paper-elevated border border-[#151412]/10 text-warmInk-muted hover:text-warmInk hover:border-[#151412]/25"
                }`}
              >
                <span
                  className="h-1.5 w-1.5 rounded-full"
                  style={{ backgroundColor: chapter.color }}
                />
                <span>{chapter.label}</span>
              </button>
            );
          })}
        </div>
      </div>
    </section>
  );
}
