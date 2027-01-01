import { t } from "@/i18n/t";
import { toast } from "@/lib/toast";

export function linkError(): string {
  return new URLSearchParams(window.location.search).get("error") ?? "";
}

export function toastLinkError() {
  const problem = linkError();

  if (!problem) {
    return;
  }

  toast(t(problem === "access_denied" ? "error.denied" : "error.provider"));
  window.history.replaceState(null, "", window.location.pathname);
}
