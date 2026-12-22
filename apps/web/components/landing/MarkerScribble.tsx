"use client";

import React from "react";

/**
 * Large, sweeping hand-drawn marker scribble shading for full-section backgrounds.
 * Renders overlapping, imperfect diagonal broad-nib strokes like someone loosely
 * shading an area with a translucent felt-tip / Copic marker on paper.
 */
export function MarkerSweepBg({
  color = "#3B82F6",
  opacity = 0.14,
  className = "",
  variant = "hero",
}: {
  color?: string;
  opacity?: number;
  className?: string;
  variant?: "hero" | "stage" | "closing";
}) {
  return (
    <svg
      viewBox="0 0 1200 720"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      preserveAspectRatio="xMidYMid slice"
      className={`pointer-events-none select-none ${className}`}
      aria-hidden="true"
    >
      {variant === "hero" && (
        <g style={{ mixBlendMode: "multiply" }}>
          {/* Primary loose diagonal back-and-forth broad-nib shading */}
          <path
            d="M170 218 C255 155, 345 102, 430 62
               C392 126, 268 232, 198 308
               C312 238, 456 142, 592 66
               C518 164, 340 296, 232 396
               C384 302, 578 176, 756 76
               C662 184, 466 336, 336 446
               C508 344, 718 206, 902 102
               C814 212, 616 364, 488 474
               C658 378, 846 254, 1022 152
               C938 256, 782 378, 668 468
               C798 398, 944 304, 1054 236"
            stroke={color}
            strokeWidth="46"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeOpacity={opacity}
          />
          {/* Second slightly off-axis pass for authentic marker overlap density */}
          <path
            d="M242 264 C354 190, 476 118, 574 74
               C492 162, 368 264, 286 352
               C434 268, 608 164, 770 86
               C684 188, 536 306, 424 402
               C582 316, 760 208, 926 124
               C844 216, 704 326, 596 414"
            stroke={color}
            strokeWidth="28"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeOpacity={opacity * 0.72}
          />
          {/* Stray hurried edge flicks — imperfect human shading */}
          <path
            d="M144 268 C218 214, 290 166, 356 128 M848 394 C928 342, 1006 286, 1078 242"
            stroke={color}
            strokeWidth="16"
            strokeLinecap="round"
            strokeOpacity={opacity * 0.65}
          />
        </g>
      )}

      {variant === "stage" && (
        <g style={{ mixBlendMode: "multiply" }}>
          <path
            d="M110 290 C225 204, 348 128, 466 76
               C388 176, 232 308, 134 408
               C296 308, 492 184, 678 88
               C576 206, 378 364, 244 494
               C428 386, 654 246, 864 134
               C754 262, 548 424, 408 552
               C596 446, 822 306, 1024 196
               C922 318, 742 462, 606 574
               C764 486, 938 378, 1084 294"
            stroke={color}
            strokeWidth="54"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeOpacity={opacity}
            className="transition-colors duration-700"
          />
          <path
            d="M214 352 C348 258, 502 162, 646 96
               C546 212, 396 342, 290 448
               C466 348, 668 228, 854 138
               C756 254, 594 388, 476 492
               C644 402, 834 292, 998 206"
            stroke={color}
            strokeWidth="30"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeOpacity={opacity * 0.68}
            className="transition-colors duration-700"
          />
        </g>
      )}

      {variant === "closing" && (
        <g style={{ mixBlendMode: "multiply" }}>
          <path
            d="M78 320 C212 224, 360 132, 498 68
               C408 182, 238 324, 128 432
               C310 324, 526 194, 728 94
               C618 222, 404 392, 260 526
               C458 412, 704 262, 924 148
               C814 276, 604 446, 464 576
               C666 466, 898 322, 1110 208
               C1004 334, 830 474, 704 584"
            stroke={color}
            strokeWidth="52"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeOpacity={opacity}
          />
          <path
            d="M196 396 C348 292, 522 184, 682 108
               C576 232, 408 374, 294 484
               C488 378, 704 252, 902 156"
            stroke={color}
            strokeWidth="28"
            strokeLinecap="round"
            strokeLinejoin="round"
            strokeOpacity={opacity * 0.65}
          />
        </g>
      )}
    </svg>
  );
}

/**
 * Smaller, inaccurate marker shading patch tucked behind headline phrases or CTAs.
 */
export function MarkerWordSwipe({
  color = "#3B82F6",
  opacity = 0.2,
  className = "",
}: {
  color?: string;
  opacity?: number;
  className?: string;
}) {
  return (
    <svg
      viewBox="0 0 360 110"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      preserveAspectRatio="none"
      className={`pointer-events-none select-none ${className}`}
      aria-hidden="true"
    >
      <g style={{ mixBlendMode: "multiply" }}>
        <path
          d="M18 54 C64 34, 114 20, 152 16
             C118 42, 66 68, 28 84
             C96 60, 178 32, 254 18
             C206 50, 134 78, 92 94
             C170 70, 260 40, 336 24
             C286 58, 224 82, 186 96
             C248 78, 304 58, 344 46"
          stroke={color}
          strokeWidth="20"
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeOpacity={opacity}
        />
        <path
          d="M36 66 C112 40, 206 24, 294 20
             C236 52, 154 76, 102 88
             C188 68, 272 48, 332 36"
          stroke={color}
          strokeWidth="12"
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeOpacity={opacity * 0.7}
        />
      </g>
    </svg>
  );
}
