import React from "react";

export function QelMark({ className = "h-6 w-6" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 28 28"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      aria-hidden="true"
    >
      <circle
        cx="13"
        cy="13"
        r="9.25"
        stroke="currentColor"
        strokeWidth="1.75"
      />
      <path
        d="M17.25 17.25L23.5 23.5"
        stroke="currentColor"
        strokeWidth="1.75"
        strokeLinecap="square"
      />
      <circle cx="13" cy="13" r="2.25" fill="#FF4D00" />
    </svg>
  );
}

export function AcousticPlateSvg({
  className = "w-full h-auto",
  dark = false,
}: {
  className?: string;
  dark?: boolean;
}) {
  const stroke = dark ? "#E8E4DC" : "#171614";
  const muted = dark ? "rgba(232,228,220,0.22)" : "rgba(23,22,20,0.16)";
  const subtle = dark ? "rgba(232,228,220,0.45)" : "rgba(23,22,20,0.45)";

  return (
    <svg
      viewBox="0 0 420 162"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      aria-hidden="true"
    >
      {/* Baseline coordinate grid */}
      <line x1="16" y1="84" x2="404" y2="84" stroke={muted} strokeWidth="1" />
      <line x1="16" y1="42" x2="404" y2="42" stroke={muted} strokeWidth="0.75" strokeDasharray="2 4" />
      <line x1="16" y1="126" x2="404" y2="126" stroke={muted} strokeWidth="0.75" strokeDasharray="2 4" />

      {/* Vertical time ticks */}
      {[40, 100, 160, 220, 280, 340, 392].map((x) => (
        <line key={x} x1={x} y1="138" x2={x} y2="144" stroke={subtle} strokeWidth="1" />
      ))}

      {/* Secondary harmonic trace */}
      <path
        d="M16 84 C36 84, 44 70, 62 74 C80 78, 90 98, 110 92 C130 86, 142 60, 162 66 C182 72, 194 102, 214 94 C234 86, 244 48, 266 58 C288 68, 298 108, 318 96 C338 84, 352 74, 372 80 C384 84, 394 84, 404 84"
        stroke={muted}
        strokeWidth="1"
      />

      {/* Primary prosody contour */}
      <path
        d="M16 84 C28 84, 34 78, 46 78 C58 78, 64 62, 76 64 C88 66, 94 104, 108 102 C122 100, 128 54, 144 52 C160 50, 166 112, 182 110 C198 108, 204 60, 220 62 C236 64, 242 34, 258 36 C274 38, 282 120, 298 116 C314 112, 322 68, 338 70 C354 72, 364 92, 380 86 C390 82, 396 84, 404 84"
        stroke={stroke}
        strokeWidth="1.25"
        strokeLinecap="round"
      />

      {/* Fine vertical impulse stems */}
      {[
        [76, 64],
        [108, 102],
        [144, 52],
        [182, 110],
        [220, 62],
        [258, 36],
        [298, 116],
        [338, 70],
      ].map(([x, y]) => (
        <line key={x} x1={x} y1="84" x2={x} y2={y} stroke={muted} strokeWidth="0.75" />
      ))}

      {/* Single vermilion epiphany peak registration */}
      <line x1="258" y1="22" x2="258" y2="134" stroke="#FF4D00" strokeWidth="1" strokeDasharray="2 3" />
      <circle cx="258" cy="36" r="3.5" fill={dark ? "#111318" : "#FAF9F5"} stroke="#FF4D00" strokeWidth="1.5" />

      {/* Technical labels */}
      <text x="16" y="155" fill={subtle} fontSize="8.5" fontFamily="var(--font-mono), monospace">
        00:00
      </text>
      <text x="220" y="15" fill="#FF4D00" fontSize="8.5" fontFamily="var(--font-mono), monospace">
        PEAK · 138 WPM
      </text>
      <text x="372" y="155" fill={subtle} fontSize="8.5" fontFamily="var(--font-mono), monospace">
        02:40
      </text>
    </svg>
  );
}

