"use client";

import { useState } from "react";
import { Gate } from "@/components/gate/Gate";
import { Button } from "@/components/ui/Button";
import { CodeInput } from "@/components/ui/CodeInput";
import { t } from "@/i18n/t";
import { sendCode } from "@/lib/session";
import type { Step } from "@/lib/types";

type CodeGateProps = { step: Step; place?: string; onDone: () => void; onExpired: () => void };

const codeSize = 6;

export function CodeGate({ step, place, onDone, onExpired }: CodeGateProps) {
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [scanned, setScanned] = useState(!step.secret);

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

  if (!scanned) {
    return (
      <Gate
        place={place}
        title={t("code.protect")}
        text={t("code.protectText")}
        onSubmit={() => setScanned(true)}
        footer={
          <Button type="submit" tone="strong" size="large" className="flex-1">
            {t("common.continue")}
          </Button>
        }
      >
        <img src={step.picture} alt={t("code.picture")} width={184} height={184} className="mx-auto rounded-2xl bg-paper [image-rendering:pixelated]" />
        <code className="text-center font-mono text-[13px] break-all">{step.secret}</code>
      </Gate>
    );
  }

  return (
    <Gate
      place={place}
      title={t("code.title")}
      text={t("code.text")}
      onSubmit={submit}
      footer={
        <>
          {step.secret && (
            <Button size="large" onClick={() => setScanned(false)}>
              {t("common.back")}
            </Button>
          )}
          <Button type="submit" tone="strong" size="large" className="flex-1" disabled={busy || code.length !== codeSize}>
            {t("common.continue")}
          </Button>
        </>
      }
    >
      <CodeInput numeric label={t("code.label")} value={code} length={codeSize} onChange={setCode} />
    </Gate>
  );
}
