"use client";

import React, { useState } from "react";

interface OrbitNode {
  id: string;
  label: string;
  color: string;
  cx: number;
  cy: number;
  path: string;
}

const ORBIT_NODES: OrbitNode[] = [
  {
    id: "voice",
    label: "Voice",
    color: "#FF4D00",
    cx: 44,
    cy: 105,
    path: "M44 105 C140 42, 220 105, 320 105",
  },
  {
    id: "moments",
    label: "Moments",
    color: "#84A564",
    cx: 110,
    cy: 165,
    path: "M110 165 C195 148, 255 105, 320 105",
  },
  {
    id: "reads",
    label: "Reads",
    color: "#3B82F6",
    cx: 596,
    cy: 105,
    path: "M596 105 C500 168, 420 105, 320 105",
  },
  {
    id: "notes",
    label: "Notes",
    color: "#E8A828",
    cx: 530,
    cy: 45,
    path: "M530 45 C445 62, 385 105, 320 105",
  },
  {
    id: "taste",
    label: "Taste",
    color: "#7C5CFF",
    cx: 235,
    cy: 60,
    path: "M235 60 C270 68, 290 92, 320 105",
  },
];

export function ProblemSection() {
  const [activeId, setActiveId] = useState<string | null>(null);
  const [pointer, setPointer] = useState({ x: 50, y: 50, tx: 0, ty: 0 });

  const activeNode = ORBIT_NODES.find((n) => n.id === activeId);

  const handleMouseMove = (e: React.MouseEvent<HTMLDivElement>) => {
    const rect = e.currentTarget.getBoundingClientRect();
    const px = ((e.clientX - rect.left) / rect.width) * 100;
    const py = ((e.clientY - rect.top) / rect.height) * 100;
    const tx = (px / 100 - 0.5) * 14;
    const ty = (py / 100 - 0.5) * 10;
    setPointer({ x: px, y: py, tx, ty });
  };

  return (
    <section
      id="promise"
      onMouseMove={handleMouseMove}
      onMouseLeave={() => {
        setPointer({ x: 50, y: 50, tx: 0, ty: 0 });
        setActiveId(null);
      }}
      className="relative bg-graphite text-white min-h-[calc(100dvh-var(--nav-h))] flex flex-col justify-center py-14 sm:py-20 overflow-hidden"
    >
      {/* Subtle live pointer-tracking metallic ambient light */}
      <div
        className="pointer-events-none absolute inset-0 transition-opacity duration-500"
        style={{
          background: `radial-gradient(520px circle at ${pointer.x}% ${pointer.y}%, ${
            activeNode ? `${activeNode.color}22` : "rgba(255,255,255,0.06)"
          }, transparent 68%)`,
        }}
      />

      <div className="relative z-10 mx-auto w-full max-w-5xl px-5 sm:px-6 text-center">
        <h2 className="mx-auto max-w-3xl font-serif text-[44px] sm:text-[62px] lg:text-[72px] font-normal leading-[0.98] tracking-[-0.025em] text-white">
          AI knows the internet.{" "}
          <em className="italic text-[#D8D3CA]">It doesn&apos;t know you.</em>
        </h2>

        {/* Kinetic orbital line art with live flowing signal pulses */}
        <div
          className="mt-10 sm:mt-14 mx-auto max-w-2xl transition-transform duration-300 ease-out"
          style={{
            transform: `translate3d(${pointer.tx}px, ${pointer.ty}px, 0)`,
          }}
        >
          <svg
            viewBox="0 0 640 210"
            className="w-full h-auto select-none"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <defs>
              <radialGradient id="qelCoreGlow" cx="50%" cy="50%" r="50%">
                <stop
                  offset="0%"
                  stopColor={activeNode ? activeNode.color : "#FF6B35"}
                  stopOpacity={activeNode ? "0.6" : "0.42"}
                />
                <stop offset="45%" stopColor="#3B82F6" stopOpacity="0.16" />
                <stop offset="100%" stopColor="#101217" stopOpacity="0" />
              </radialGradient>
              <linearGradient id="metalRing" x1="0%" y1="0%" x2="100%" y2="100%">
                <stop offset="0%" stopColor="#FFFFFF" stopOpacity="0.58" />
                <stop offset="35%" stopColor="#FF4D00" stopOpacity="0.72" />
                <stop offset="70%" stopColor="#3B82F6" stopOpacity="0.72" />
                <stop offset="100%" stopColor="#84A564" stopOpacity="0.6" />
              </linearGradient>
            </defs>

            <circle cx="320" cy="105" r="82" fill="url(#qelCoreGlow)" />

            <ellipse
              cx="320"
              cy="105"
              rx="280"
              ry="72"
              stroke="rgba(255,255,255,0.12)"
              strokeWidth="1"
            />
            <ellipse
              cx="320"
              cy="105"
              rx="200"
              ry="52"
              stroke="rgba(255,255,255,0.18)"
              strokeWidth="1"
              strokeDasharray="3 5"
            />
            <ellipse
              cx="320"
              cy="105"
              rx="116"
              ry="34"
              stroke="url(#metalRing)"
              strokeWidth="1.25"
            />

            {ORBIT_NODES.map((node, idx) => {
              const isFocus = activeId === node.id;
              const isDimmed = activeId !== null && !isFocus;
              return (
                <g key={node.id}>
                  {/* Base thread */}
                  <path
                    d={node.path}
                    stroke={node.color}
                    strokeWidth={isFocus ? "2" : "1.1"}
                    strokeOpacity={isDimmed ? "0.16" : isFocus ? "0.95" : "0.55"}
                    className="transition-all duration-300"
                  />
                  {/* Traveling luminous signal pulse */}
                  <path
                    d={node.path}
                    stroke={node.color}
                    strokeWidth={isFocus ? "2.6" : "1.8"}
                    strokeLinecap="round"
                    strokeOpacity={isDimmed ? "0.1" : "1"}
                    className="animate-orbit-flow"
                    style={{ animationDelay: `${idx * 0.65}s` }}
                  />
                  <circle
                    cx={node.cx}
                    cy={node.cy}
                    r="22"
                    fill="transparent"
                    className="cursor-pointer"
                    onMouseEnter={() => setActiveId(node.id)}
                    onClick={() =>
                      setActiveId(activeId === node.id ? null : node.id)
                    }
                  />
                  <circle
                    cx={node.cx}
                    cy={node.cy}
                    r={isFocus ? "7" : "4.2"}
                    fill={node.color}
                    className="pointer-events-none transition-all duration-200"
                  />
                </g>
              );
            })}

            {/* Brushed metallic core */}
            <circle
              cx="320"
              cy="105"
              r={activeNode ? "17" : "14"}
              fill="#14171F"
              stroke={activeNode ? activeNode.color : "url(#metalRing)"}
              strokeWidth="1.75"
              className="transition-all duration-300"
            />
            <circle cx="320" cy="105" r="4.5" fill="#FFFFFF" />
          </svg>
        </div>

        {/* Interactive orbit pills */}
        <div className="mt-8 flex flex-wrap items-center justify-center gap-2">
          {ORBIT_NODES.map((node) => {
            const selected = activeId === node.id;
            return (
              <button
                key={node.id}
                type="button"
                onMouseEnter={() => setActiveId(node.id)}
                onClick={() =>
                  setActiveId(activeId === node.id ? null : node.id)
                }
                className={`inline-flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-[12px] transition-all duration-200 active:scale-95 ${
                  selected
                    ? "bg-white/15 text-white border border-white/30 scale-105"
                    : "bg-white/[0.04] text-white/60 border border-white/[0.08] hover:text-white hover:border-white/20"
                }`}
              >
                <span
                  className="h-2 w-2 rounded-full"
                  style={{ backgroundColor: node.color }}
                />
                <span>{node.label}</span>
              </button>
            );
          })}
        </div>
      </div>
    </section>
  );
}
