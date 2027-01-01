"use client";

import { useId, useState } from "react";
import { Icon } from "@/components/ui/Icon";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";

type InputProps = React.ComponentProps<"input">;
type FieldProps = InputProps & { label: string };

export function Input({ className, type, ...props }: InputProps) {
  const [shown, setShown] = useState(false);
  const secret = type === "password";

  return (
    <span className="relative block w-full min-w-0">
      <input
        spellCheck={false}
        type={secret && shown ? "text" : type}
        className={cn("h-10 w-full min-w-0 rounded-lg border border-line bg-page px-3 outline-none transition-colors duration-150 focus:border-soft max-sm:text-base", secret && "pr-11", className)}
        {...props}
      />
      {secret && (
        <button type="button" aria-label={t("common.show")} aria-pressed={shown} onClick={() => setShown(!shown)} className="absolute inset-y-0 right-0 grid w-10 place-items-center rounded-lg text-soft -outline-offset-2 transition-colors duration-150 hover:text-ink">
          <Icon name={shown ? "hide" : "show"} />
        </button>
      )}
    </span>
  );
}

export function Field({ label, ...props }: FieldProps) {
  const id = useId();

  return (
    <div className="min-w-0 text-left">
      <label htmlFor={id} className="block pb-1.5 text-[13px] font-medium">
        {label}
      </label>
      <Input id={id} {...props} />
    </div>
  );
}
