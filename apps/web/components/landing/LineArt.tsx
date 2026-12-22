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
      <circle cx="13" cy="13" r="2.5" fill="#FF4D00" />
    </svg>
  );
}
