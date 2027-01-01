import { api } from "@/lib/api";

export function renameOrganization(name: string) {
  return api("PUT", "/organization", { name });
}

export function changeTwoStep(on: boolean) {
  return api("PUT", "/two-step", { on });
}
