"use client";

import { useState } from "react";
import { Button } from "@/components/ui/Button";

type SureButtonProps = { label: string; question: string; onConfirm: () => Promise<void> };

export function SureButton({ label, question, onConfirm }: SureButtonProps) {
  const [asked, setAsked] = useState(false);
  const [busy, setBusy] = useState(false);

  async function press() {
    if (!asked) {
      setAsked(true);
      return;
    }

    setBusy(true);
    await onConfirm();
    setBusy(false);
    setAsked(false);
  }

  return (
    <Button tone="danger" small disabled={busy} onClick={press} onBlur={() => setAsked(false)}>
      {asked ? question : label}
    </Button>
  );
}
