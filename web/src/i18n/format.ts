import { t } from "@/i18n/t";

const locale = "en";
const minute = 60;
const hour = 60 * minute;
const day = 24 * hour;
const week = 7 * day;

const relative = new Intl.RelativeTimeFormat(locale, { numeric: "auto" });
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
