"use client";

import { useEffect, useRef, useState } from "react";
import { formatNumber } from "@/i18n/format";

const duration = 700;

export function Count({ value }: { value: number }) {
  const [shown, setShown] = useState(0);
  const last = useRef(0);

  useEffect(() => {
    const from = last.current;
    const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    const started = performance.now();
    let frame = 0;

    function step(now: number) {
      const progress = still ? 1 : Math.min(1, Math.max(0, now - started) / duration);
      last.current = Math.round(from + (value - from) * (1 - (1 - progress) ** 3));
      setShown(last.current);

      if (progress < 1) {
        frame = requestAnimationFrame(step);
      }
    }

    frame = requestAnimationFrame(step);

    return () => cancelAnimationFrame(frame);
  }, [value]);

  return <span className="tabular-nums">{formatNumber(shown)}</span>;
}
