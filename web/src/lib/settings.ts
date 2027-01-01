import { api } from "@/lib/api";

export function renameOrganization(name: string) {
  return api("PUT", "/organization", { name });
}

export function changeTwoStep(on: boolean) {
  return api("PUT", "/two-step", { on });
}

const logoSide = 256;

async function shrink(file: File): Promise<Blob | null> {
  const picture = await createImageBitmap(file);
  const scale = Math.min(1, logoSide / Math.max(picture.width, picture.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.round(picture.width * scale));
  canvas.height = Math.max(1, Math.round(picture.height * scale));
  canvas.getContext("2d")?.drawImage(picture, 0, 0, canvas.width, canvas.height);

  return new Promise((resolve) => canvas.toBlob(resolve, "image/png"));
}

export async function uploadLogo(file: File) {
  const picture = await shrink(file).catch(() => null);

  return api("PUT", "/logo", picture ?? new Blob());
}

export function removeLogo() {
  return api("DELETE", "/logo");
}
