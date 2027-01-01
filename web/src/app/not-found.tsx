import Link from "next/link";
import { Gate } from "@/components/gate/Gate";
import { buttonStyle } from "@/components/ui/Button";
import { t } from "@/i18n/t";

export default function NotFound() {
  return (
    <Gate
      place={t("brand")}
      title={t("missing.title")}
      footer={
        <Link href="/" className={buttonStyle("strong")}>
          {t("missing.open")}
        </Link>
      }
    />
  );
}
