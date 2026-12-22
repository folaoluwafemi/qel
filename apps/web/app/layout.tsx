import type { Metadata } from "next";
import { EB_Garamond, Hanken_Grotesk, Geist_Mono } from "next/font/google";
import "./globals.css";

const ebGaramond = EB_Garamond({
  subsets: ["latin"],
  weight: ["400", "500", "600"],
  style: ["normal", "italic"],
  variable: "--font-serif",
  display: "swap",
});

const hankenGrotesk = Hanken_Grotesk({
  subsets: ["latin"],
  weight: ["400", "500", "600", "700"],
  variable: "--font-sans",
  display: "swap",
});

const geistMono = Geist_Mono({
  subsets: ["latin"],
  variable: "--font-mono",
  display: "swap",
});

export const metadata: Metadata = {
  title: "Qel — Your Personal Cognitive OS",
  description:
    "Capture voice, taste, and half-formed thoughts without folders—and turn them into action.",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html
      lang="en"
      className={`${ebGaramond.variable} ${hankenGrotesk.variable} ${geistMono.variable} scroll-smooth`}
    >
      <body className="min-h-screen bg-paper text-warmInk font-sans antialiased">
        {children}
      </body>
    </html>
  );
}
