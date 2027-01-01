"use client";

import Link from "next/link";
import { useState } from "react";
import { Avatar } from "@/components/ui/Avatar";
import { Icon } from "@/components/ui/Icon";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { useServer } from "@/lib/server-state";
import { signOut } from "@/lib/session";
import type { Me } from "@/lib/types";

const entryStyle = "flex h-10 w-full items-center gap-3 rounded-lg px-3 text-sm text-soft transition-colors duration-150 hover:bg-surface hover:text-ink";

export function UserMenu({ me }: { me: Me }) {
  const { refresh } = useServer();
  const [open, setOpen] = useState(false);

  async function leave() {
    await signOut();
    await refresh();
  }

  function closeOutside(event: React.FocusEvent<HTMLDivElement>) {
    if (!event.currentTarget.contains(event.relatedTarget)) {
      setOpen(false);
    }
  }

  function closeOnEscape(event: React.KeyboardEvent) {
    if (event.key === "Escape") {
      setOpen(false);
    }
  }

  return (
    <div className="relative justify-self-end" onBlur={closeOutside} onKeyDown={closeOnEscape}>
      <button type="button" aria-expanded={open} aria-label={t("nav.account")} onClick={() => setOpen(!open)} className={cn("flex items-center gap-2.5 rounded-full p-1 transition-colors duration-150 hover:bg-surface md:pr-3", open && "bg-surface")}>
        <Avatar name={me.name} size="small" />
        <span className="text-sm font-medium max-md:hidden">{me.name}</span>
        <Icon name="next" className={cn("size-3 text-soft transition-[rotate] duration-200 max-md:hidden", open ? "-rotate-90" : "rotate-90")} />
      </button>
      {open && (
        <div tabIndex={-1} className="absolute top-full right-0 mt-2 w-64 origin-top-right animate-pop rounded-2xl border border-line bg-pane p-1.5 shadow-[0_16px_40px_rgb(0_0_0/0.35)] outline-none">
          <div className="px-3 pt-2.5 pb-3">
            <b className="block truncate text-sm font-semibold">{me.name}</b>
            <span className="block truncate text-[13px] text-soft">{me.email}</span>
          </div>
          <Link href="/settings" onClick={() => setOpen(false)} className={entryStyle}>
            <Icon name="settings" className="size-[18px]" />
            {t("nav.settings")}
          </Link>
          <button type="button" onClick={leave} className={entryStyle}>
            <Icon name="leave" className="size-[18px]" />
            {t("common.signOut")}
          </button>
        </div>
      )}
    </div>
  );
}
