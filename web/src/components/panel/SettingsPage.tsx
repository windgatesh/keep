"use client";

import { useEffect, useState } from "react";
import { CompanyBox } from "@/components/panel/CompanyBox";
import { Page } from "@/components/panel/Page";
import { Avatar } from "@/components/ui/Avatar";
import { AdminBadge } from "@/components/ui/Badge";
import { Box } from "@/components/ui/Box";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { Icon } from "@/components/ui/Icon";
import { Logo } from "@/components/ui/Logo";
import { Steps } from "@/components/ui/Steps";
import { formatNumber } from "@/i18n/format";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { getPeople } from "@/lib/people";
import { useServer } from "@/lib/server-state";
import { signOut } from "@/lib/session";
import type { Person } from "@/lib/types";

const steps = ["open", "profile", "enter"];

export function SettingsPage() {
  const { state, refresh } = useServer();
  const [people, setPeople] = useState<Person[]>([]);

  useEffect(() => {
    async function load() {
      const { data } = await getPeople();
      setPeople(data?.people.filter((person) => !person.invited) ?? []);
    }

    void load();
  }, []);

  if (!state?.me) {
    return null;
  }

  const { address, mode, version, me } = state;

  async function leave() {
    await signOut();
    await refresh();
  }

  const facts = [
    { icon: "shield" as const, label: t("settings.mode"), value: t(`settings.modes.${mode || "personal"}`) },
    { icon: "info" as const, label: t("settings.version"), value: version },
    { icon: "people" as const, label: t("settings.people"), value: formatNumber(people.length) },
    { icon: "device" as const, label: t("settings.devices"), value: formatNumber(people.reduce((total, person) => total + person.devices.length, 0)) },
  ];

  return (
    <Page title={t("settings.title")}>
      <div className="stagger grid grid-cols-[minmax(0,1fr)] gap-4 lg:grid-cols-12">
        <Box className="justify-between gap-8 md:p-8! lg:col-span-8">
          <div className="flex items-start justify-between gap-6">
            <h2 className="max-w-[6em] text-[34px] leading-[1.08] font-semibold tracking-[-0.04em] text-balance">{t("settings.connect")}</h2>
            <span className="grid size-16 flex-none place-items-center rounded-[20px] bg-fill text-fill-ink">
              <Logo className="w-9" />
            </span>
          </div>
          <Steps steps={steps.map((step) => t(`settings.steps.${step}`))} />
          <CopyLine text={address} strong />
        </Box>
        <Box className="items-center justify-center py-8! text-center lg:col-span-4">
          <Avatar name={me.name} size="large" />
          <h2 className="mt-4 max-w-full truncate text-[22px] leading-tight font-semibold tracking-[-0.03em]">{me.name}</h2>
          <p className="mt-1 max-w-full truncate text-sm text-soft">{me.email}</p>
          {me.admin && <AdminBadge className="mt-3" />}
          <Button className="mt-7 w-full" onClick={leave}>
            <Icon name="leave" className="size-4" />
            {t("common.signOut")}
          </Button>
        </Box>
        {mode === "business" && <CompanyBox state={state} editable={me.admin} className="lg:col-span-6" onChanged={refresh} />}
        <Box title={t("settings.server")} className={cn(mode === "business" ? "lg:col-span-6" : "lg:col-span-12")}>
          <dl className={cn("grid grid-cols-2 gap-2 text-sm", mode !== "business" && "md:grid-cols-4")}>
            {facts.map((fact) => (
              <div key={fact.label} className="flex min-w-0 items-center gap-3 rounded-xl bg-surface px-3.5 py-3">
                <Icon name={fact.icon} className="size-5 text-soft" />
                <div className="flex min-w-0 flex-col-reverse">
                  <dt className="truncate text-xs text-soft">{fact.label}</dt>
                  <dd className="truncate font-semibold">{fact.value}</dd>
                </div>
              </div>
            ))}
          </dl>
        </Box>
      </div>
    </Page>
  );
}
