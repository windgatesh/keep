"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { CodeGate } from "@/components/gate/CodeGate";
import { Gate } from "@/components/gate/Gate";
import { Button } from "@/components/ui/Button";
import { Field } from "@/components/ui/Field";
import { t } from "@/i18n/t";
import { acceptLink, openLink, type OpenedLink } from "@/lib/links";
import { minPassword } from "@/lib/rules";
import { placeName, useServer } from "@/lib/server-state";
import type { Step } from "@/lib/types";

export function LinkGate({ kind }: { kind: "invite" | "reset" }) {
  const { state, refresh } = useServer();
  const router = useRouter();
  const [link, setLink] = useState<OpenedLink | "missing" | null>(null);
  const [password, setPassword] = useState("");
  const [step, setStep] = useState<Step | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    async function open() {
      const { status, data } = await openLink(window.location.hash.slice(1));
      setLink(status === 200 && data?.kind === kind ? data : "missing");
    }

    void open();
  }, [kind]);

  async function enter() {
    await refresh();
    router.replace("/");
  }

  async function submit() {
    setBusy(true);
    const { status, data } = await acceptLink(window.location.hash.slice(1), password);
    setBusy(false);

    if (status === 410) {
      setLink("missing");
      return;
    }

    if (status !== 200 || !data) {
      return;
    }

    if (data.ticket) {
      setStep(data);
      return;
    }

    await enter();
  }

  if (!state || !link) {
    return null;
  }

  const place = placeName(state);

  if (link === "missing") {
    return <Gate place={place} title={t("link.missing")} text={t("link.missingText")} footer={null} />;
  }

  if (step) {
    return <CodeGate place={place} step={step} onDone={enter} onExpired={() => router.replace("/login")} />;
  }

  const invited = kind === "invite";

  return (
    <Gate
      place={place}
      title={invited ? t("invite.title", { name: link.name }) : t("reset.title")}
      text={invited ? t("invite.text", { place: state.organization || t("invite.server") }) : t("reset.text")}
      onSubmit={submit}
      footer={
        <Button type="submit" tone="strong" disabled={busy || password.length < minPassword}>
          {t(`${kind}.submit`)}
        </Button>
      }
    >
      <input type="text" name="username" autoComplete="username" value={link.email} readOnly hidden />
      <Field label={t("common.newPassword")} type="password" autoComplete="new-password" autoFocus value={password} onChange={(event) => setPassword(event.target.value)} />
    </Gate>
  );
}
