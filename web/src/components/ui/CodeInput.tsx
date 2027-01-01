"use client";

import { Fragment, useState } from "react";
import { cn } from "@/lib/cn";

type CodeInputProps = { label: string; value: string; length: number; numeric?: boolean; onChange: (value: string) => void };

export function CodeInput({ label, value, length, numeric, onChange }: CodeInputProps) {
  const [focused, setFocused] = useState(false);

  function change(event: React.ChangeEvent<HTMLInputElement>) {
    const clean = event.target.value.toUpperCase().replace(numeric ? /\D/g : /[^A-Z0-9]/g, "");
    onChange(clean.slice(0, length));
  }

  return (
    <div className="relative flex items-center gap-2">
      {Array.from({ length }, (_, index) => (
        <Fragment key={index}>
          {index === length / 2 && <span className="h-px w-2.5 flex-none bg-faint" />}
          <span className={cn("grid h-12 min-w-0 flex-1 place-items-center rounded-lg border bg-page text-xl font-semibold transition-colors duration-150", focused && index === Math.min(value.length, length - 1) ? "border-soft" : "border-line")}>
            {value[index] ?? (focused && index === value.length && <span className="h-6 w-px animate-pulse bg-ink" />)}
          </span>
        </Fragment>
      ))}
      <input
        aria-label={label}
        autoFocus
        inputMode={numeric ? "numeric" : "text"}
        autoComplete={numeric ? "one-time-code" : "off"}
        autoCapitalize="characters"
        spellCheck={false}
        value={value}
        onChange={change}
        onFocus={() => setFocused(true)}
        onBlur={() => setFocused(false)}
        className="absolute inset-0 size-full cursor-text opacity-0"
      />
    </div>
  );
}
