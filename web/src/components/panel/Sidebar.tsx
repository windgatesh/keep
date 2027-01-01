"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { LuKeyRound, LuList, LuSettings, LuUsers } from "react-icons/lu";
import { Avatar } from "@/components/ui/Avatar";
import { Logo } from "@/components/ui/Logo";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import type { Me, ServerState } from "@/lib/types";

const entries = [
  { href: "/", key: "people", Icon: LuUsers, business: false },
  { href: "/sign-in", key: "signIn", Icon: LuKeyRound, business: false },
  { href: "/activity", key: "activity", Icon: LuList, business: true },
  { href: "/settings", key: "settings", Icon: LuSettings, business: false },
];

export function Sidebar({ state, me }: { state: ServerState; me: Me }) {
  const path = usePathname();
  const shown = entries.filter((entry) => !entry.business || state.mode === "business");

  return (
    <aside className="flex flex-col px-3.5 pt-4 pb-1.5 md:sticky md:top-0 md:h-dvh md:px-4 md:pt-[26px] md:pb-[22px]">
      <div className="flex min-w-0 items-center gap-[13px] px-1 pb-3.5 md:px-2.5 md:pb-[30px]">
        <Logo />
        <div className="min-w-0">
          <b className="block truncate text-base leading-tight font-semibold">{state.organization || t("nav.personal")}</b>
          <small className="block truncate text-[13px] text-soft">{new URL(state.address).host}</small>
        </div>
      </div>
      <nav aria-label={t("nav.label")} className="flex gap-[3px] overflow-x-auto [scrollbar-width:none] md:grid">
        {shown.map(({ href, key, Icon }) => (
          <Link
            key={key}
            href={href}
            aria-current={path === href ? "page" : undefined}
            className={cn("flex h-[38px] flex-none items-center gap-[13px] rounded-full px-3 font-medium whitespace-nowrap transition-colors duration-150 hover:text-ink md:h-[42px] md:rounded-xl", path === href ? "bg-surface text-ink" : "text-soft")}
          >
            <Icon className="hidden size-[18px] md:block" aria-hidden="true" />
            {t(`nav.${key}`)}
          </Link>
        ))}
      </nav>
      <div className="mt-auto hidden min-w-0 items-center gap-3 px-2.5 text-sm text-soft md:flex">
        <Avatar name={me.name} className="size-[30px] text-[11px] text-ink" />
        <span className="truncate">{me.name}</span>
      </div>
    </aside>
  );
}