export function MemoryGraphSvg({
  className = "w-full h-auto",
  dark = true,
}: {
  className?: string;
  dark?: boolean;
}) {
  const stroke = dark ? "#E8E4DC" : "#171614";
  const muted = dark ? "rgba(232,228,220,0.22)" : "rgba(23,22,20,0.16)";
  const subtle = dark ? "rgba(232,228,220,0.52)" : "rgba(23,22,20,0.48)";
  const fillBg = dark ? "#111318" : "#FAF9F5";

  return (
    <svg
      viewBox="0 0 420 156"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      aria-hidden="true"
    >
      {/* Stratified horizontal layers */}
      <line x1="16" y1="38" x2="404" y2="38" stroke={muted} strokeWidth="0.75" />
      <line x1="16" y1="84" x2="404" y2="84" stroke={muted} strokeWidth="0.75" />
      <line x1="16" y1="130" x2="404" y2="130" stroke={muted} strokeWidth="0.75" />

      {/* Graph connecting arcs */}
      <path d="M98 130 C128 130, 134 84, 166 84" stroke={stroke} strokeWidth="1" />
      <path d="M198 130 C216 130, 218 84, 242 84" stroke={muted} strokeWidth="1" />
      <path d="M166 84 C202 84, 210 38, 250 38" stroke={stroke} strokeWidth="1" />
      <path d="M242 84 C272 84, 290 38, 326 38" stroke={muted} strokeWidth="1" strokeDasharray="3 3" />

      {/* Active resolution arc (Open Void resolved retroactively) */}
      <path
        d="M312 130 C328 106, 332 66, 326 38"
        stroke="#FF4D00"
        strokeWidth="1.25"
      />

      {/* Layer labels */}
      <text x="16" y="32" fill={subtle} fontSize="8" fontFamily="var(--font-mono), monospace">
        L3 · EPISODES
      </text>
      <text x="16" y="78" fill={subtle} fontSize="8" fontFamily="var(--font-mono), monospace">
        L2 · ENTITIES
      </text>
      <text x="16" y="124" fill={subtle} fontSize="8" fontFamily="var(--font-mono), monospace">
        L1 · ATOMS
      </text>

      {/* Nodes - Layer 1 (Sensory atoms) */}
      <circle cx="98" cy="130" r="3.5" fill={stroke} />
      <circle cx="198" cy="130" r="3.5" fill={fillBg} stroke={stroke} strokeWidth="1.25" />
      <circle cx="312" cy="130" r="4" fill="#FF4D00" />

      {/* Nodes - Layer 2 (Entities & claims) */}
      <rect x="161" y="79" width="10" height="10" fill={fillBg} stroke={stroke} strokeWidth="1.25" />
      <rect x="237" y="79" width="10" height="10" fill={fillBg} stroke={subtle} strokeWidth="1" />

      {/* Nodes - Layer 3 (Narrative episodes & open socket) */}
      <circle cx="250" cy="38" r="4.5" fill={fillBg} stroke={stroke} strokeWidth="1.25" />
      <circle cx="326" cy="38" r="5" fill={fillBg} stroke="#FF4D00" strokeWidth="1.5" strokeDasharray="2 2" />

      {/* Annotation */}
      <text x="328" y="26" fill="#FF4D00" fontSize="8" fontFamily="var(--font-mono), monospace">
        VOID RESOLVED
      </text>
    </svg>
  );
}

