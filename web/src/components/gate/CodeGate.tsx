"use client";

import { useState } from "react";
import { Gate } from "@/components/gate/Gate";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/Field";
import { t } from "@/i18n/t";
import { sendCode } from "@/lib/session";
import type { Step } from "@/lib/types";

type CodeGateProps = { place: string; step: Step; onDone: () => void; onExpired: () => void };

const codeSize = 6;

export function CodeGate({ place, step, onDone, onExpired }: CodeGateProps) {
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const enrolls = Boolean(step.secret);

  async function submit() {
    setBusy(true);
    const { status } = await sendCode(step.ticket, code);
    setBusy(false);

    if (status === 204) {
      onDone();
      return;
    }

    setCode("");

    if (status === 410) {
      onExpired();
    }
  }

  return (
    <Gate
      place={place}
      title={t(enrolls ? "code.protect" : "code.title")}
      text={t(enrolls ? "code.protectText" : "code.text")}
      onSubmit={submit}
      footer={
        <Button type="submit" tone="strong" disabled={busy || code.length !== codeSize}>
          {t("common.continue")}
        </Button>
      }
    >
      {enrolls && (
        <>
          <img src={step.picture} alt={t("code.picture")} width={184} height={184} className="rounded-[20px] bg-paper [image-rendering:pixelated]" />
          <code className="font-mono text-[13px] break-all text-soft">{step.secret}</code>
        </>
      )}
      <Input large autoFocus inputMode="numeric" autoComplete="one-time-code" placeholder="000000" aria-label={t("code.label")} value={code} onChange={(event) => setCode(event.target.value.replace(/\D/g, "").slice(0, codeSize))} />
    </Gate>
  );
}
