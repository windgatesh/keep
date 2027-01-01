"use client";

import { useState } from "react";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import type { Point } from "@/lib/overview";

type SignInBarsProps = { entered: Point[]; refused: Point[]; className?: string };

export function SignInBars({ entered, refused, className }: SignInBarsProps) {
  const [hovered, setHovered] = useState(-1);
  const top = Math.max(1, ...entered.map((point, index) => point.value + refused[index].value));

  return (
    <div className={cn("relative flex h-20 items-end gap-[3px]", className)} onPointerLeave={() => setHovered(-1)}>
      {entered.map((point, index) => {
        const total = point.value + refused[index].value;
        const label = `${t("overview.entered", { count: point.value })}, ${t("overview.refused", { count: refused[index].value })}`;

        return (
          <div key={index} role="img" aria-label={`${point.label}: ${label}`} onPointerEnter={() => setHovered(index)} className="relative flex h-full min-w-0 flex-1 flex-col justify-end gap-0.5">
            {refused[index].value > 0 && <span className="block origin-bottom animate-grow rounded-sm bg-red" style={{ height: `${(refused[index].value / top) * 100}%` }} />}
            {point.value > 0 && <span className={cn("block origin-bottom animate-grow rounded-sm bg-chart transition-opacity duration-150", hovered >= 0 && hovered !== index && "opacity-45")} style={{ height: `${(point.value / top) * 100}%`, animationDelay: `${index * 12}ms` }} />}
            {total === 0 && <span className="block h-[3px] rounded-sm bg-raised" />}
            {hovered === index && (
              <span className={cn("pointer-events-none absolute bottom-full z-10 mb-2 rounded-lg bg-raised px-3 py-2 text-xs whitespace-nowrap text-soft", index > entered.length / 2 ? "right-0" : "left-0")}>
                <b className="block text-sm font-semibold text-ink">{label}</b>
                {point.label}
              </span>
            )}
          </div>
        );
      })}
    </div>
  );
}
