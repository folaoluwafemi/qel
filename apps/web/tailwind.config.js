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
        sans: ["var(--font-sans)", "Inter", "-apple-system", "BlinkMacSystemFont", "sans-serif"],
        mono: ["var(--font-mono)", "SF Mono", "Menlo", "Consolas", "monospace"],
      },
      colors: {
        paper: {
          DEFAULT: "#F7F5F0",
          elevated: "#FAF9F5",
          stone: "#EFECE6",
        },
        graphite: {
          DEFAULT: "#111318",
          elevated: "#181B22",
          border: "rgba(255, 255, 255, 0.10)",
        },
        vermilion: {
          DEFAULT: "#FF4D00",
          hover: "#E04400",
          coral: "#FF8360",
        },
        warmInk: {
          DEFAULT: "#171614",
          body: "#3F3C37",
          muted: "#6E6A63",
          faint: "#9A958C",
        },
      },
    },
  },
  plugins: [],
};
