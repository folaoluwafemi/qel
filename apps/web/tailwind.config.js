/** @type {import('tailwindcss').Config} */
module.exports = {
  presets: [require("@qel/design-system/src/tailwind-preset.js")],
  content: [
    "./app/**/*.{js,ts,jsx,tsx,mdx}",
    "./pages/**/*.{js,ts,jsx,tsx,mdx}",
    "./components/**/*.{js,ts,jsx,tsx,mdx}",
    "../../packages/design-system/src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      fontFamily: {
        serif: ["var(--font-serif)", "Georgia", "Times New Roman", "serif"],
        sans: ["var(--font-sans)", "-apple-system", "BlinkMacSystemFont", "sans-serif"],
        mono: ["var(--font-mono)", "SF Mono", "Menlo", "Consolas", "monospace"],
      },
      colors: {
        paper: {
          DEFAULT: "#F7F5F0",
          elevated: "#FCFBF8",
          stone: "#EDE9E0",
        },
        graphite: {
          DEFAULT: "#101217",
          elevated: "#181B23",
          surface: "#14171E",
        },
        vermilion: {
          DEFAULT: "#FF4D00",
          hover: "#E04400",
          coral: "#FF8360",
        },
        sage: {
          DEFAULT: "#84A564",
          deep: "#69874D",
          soft: "#EBF1E4",
        },
        cobalt: {
          DEFAULT: "#3B82F6",
          soft: "#EBF3FF",
        },
        amberGold: {
          DEFAULT: "#E8A828",
          soft: "#FDF5E2",
        },
        iris: {
          DEFAULT: "#7C5CFF",
          soft: "#F1EEFF",
        },
        warmInk: {
          DEFAULT: "#151412",
          body: "#3F3C37",
          muted: "#6D6962",
          faint: "#97928A",
        },
      },
    },
  },
  plugins: [],
};
