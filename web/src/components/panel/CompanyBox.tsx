"use client";

import { useRef, useState } from "react";
import { Box } from "@/components/ui/Box";
import { Button } from "@/components/ui/Button";
import { CompanyMark } from "@/components/ui/CompanyMark";
import { Input } from "@/components/ui/Field";
import { Icon } from "@/components/ui/Icon";
import { t } from "@/i18n/t";
import { removeLogo, renameOrganization, uploadLogo } from "@/lib/settings";
import { toast } from "@/lib/toast";
import type { ServerState } from "@/lib/types";

type CompanyBoxProps = { state: ServerState; editable: boolean; className?: string; onChanged: () => Promise<void> };

export function CompanyBox({ state, editable, className, onChanged }: CompanyBoxProps) {
  const picker = useRef<HTMLInputElement>(null);
  const [typed, setTyped] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const name = typed ?? state.organization;

  async function apply(change: () => Promise<{ status: number }>) {
    setBusy(true);
    const { status } = await change();

    if (status === 204) {
      await onChanged();
      toast(t("settings.saved"));
    }

    setBusy(false);

    return status === 204;
  }

  async function rename(event: React.FormEvent) {
    event.preventDefault();

    if (await apply(() => renameOrganization(name))) {
      setTyped(null);
    }
  }

  async function pick(event: React.ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    event.target.value = "";

    if (file) {
      await apply(() => uploadLogo(file));
    }
  }

  return (
    <Box title={t("settings.company")} className={className}>
      <div className="flex items-center gap-5">
        <CompanyMark logo={state.logo} organization={state.organization} size="large" />
        {!editable && <p className="min-w-0 truncate text-lg font-semibold">{state.organization}</p>}
        {editable && (
          <div className="flex flex-wrap gap-2">
            <input ref={picker} type="file" accept="image/png,image/jpeg,image/webp" aria-label={t("settings.logo")} onChange={pick} className="hidden" />
            <Button disabled={busy} onClick={() => picker.current?.click()}>
              <Icon name="picture" className="size-4" />
              {t(state.logo ? "settings.change" : "settings.upload")}
            </Button>
            {state.logo && (
              <Button tone="danger" disabled={busy} onClick={() => apply(removeLogo)}>
                {t("settings.removeLogo")}
              </Button>
            )}
          </div>
        )}
      </div>
      {editable && !state.managed && (
        <form onSubmit={rename} className="mt-auto flex gap-2 pt-5">
          <Input maxLength={64} aria-label={t("settings.company")} value={name} onChange={(event) => setTyped(event.target.value)} />
          <Button type="submit" tone="strong" size="large" disabled={busy || !name.trim() || name === state.organization}>
            {t("common.save")}
          </Button>
        </form>
      )}
    </Box>
  );
}