export function SpatialCanvasSvg({
  className = "w-full h-auto",
  dark = true,
}: {
  className?: string;
  dark?: boolean;
}) {
  const stroke = dark ? "#E8E4DC" : "#171614";
  const muted = dark ? "rgba(232,228,220,0.2)" : "rgba(23,22,20,0.14)";
  const subtle = dark ? "rgba(232,228,220,0.48)" : "rgba(23,22,20,0.45)";
  const fillBg = dark ? "#111318" : "#FAF9F5";

  return (
    <svg
      viewBox="0 0 420 156"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      aria-hidden="true"
    >
      {/* Fine architectural dot/crosshair field */}
      {[48, 128, 208, 288, 368].map((x) =>
        [34, 78, 122].map((y) => (
          <g key={`${x}-${y}`} opacity="0.55">
            <line x1={x - 3} y1={y} x2={x + 3} y2={y} stroke={muted} strokeWidth="0.75" />
            <line x1={x} y1={y - 3} x2={x} y2={y + 3} stroke={muted} strokeWidth="0.75" />
          </g>
        ))
      )}

      {/* Card Node A */}
      <rect x="28" y="26" width="102" height="54" rx="4" fill={fillBg} stroke={stroke} strokeWidth="1" />
      <line x1="38" y1="42" x2="92" y2="42" stroke={stroke} strokeWidth="1.25" />
      <line x1="38" y1="53" x2="112" y2="53" stroke={subtle} strokeWidth="1" />
      <line x1="38" y1="63" x2="80" y2="63" stroke={muted} strokeWidth="1" />

      {/* Card Node B */}
      <rect x="166" y="76" width="104" height="56" rx="4" fill={fillBg} stroke={stroke} strokeWidth="1" />
      <rect x="176" y="86" width="24" height="24" rx="2" stroke={subtle} strokeWidth="1" />
      <line x1="208" y1="92" x2="256" y2="92" stroke={stroke} strokeWidth="1.25" />
      <line x1="208" y1="103" x2="244" y2="103" stroke={subtle} strokeWidth="1" />
      <line x1="176" y1="120" x2="256" y2="120" stroke={muted} strokeWidth="1" />

      {/* Card Node C (Target Synthesis) */}
      <rect x="304" y="22" width="90" height="52" rx="4" fill={fillBg} stroke="#FF4D00" strokeWidth="1.15" />
      <circle cx="316" cy="36" r="2.5" fill="#FF4D00" />
      <line x1="325" y1="36" x2="380" y2="36" stroke={stroke} strokeWidth="1.25" />
      <line x1="314" y1="50" x2="376" y2="50" stroke={subtle} strokeWidth="1" />
      <line x1="314" y1="60" x2="352" y2="60" stroke={muted} strokeWidth="1" />

      {/* Bezier connector A -> B */}
      <path d="M130 53 C156 53, 144 104, 166 104" stroke={stroke} strokeWidth="1" />
      <circle cx="130" cy="53" r="2.25" fill={stroke} />
      <circle cx="166" cy="104" r="2.25" fill={fillBg} stroke={stroke} strokeWidth="1" />

      {/* Bezier connector B -> C */}
      <path d="M270 104 C294 104, 282 48, 304 48" stroke="#FF4D00" strokeWidth="1.15" />
      <circle cx="270" cy="104" r="2.25" fill="#FF4D00" />
      <path d="M299 44.5L304 48L299 51.5" stroke="#FF4D00" strokeWidth="1.15" strokeLinecap="round" strokeLinejoin="round" />

      <text x="28" y="144" fill={subtle} fontSize="8" fontFamily="var(--font-mono), monospace">
        EDGE: REINFORCES · CRDT SYNC
      </text>
    </svg>
  );
}

export function DreamOrbitSvg({
  className = "w-full h-auto",
  dark = true,
}: {
  className?: string;
  dark?: boolean;
}) {
  const stroke = dark ? "#E8E4DC" : "#171614";
  const muted = dark ? "rgba(232,228,220,0.22)" : "rgba(23,22,20,0.16)";
  const subtle = dark ? "rgba(232,228,220,0.5)" : "rgba(23,22,20,0.45)";
  const fillBg = dark ? "#111318" : "#FAF9F5";

  return (
    <svg
      viewBox="0 0 420 156"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      aria-hidden="true"
    >
      {/* Axis lines */}
      <line x1="210" y1="12" x2="210" y2="144" stroke={muted} strokeWidth="0.75" />
      <line x1="60" y1="78" x2="360" y2="78" stroke={muted} strokeWidth="0.75" />

      {/* Concentric ellipses (consolidation cycles) */}
      <ellipse cx="210" cy="78" rx="124" ry="52" stroke={muted} strokeWidth="1" strokeDasharray="2 4" />
      <ellipse cx="210" cy="78" rx="84" ry="38" stroke={stroke} strokeWidth="1" />
      <ellipse cx="210" cy="78" rx="42" ry="20" stroke={muted} strokeWidth="1" />

      {/* Tangential synthesis chord */}
      <line x1="138" y1="54" x2="294" y2="104" stroke="#FF4D00" strokeWidth="1.1" />

      {/* Orbital nodes */}
      <circle cx="138" cy="54" r="3.5" fill={fillBg} stroke="#FF4D00" strokeWidth="1.5" />
      <circle cx="294" cy="104" r="3.5" fill="#FF4D00" />
      <circle cx="210" cy="78" r="3" fill={stroke} />
      <circle cx="268" cy="48" r="3" fill={fillBg} stroke={stroke} strokeWidth="1.25" />
      <circle cx="114" cy="96" r="3" fill={fillBg} stroke={subtle} strokeWidth="1" />

      <text x="20" y="24" fill={subtle} fontSize="8" fontFamily="var(--font-mono), monospace">
        03:00 UTC · CONSOLIDATION
      </text>
      <text x="292" y="144" fill={subtle} fontSize="8" fontFamily="var(--font-mono), monospace">
        PATTERN EMERGENCE
      </text>
    </svg>
  );
}

