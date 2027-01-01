"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { UserMenu } from "@/components/panel/UserMenu";
import { CompanyMark } from "@/components/ui/CompanyMark";
import { Icon, type IconName } from "@/components/ui/Icon";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { may, type Permission } from "@/lib/permissions";
import type { Me, ServerState } from "@/lib/types";

const entries: { href: string; key: string; icon: IconName; business: boolean; permission?: Permission }[] = [
  { href: "/", key: "overview", icon: "overview", business: false },
  { href: "/people", key: "people", icon: "people", business: false },
  { href: "/teams", key: "teams", icon: "teams", business: true, permission: "teams" },
  { href: "/sign-in", key: "signIn", icon: "key", business: false, permission: "sign-in" },
  { href: "/activity", key: "activity", icon: "activity", business: true, permission: "activity" },
  { href: "/settings", key: "settings", icon: "settings", business: false },
];

export function Header({ state, me }: { state: ServerState; me: Me }) {
  const path = usePathname();
  const shown = entries.filter((entry) => (!entry.business || state.mode === "business") && (!entry.permission || may(me, entry.permission)));
  const current = shown.findIndex((entry) => entry.href === path);

  return (
    <header className="sticky top-0 z-20">
      <span className="absolute inset-0 -z-10 bg-page/85 backdrop-blur-xl" />
      <div className="mx-auto grid h-16 max-w-[1320px] grid-cols-[minmax(0,1fr)_auto] items-center gap-4 px-4 lg:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)]">
        <div className="flex min-w-0 items-center gap-3">
          <CompanyMark logo={state.logo} organization={state.organization} />
          <b className="truncate text-[15px] font-semibold">{state.organization || t("nav.personal")}</b>
        </div>
        <nav
          aria-label={t("nav.label")}
          className="relative grid auto-cols-fr grid-flow-col rounded-full border border-line bg-pane p-1 max-lg:fixed max-lg:inset-x-3 max-lg:bottom-3 max-lg:rounded-2xl max-lg:shadow-[0_8px_30px_rgb(0_0_0/0.35)]"
        >
          {current >= 0 && (
            <span className="absolute inset-y-1 left-1 transition-[translate] duration-300 ease-out" style={{ width: `calc((100% - 8px) / ${shown.length})`, translate: `${current * 100}%` }}>
              <span className="block size-full rounded-full bg-raised max-lg:rounded-xl" />
            </span>
          )}
          {shown.map(({ href, key, icon }) => (
            <Link
              key={key}
              href={href}
              aria-current={path === href ? "page" : undefined}
              className={cn("relative flex min-w-0 items-center justify-center rounded-full font-medium whitespace-nowrap transition-colors duration-150 hover:text-ink max-lg:h-13 max-lg:flex-col max-lg:gap-1 max-lg:text-[11px] lg:h-9 lg:gap-2 lg:px-4 lg:text-sm", path === href ? "text-ink" : "text-soft")}
            >
              <Icon name={icon} className="size-[18px]" />
              {t(`nav.${key}`)}
            </Link>
          ))}
        </nav>
        <UserMenu me={me} />
      </div>
    </header>
  );
}
