"use client";

import { useState } from "react";
import { CopyLine } from "@/components/ui/CopyLine";
import { Icon, type IconName } from "@/components/ui/Icon";
import { Switch } from "@/components/ui/Switch";
import { Tile } from "@/components/ui/Tile";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { changePermissions } from "@/lib/people";
import { adminCommand, permissions, type Permission } from "@/lib/permissions";
import type { Me, Person } from "@/lib/types";

export const permissionIcons: Record<Permission, IconName> = { people: "people", teams: "teams", "sign-in": "key", activity: "activity" };

type PermissionListProps = { person: Person; me: Me; onChanged: () => Promise<void> };

export function PermissionList({ person, me, onChanged }: PermissionListProps) {
  const [busy, setBusy] = useState(false);
  const [asking, setAsking] = useState(false);

  async function flip(permission: Permission) {
    const has = person.permissions.includes(permission);
    setBusy(true);
    const { status } = await changePermissions(person.id, has ? person.permissions.filter((entry) => entry !== permission) : [...person.permissions, permission]);

    if (status === 204) {
      await onChanged();
    }

    setBusy(false);
  }

  return (
    <section className="border-b border-line px-5 py-4">
      <h3 className="mb-1.5 text-sm font-semibold">{t("permissions.title")}</h3>
      <ul>
        {permissions.map((permission) => {
          const on = person.admin || person.permissions.includes(permission);

          return (
            <li key={permission} className="flex items-center gap-3.5 py-2">
              <Tile className={cn("transition-colors duration-200", on ? "bg-raised text-ink" : "bg-surface text-faint")}>
                <Icon name={permissionIcons[permission]} />
              </Tile>
              <span className="min-w-0 flex-1 text-sm leading-snug">
                <b className="block font-medium">{t(`permissions.${permission}.title`)}</b>
                <span className="block text-[13px] text-soft">{t(`permissions.${permission}.text`)}</span>
              </span>
              <Switch label={t(`permissions.${permission}.title`)} on={on} disabled={busy || !me.admin || !person.managed} onChange={() => flip(permission)} />
            </li>
          );
        })}
      </ul>
      {me.admin && (
        <div className="mt-2">
          <button type="button" aria-expanded={asking} onClick={() => setAsking(!asking)} className="flex h-9 items-center gap-2 text-[13px] text-soft transition-colors duration-150 hover:text-ink">
            <Icon name="terminal" className="size-4" />
            {t(person.admin ? "permissions.removeAdmin" : "permissions.makeAdmin")}
          </button>
          {asking && (
            <div className="mt-1 mb-1.5 grid animate-rise grid-cols-[minmax(0,1fr)] gap-2">
              <p className="text-[13px] text-soft">{t("permissions.terminal")}</p>
              <CopyLine text={adminCommand(person)} />
            </div>
          )}
        </div>
      )}
    </section>
  );
}
