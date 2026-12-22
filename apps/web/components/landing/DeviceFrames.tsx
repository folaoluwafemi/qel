"use client";

import React from "react";

/**
 * Unmistakable desktop app/browser hardware frame.
 * Swap `children` with an <img> screenshot whenever real captures are ready.
 */
export function DesktopAppFrame({
  url = "qel.app",
  metallic = false,
  children,
}: {
  url?: string;
  metallic?: boolean;
  children: React.ReactNode;
}) {
  return (
    <div
      className={
        metallic
          ? "metallic-bevel rounded-[22px] p-[2px]"
          : "rounded-[20px] p-[1px] bg-[#151412]/15 shadow-[0_28px_64px_-24px_rgba(16,18,23,0.28)]"
      }
    >
      <div className="rounded-[19px] bg-[#16181F] p-[6px] sm:p-[8px]">
        <div className="rounded-[13px] overflow-hidden bg-white border border-white/10">
          {/* Crisp OS Window Bar — unmistakably signals "this is software" */}
          <div className="flex items-center justify-between px-4 py-2.5 bg-[#ECEAE4] border-b border-[#151412]/[0.08]">
            <div className="flex items-center gap-1.5">
              <span className="h-2.5 w-2.5 rounded-full bg-[#151412]/20" />
              <span className="h-2.5 w-2.5 rounded-full bg-[#151412]/20" />
              <span className="h-2.5 w-2.5 rounded-full bg-[#151412]/20" />
            </div>
            <div className="rounded-md bg-white/80 border border-[#151412]/[0.07] px-3 py-0.5 font-mono text-[11px] text-[#6D6962]">
              {url}
            </div>
            <div className="w-10" />
          </div>

          {/* App Viewport */}
          {children}
        </div>
      </div>
    </div>
  );
}

/**
 * Unmistakable iPhone hardware silhouette with dark titanium bezel & dynamic island.
 * Swap `children` with an <img> screenshot whenever real mobile captures are ready.
 */
export function MobileDeviceFrame({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="mx-auto w-full max-w-[290px] rounded-[42px] bg-[#14161C] p-[9px] shadow-[0_32px_68px_-20px_rgba(16,18,23,0.42)] ring-1 ring-white/15">
      <div className="rounded-[34px] overflow-hidden bg-[#FCFBF8] relative">
        {/* Status bar + Dynamic Island */}
        <div className="flex items-center justify-between px-6 pt-3 pb-2 text-[11px] font-semibold text-[#151412]">
          <span>9:41</span>
          <span className="h-5 w-20 rounded-full bg-[#14161C]" />
          <span className="flex items-center gap-1">
            <span className="h-2 w-3.5 rounded-[2px] border border-[#151412]/60 p-[1px]">
              <span className="block h-full w-full bg-[#151412]" />
            </span>
          </span>
        </div>

        {/* Mobile App Screen */}
        {children}

        {/* Home indicator */}
        <div className="py-2.5 flex justify-center bg-inherit">
          <span className="h-1 w-24 rounded-full bg-[#151412]/20" />
        </div>
      </div>
    </div>
  );
}
