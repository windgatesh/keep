import { t } from "@/i18n/t";

const locale = "en";
const minute = 60;
const hour = 60 * minute;
const day = 24 * hour;
const week = 7 * day;

const relative = new Intl.RelativeTimeFormat(locale, { numeric: "auto" });
const clock = new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit", hour12: false });
const weekday = new Intl.DateTimeFormat(locale, { weekday: "short" });
const longDay = new Intl.DateTimeFormat(locale, { weekday: "long", day: "numeric", month: "long" });
const change = new Intl.NumberFormat(locale, { style: "percent", maximumFractionDigits: 0, signDisplay: "exceptZero" });
const number = new Intl.NumberFormat(locale);
const date = new Intl.DateTimeFormat(locale, { day: "numeric", month: "short" });

export function formatAgo(seconds: number): string {
  const passed = Math.max(0, Date.now() / 1000 - seconds);

  if (passed < minute) {
    return t("time.now");
  }

  if (passed < hour) {
    return relative.format(-Math.floor(passed / minute), "minute");
  }

  if (passed < day) {
    return relative.format(-Math.floor(passed / hour), "hour");
  }

  if (passed < week) {
    return relative.format(-Math.floor(passed / day), "day");
  }

  return date.format(seconds * 1000);
}

export function formatNumber(value: number): string {
  return number.format(value);
}

export function formatHour(seconds: number): string {
  return clock.format(seconds * 1000);
}

export function formatWeekday(seconds: number): string {
  return weekday.format(seconds * 1000);
}

export function formatDay(seconds: number): string {
  return date.format(seconds * 1000);
}

export function formatDayName(seconds: number): string {
  const today = new Date();
  const yesterday = new Date();
  yesterday.setDate(today.getDate() - 1);
  const then = new Date(seconds * 1000).toDateString();

  if (then === today.toDateString()) {
    return t("time.today");
  }

  if (then === yesterday.toDateString()) {
    return t("time.yesterday");
  }

  return longDay.format(seconds * 1000);
}

export function formatChange(share: number): string {
  return change.format(share);
}
