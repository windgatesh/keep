import Link from "next/link";
import { Gate } from "@/components/gate/Gate";
import { buttonStyle } from "@/components/ui/Button";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";

export default function NotFound() {
  return (
    <Gate
      title={t("missing.title")}
      footer={
        <Link href="/" className={cn(buttonStyle("strong", "large"), "flex-1")}>
          {t("missing.open")}
        </Link>
      }
    />
  );
}
