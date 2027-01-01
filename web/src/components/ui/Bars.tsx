"use client";

import { useState } from "react";
import { formatNumber } from "@/i18n/format";
import { cn } from "@/lib/cn";
import type { Point } from "@/lib/overview";

type BarsProps = { points: Point[]; color?: string; className?: string };

export function Bars({ points, color = "bg-chart", className }: BarsProps) {
  const [hovered, setHovered] = useState(-1);
  const top = Math.max(1, ...points.map((point) => point.value));

  return (
    <div role="img" aria-label={points.map((point) => `${point.label}: ${point.value}`).join(", ")} onPointerLeave={() => setHovered(-1)} className={cn("flex h-10 items-end", className)}>
      {points.map((point, index) => (
        <div key={index} onPointerEnter={() => setHovered(index)} className="relative flex h-full min-w-0 flex-1 items-end justify-center">
          <span className={cn("w-3/5 origin-bottom animate-grow rounded-t-[2px]", point.value > 0 ? color : "bg-raised")} style={{ height: point.value > 0 ? `${Math.max(6, (point.value / top) * 100)}%` : "2px", animationDelay: `${index * 14}ms` }} />
          {hovered === index && (
            <span className={cn("pointer-events-none absolute bottom-full z-10 mb-1 rounded-md bg-raised px-2.5 py-1.5 text-xs whitespace-nowrap", index > points.length / 2 ? "right-0" : "left-0")}>
              <b className="font-semibold">{formatNumber(point.value)}</b> <span className="text-soft">{point.label}</span>
            </span>
          )}
        </div>
      ))}
    </div>
  );
}
