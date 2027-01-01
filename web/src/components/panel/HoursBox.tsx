"use client";

import { useState } from "react";
import { Box } from "@/components/ui/Box";
import { formatNumber, formatWeekday } from "@/i18n/format";
import { t } from "@/i18n/t";
import { busyHours, type SyncHour } from "@/lib/overview";

const monday = new Date(2024, 0, 1, 12).getTime() / 1000;
const daySize = 24 * 3600;
const levels = 5;
const days = Array.from({ length: 7 }, (_, index) => formatWeekday(monday + index * daySize));
const shownHours = [0, 6, 12, 18];

function toneOf(count: number, top: number): string {
  if (count === 0) {
    return "var(--surface)";
  }

  return `color-mix(in oklab, var(--chart) ${(Math.ceil((count / top) * levels) / levels) * 100}%, var(--surface))`;
}

export function HoursBox({ syncs, className }: { syncs: SyncHour[]; className?: string }) {
  const [hovered, setHovered] = useState(-1);
  const cells = busyHours(syncs);
  const top = Math.max(1, ...cells.map((cell) => cell.count));
  const shown = cells[hovered] ?? cells.reduce((best, cell) => (cell.count > best.count ? cell : best));
  const readout = t("overview.hour", { day: days[shown.day], hour: `${String(shown.hour).padStart(2, "0")}:00`, count: formatNumber(shown.count) });

  return (
    <Box title={t("overview.hours")} action={<span className="truncate text-[13px] text-soft tabular-nums">{readout}</span>} className={className}>
      <div className="my-auto flex items-start gap-3 text-xs text-faint" onPointerLeave={() => setHovered(-1)}>
        <div className="grid flex-none grid-rows-7 gap-[3px]" aria-hidden="true">
          {days.map((day) => (
            <span key={day} className="flex h-7 items-center">
              {day}
            </span>
          ))}
        </div>
        <div className="min-w-0 flex-1">
          <div role="img" aria-label={`${t("overview.hours")}: ${readout}`} className="grid grid-cols-24 gap-[3px]">
            {cells.map((cell, index) => (
              <span key={index} onPointerEnter={() => setHovered(index)} className="h-7 animate-pop rounded-[4px] hover:ring-[1.5px] hover:ring-ink" style={{ background: toneOf(cell.count, top), animationDelay: `${(cell.hour + cell.day) * 14}ms` }} />
            ))}
          </div>
          <div className="mt-2 grid grid-cols-4 tabular-nums" aria-hidden="true">
            {shownHours.map((hour) => (
              <span key={hour}>{String(hour).padStart(2, "0")}:00</span>
            ))}
          </div>
        </div>
      </div>
    </Box>
  );
}
