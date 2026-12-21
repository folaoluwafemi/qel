---
version: v1
name: Qel-Design-System
description: |
  Qel's v1 design system pairs a serene, warm editorial paper form factor (inspired by Serendpt's ultra-calm low-chrome layout) with Qel's signature identity: Arizona Flare editorial serif headings, Geist/Inter body UI, Geist Mono metadata, and Qel's signature Fiery Orange (#FF4D00) and Soft Coral (#FF8360) accents. Warm cream light mode is the primary daily surface; inky graphite dark mode remains supported as a secondary theme.

colors:
  # Primary Warm Editorial Light Theme (Default)
  canvas-warm: "#F7F5F0"        # Warm Cream Paper Canvas (Primary Shell)
  surface-paper: "#FAF9F5"      # Elevated Card / Input Surface
  surface-stone: "#EFECE6"      # Recessed Pill / Subtle Container
  surface-light: "#F7F7F9"      # Neutral Light Fallback
  ink-warm: "#171614"           # Primary Warm Charcoal Ink
  body-warm: "rgba(23,22,20,0.82)"
  mute-warm: "#6E6A63"          # Secondary Metadata / Timestamps
  hairline-warm: "rgba(23,22,20,0.08)"
  hairline-warm-strong: "rgba(23,22,20,0.16)"

  # Secondary Inky Graphite Dark Theme
  primary: "#fcfdff"
  primary-on: "#000000"
  ink: "#fcfdff"
  body: "rgba(252,253,255,0.86)"
  charcoal: "rgba(252,253,255,0.7)"
  mute: "#a1a4a5"
  ash: "#888e90"
  stone: "#464a4d"
  on-light: "#171614"
  on-light-mute: "rgba(23,22,20,0.68)"

  # Dark Canvas & Surfaces
  canvas: "#111318"             # Qel Dark Charcoal / Inky Graphite
  canvas-pure: "#000000"        # Pure Black Canvas
  surface-card: "#0a0a0c"       # Dark Card Surface
  surface-elevated: "#101012"   # Elevated Modal / Popover Surface
  surface-deep: "#06060a"       # Deep Recessed Area

  # Dark Hairlines & Dividers
  hairline: "rgba(255,255,255,0.06)"
  hairline-strong: "rgba(255,255,255,0.14)"
  divider-soft: "rgba(255,255,255,0.04)"

  # Brand Accents (Canonical across Light & Dark)
  accent-orange: "#FF4D00"      # Qel Fiery Orange-Red Accent (Primary CTA & Focus)
  accent-orange-hover: "#E04400"
  accent-orange-soft: "rgba(255,77,0,0.10)"
  accent-orange-glow: "rgba(255,77,0,0.22)"
  accent-coral: "#FF8360"       # Qel Soft Coral (Subtle Highlights)
  accent-yellow: "#ffc53d"
  accent-blue: "#3b9eff"
  accent-blue-glow: "rgba(0,117,255,0.34)"
  accent-green: "#11ff99"
  accent-green-glow: "rgba(34,255,153,0.18)"

typography:
  # Editorial & Headings (Mintlify Arizona Flare Serif)
  display-xxl:
    fontFamily: Arizona Flare, Domaine Display, serif
    fontSize: 96px
    fontWeight: 400
    lineHeight: 1.0
    letterSpacing: -0.96px
  display-xl:
    fontFamily: Arizona Flare, Domaine Display, serif
    fontSize: 76.8px
    fontWeight: 400
    lineHeight: 1.0
    letterSpacing: -0.768px
  display-lg:
    fontFamily: Arizona Flare, Domaine Display, serif
    fontSize: 56px
    fontWeight: 400
    lineHeight: 1.15
    letterSpacing: -1.5px
  heading-1:
    fontFamily: Arizona Flare, Domaine Display, serif
    fontSize: 48px
    fontWeight: 400
    lineHeight: 1.15
    letterSpacing: -1.0px
  heading-2:
    fontFamily: Arizona Flare, Domaine Display, serif
    fontSize: 36px
    fontWeight: 400
    lineHeight: 1.2
    letterSpacing: -0.5px
  heading-3:
    fontFamily: Arizona Flare, Domaine Display, serif
    fontSize: 28px
    fontWeight: 400
    lineHeight: 1.25
  heading-4:
    fontFamily: Arizona Flare, Domaine Display, serif
    fontSize: 22px
    fontWeight: 400
    lineHeight: 1.3
    
  # Body & UI Prose (Geist / Inter)
  body-lg:
    fontFamily: Geist, Inter, sans-serif
    fontSize: 18px
    fontWeight: 400
    lineHeight: 1.5
  body-md:
    fontFamily: Geist, Inter, sans-serif
    fontSize: 16px
    fontWeight: 400
    lineHeight: 1.5
    letterSpacing: -0.2px
  body-sm:
    fontFamily: Geist, Inter, sans-serif
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.5
  caption:
    fontFamily: Geist, Inter, sans-serif
    fontSize: 12px
    fontWeight: 400
    lineHeight: 1.4
    
  # Code & Telemetry (Geist Mono)
  code:
    fontFamily: Geist Mono, monospace
    fontSize: 13px
    lineHeight: 1.6

radii:
  sm: "6px"
  md: "10px"
  lg: "12px"                    # Resend Standard Container Radius
  xl: "16px"
  full: "9999px"

shadows:
  glow-orange: "0 0 32px rgba(255, 77, 0, 0.18)"
  glow-subtle: "0 0 24px rgba(255, 255, 255, 0.04)"
  card: "0 1px 2px rgba(0, 0, 0, 0.6), 0 8px 24px rgba(0, 0, 0, 0.4)"
