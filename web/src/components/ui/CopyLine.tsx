"use client";

import { Button } from "@/components/ui/Button";
import { t } from "@/i18n/t";
import { toast } from "@/lib/toast";

function selectText(target: HTMLElement) {
  const range = document.createRange();
  range.selectNodeContents(target);
  const selection = window.getSelection();
  selection?.removeAllRanges();
  selection?.addRange(range);
}

export function CopyLine({ text, strong }: { text: string; strong?: boolean }) {
  async function copy(event: React.MouseEvent<HTMLButtonElement>) {
    const line = event.currentTarget.previousElementSibling;

    try {
      await navigator.clipboard.writeText(text);
      toast(t("common.copied"));
    } catch {
      if (line instanceof HTMLElement) {
        selectText(line);
      }
    }
  }

  return (
    <div className="flex gap-2">
      <span className="h-11 min-w-0 flex-1 truncate rounded-full bg-surface px-5 font-mono text-[13.5px] leading-[44px]">{text}</span>
      <Button tone={strong ? "strong" : "plain"} onClick={copy}>
        {t("common.copy")}
      </Button>
    </div>
  );
}
