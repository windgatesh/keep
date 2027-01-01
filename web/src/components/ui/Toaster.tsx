"use client";

import { useSyncExternalStore } from "react";
import { currentToast, subscribeToast } from "@/lib/toast";

export function Toaster() {
  const text = useSyncExternalStore(subscribeToast, currentToast, () => "");

  return (
    <div role="status" className="pointer-events-none fixed inset-x-4 bottom-24 z-30 lg:bottom-8 flex justify-center">
      {text && <p className="animate-rise rounded-xl bg-fill px-[18px] py-2.5 text-sm font-medium text-fill-ink">{text}</p>}
    </div>
  );
}
