"use client";

import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { CopyLine } from "@/components/ui/CopyLine";
import { Input } from "@/components/ui/Field";
import { Switch } from "@/components/ui/Switch";
import { t } from "@/i18n/t";
import { invite } from "@/lib/people";
import { looksLikeEmail } from "@/lib/rules";

export function InviteForm({ owner, onInvited }: { owner: boolean; onInvited: () => Promise<void> }) {
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [admin, setAdmin] = useState(false);
  const [link, setLink] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(event: React.FormEvent) {
    event.preventDefault();
    setBusy(true);
    const { status, data } = await invite(name, email, admin ? "admin" : "member");
    setBusy(false);

    if (status === 201 && data) {
      setLink(data.link);
      await onInvited();
    }
  }

  if (link) {
    return (
      <>
        <p className="text-sm text-soft">{t("people.send", { name })}</p>
        <CopyLine text={link} strong />
      </>
    );
  }

  return (
    <form onSubmit={submit} className="flex flex-wrap items-center gap-2">
      <Input autoFocus maxLength={64} placeholder={t("common.name")} aria-label={t("common.name")} value={name} onChange={(event) => setName(event.target.value)} className="flex-[1_1_160px]" />
      <Input type="email" placeholder={t("common.email")} aria-label={t("common.email")} value={email} onChange={(event) => setEmail(event.target.value)} className="flex-[1_1_180px]" />
      {owner && (
        <span className="flex h-11 items-center gap-2.5 px-2 text-sm text-soft">
          {t("people.admin")}
          <Switch label={t("people.admin")} on={admin} onChange={() => setAdmin(!admin)} />
        </span>
      )}
      <Button type="submit" tone="strong" disabled={busy || !name.trim() || !looksLikeEmail(email)}>
        {t("people.create")}
      </Button>
    </form>
  );
}
