import { formatDay, formatHour, formatWeekday } from "@/i18n/format";
import { api } from "@/lib/api";

export type SyncHour = { hour: number; count: number };
export type SignInHour = { hour: number; entered: number; refused: number };
export type Overview = { syncs: SyncHour[]; signIns: SignInHour[]; lastSync: number };
export type Point = { label: string; value: number };

export const ranges = ["day", "week", "month"] as const;

export type Range = (typeof ranges)[number];

const hourSize = 3600;
const rangeDays: Record<Exclude<Range, "day">, number> = { week: 7, month: 30 };

export function getOverview() {
  return api<Overview>("GET", "/overview");
}

function currentHour(): number {
  return Math.floor(Date.now() / 1000 / hourSize) * hourSize;
}

function startOfDay(daysAgo: number): number {
  const day = new Date();
  day.setHours(0, 0, 0, 0);
  day.setDate(day.getDate() - daysAgo);

  return day.getTime() / 1000;
}

function sumBetween(syncs: SyncHour[], from: number, until: number): number {
  return syncs.filter(({ hour }) => hour >= from && hour < until).reduce((total, { count }) => total + count, 0);
}

export function pointsFor(syncs: SyncHour[], range: Range): Point[] {
  if (range === "day") {
    const current = currentHour();

    return Array.from({ length: 24 }, (_, index) => {
      const hour = current - (23 - index) * hourSize;

      return { label: formatHour(hour), value: sumBetween(syncs, hour, hour + hourSize) };
    });
  }

  const days = rangeDays[range];

  return Array.from({ length: days }, (_, index) => {
    const ago = days - 1 - index;
    const from = startOfDay(ago);

    return { label: range === "week" ? formatWeekday(from) : formatDay(from), value: sumBetween(syncs, from, startOfDay(ago - 1)) };
  });
}

export function totalOf(points: Point[]): number {
  return points.reduce((total, point) => total + point.value, 0);
}

function rangeStart(range: Range): number {
  return range === "day" ? currentHour() - 23 * hourSize : startOfDay(rangeDays[range] - 1);
}

export function changeOf(syncs: SyncHour[], range: Range): number | null {
  if (range === "month") {
    return null;
  }

  const shift = (range === "day" ? 1 : rangeDays[range]) * 24 * hourSize;
  const start = rangeStart(range);
  const before = sumBetween(syncs, start - shift, currentHour() - shift);

  return before === 0 ? null : sumBetween(syncs, start, currentHour()) / before - 1;
}

export type HourCell = { day: number; hour: number; count: number };

export function busyHours(syncs: SyncHour[]): HourCell[] {
  const cells = Array.from({ length: 7 * 24 }, (_, index) => ({ day: Math.floor(index / 24), hour: index % 24, count: 0 }));

  for (const { hour, count } of syncs) {
    const at = new Date(hour * 1000);
    cells[((at.getDay() + 6) % 7) * 24 + at.getHours()].count += count;
  }

  return cells;
}
