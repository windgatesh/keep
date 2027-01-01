import { t } from "@/i18n/t";
import { clearToast, toast } from "@/lib/toast";

export type Answer<T> = { status: number; ok: boolean; data: (T & { error?: string }) | null };

function sentence(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

function packed(body: unknown): BodyInit | undefined {
  if (body === undefined || body instanceof Blob) {
    return body;
  }

  return JSON.stringify(body);
}

async function parse<T>(response: Response): Promise<Answer<T>["data"]> {
  const text = await response.text();

  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

export async function api<T = unknown>(method: string, path: string, body?: unknown, quiet = method === "GET"): Promise<Answer<T>> {
  if (method !== "GET") {
    clearToast();
  }

  try {
    const response = await fetch(`/api${path}`, { method, body: packed(body), cache: "no-store" });
    const data = await parse<T>(response);

    if (!response.ok && !quiet) {
      toast(sentence(data?.error ?? t("error.generic")));
    }

    return { status: response.status, ok: response.ok, data };
  } catch {
    toast(t("error.offline"));
    return { status: 0, ok: false, data: null };
  }
}
