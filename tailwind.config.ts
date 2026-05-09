import type { Config } from "tailwindcss"

// Note: Tailwind v4 uses CSS-first configuration via @theme in index.css.
// This file is kept for tooling compatibility.
export default {
  darkMode: ["class"],
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: { extend: {} },
  plugins: [],
} satisfies Config
