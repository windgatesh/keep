"use client";

import { Logo } from "@/components/ui/Logo";

type GateProps = { place: string; title: string; text?: string; footer: React.ReactNode; children?: React.ReactNode; onSubmit?: () => void };

export function Gate({ place, title, text, footer, children, onSubmit }: GateProps) {
  function submit(event: React.FormEvent) {
    event.preventDefault();
    onSubmit?.();
  }

  return (
    <div className="flex min-h-dvh flex-col p-[18px] md:p-[26px]">
      <div className="flex items-center gap-[13px] text-base font-semibold">
        <Logo />
        {place}
      </div>
      <main className="mx-auto mt-[clamp(24px,15vh,150px)] w-full max-w-[420px] pb-28">
        <form key={title} onSubmit={submit} className="animate-rise">
          <h1 className="text-[28px] leading-[1.15] font-semibold tracking-[-0.03em] md:text-[34px]">{title}</h1>
          {text && <p className="mt-[3px] text-base text-soft">{text}</p>}
          <div className="my-7 grid grid-cols-[minmax(0,1fr)] gap-3.5">{children}</div>
          <div className="flex items-center gap-2">{footer}</div>
        </form>
      </main>
    </div>
  );
}