export function EpistemicDiagramSvg({ className = "w-full h-auto" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 460 170"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      aria-hidden="true"
    >
      {/* Left query origin */}
      <rect x="8" y="64" width="106" height="42" rx="6" fill="#F7F5F0" stroke="#171614" strokeWidth="1.1" />
      <text x="20" y="82" fill="#6E6A63" fontSize="8" fontFamily="var(--font-mono), monospace">
        QUERY
      </text>
      <text x="20" y="96" fill="#171614" fontSize="10" fontFamily="var(--font-sans), sans-serif" fontWeight="500">
        "Studio direction?"
      </text>

      {/* Branching hairlines */}
      <path d="M114 85 C154 85, 152 30, 198 30" stroke="#171614" strokeWidth="1.1" />
      <path d="M114 85 L198 85" stroke="rgba(23,22,20,0.45)" strokeWidth="1" />
      <path d="M114 85 C154 85, 152 140, 198 140" stroke="#FF4D00" strokeWidth="1.1" strokeDasharray="3 3" />

      {/* Row 1: Ground Truth */}
      <rect x="198" y="12" width="252" height="36" rx="6" fill="#FFFFFF" stroke="rgba(23,22,20,0.16)" strokeWidth="1" />
      <circle cx="212" cy="30" r="3" fill="#171614" />
      <text x="224" y="27" fill="#171614" fontSize="10" fontFamily="var(--font-sans), sans-serif" fontWeight="500">
        Verified Fact — Warm plaster &amp; quiet serif
      </text>
      <text x="224" y="40" fill="#6E6A63" fontSize="8" fontFamily="var(--font-mono), monospace">
        Π = 1.00 · 14 SAVED PINS + 2 VOICE NOTES
      </text>

      {/* Row 2: Inference */}
      <rect x="198" y="67" width="252" height="36" rx="6" fill="#FFFFFF" stroke="rgba(23,22,20,0.12)" strokeWidth="1" />
      <circle cx="212" cy="85" r="3" fill="#FAF9F5" stroke="#171614" strokeWidth="1.25" />
      <text x="224" y="82" fill="#171614" fontSize="10" fontFamily="var(--font-sans), sans-serif" fontWeight="500">
        Inference — Rejecting neon SaaS aesthetics
      </text>
      <text x="224" y="95" fill="#6E6A63" fontSize="8" fontFamily="var(--font-mono), monospace">
        Π ≈ 0.88 · PATTERN ACROSS 6 WEEKS
      </text>

      {/* Row 3: Open Epistemic Void */}
      <rect x="198" y="122" width="252" height="36" rx="6" fill="#FAF9F5" stroke="#FF4D00" strokeWidth="1" strokeDasharray="3 2" />
      <circle cx="212" cy="140" r="3.2" fill="#FAF9F5" stroke="#FF4D00" strokeWidth="1.35" />
      <text x="224" y="137" fill="#171614" fontSize="10" fontFamily="var(--font-sans), sans-serif" fontWeight="500">
        Open Socket — Launch timeline undecided
      </text>
      <text x="224" y="150" fill="#FF4D00" fontSize="8" fontFamily="var(--font-mono), monospace">
        HELD QUIETLY · NO INTERROGATION
      </text>
    </svg>
  );
}

export function ColophonCompassSvg({ className = "w-full h-auto" }: { className?: string }) {
  return (
    <svg
      viewBox="0 0 320 320"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={className}
      aria-hidden="true"
    >
      <circle cx="160" cy="160" r="144" stroke="currentColor" strokeOpacity="0.1" strokeWidth="1" />
      <circle cx="160" cy="160" r="102" stroke="currentColor" strokeOpacity="0.14" strokeWidth="1" strokeDasharray="2 5" />
      <circle cx="160" cy="160" r="56" stroke="currentColor" strokeOpacity="0.12" strokeWidth="1" />
      <line x1="160" y1="8" x2="160" y2="312" stroke="currentColor" strokeOpacity="0.1" strokeWidth="1" />
      <line x1="8" y1="160" x2="312" y2="160" stroke="currentColor" strokeOpacity="0.1" strokeWidth="1" />
      <line x1="58" y1="58" x2="262" y2="262" stroke="currentColor" strokeOpacity="0.08" strokeWidth="1" />
      <circle cx="160" cy="160" r="3.5" fill="#FF4D00" />
      <circle cx="232" cy="88" r="3" fill="none" stroke="currentColor" strokeOpacity="0.35" strokeWidth="1.25" />
    </svg>
  );
}
