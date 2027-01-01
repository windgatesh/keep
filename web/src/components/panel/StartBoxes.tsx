import Link from "next/link";
import { Network } from "@/components/panel/Network";
import { Box } from "@/components/ui/Box";
import { CopyLine } from "@/components/ui/CopyLine";
import { Icon, type IconName } from "@/components/ui/Icon";
import { Logo } from "@/components/ui/Logo";
import { Steps } from "@/components/ui/Steps";
import { SystemIcon } from "@/components/ui/SystemIcon";
import { Tile } from "@/components/ui/Tile";
import { t } from "@/i18n/t";
import { cn } from "@/lib/cn";
import { may } from "@/lib/permissions";
import type { Me, ServerState } from "@/lib/types";

type Task = { id: string; href: string; icon: IconName; done: boolean; shown: boolean };
type StartBoxesProps = { state: ServerState; me: Me; people: number };

const systems = ["Windows", "macOS", "Linux", "Android"];

export function StartBoxes({ state, me, people }: StartBoxesProps) {
  const business = state.mode === "business";

  const tasks: Task[] = [
    { id: "people", href: "/people", icon: "invited", done: people > 1, shown: state.accounts && may(me, "people") },
    { id: "sso", href: "/sign-in", icon: "key", done: state.providers.length > 0, shown: may(me, "sign-in") },
    { id: "secure", href: "/sign-in", icon: "shield", done: state.twoStep, shown: state.accounts && may(me, "sign-in") },
    { id: "logo", href: "/settings", icon: "picture", done: state.logo !== "", shown: business && me.admin },
  ];

  return (
    <div className="stagger grid grid-cols-[minmax(0,1fr)] gap-4">
      <Box className="gap-8 overflow-hidden md:p-10! lg:flex-row! lg:items-center lg:justify-between">
        <div className="w-full max-w-[460px]">
          <h2 className="max-w-[9em] text-[40px] leading-[1.05] font-semibold tracking-[-0.04em] text-balance">{t("start.title")}</h2>
          <div className="my-7">
            <Steps steps={[t("settings.steps.open"), t("settings.steps.profile"), t("settings.steps.enter")]} />
          </div>
          <CopyLine text={state.address} strong />
        </div>
        <Network waiting hub={<Logo className="w-14" />} nodes={systems.map((system) => ({ id: system, icon: <SystemIcon system={system} className="size-5" />, text: system }))} />
      </Box>
      <div className="stagger grid gap-4 sm:grid-cols-2 lg:auto-cols-fr lg:grid-flow-col lg:grid-cols-none">
        {tasks
          .filter((task) => task.shown)
          .map((task) => (
            <Link key={task.id} href={task.href} className="group flex flex-col gap-7 rounded-2xl border border-line bg-pane p-5 transition-colors duration-150 hover:bg-surface">
              <span className="flex items-start justify-between">
                <Tile>
                  <Icon name={task.icon} />
                </Tile>
                <span className={cn("grid size-6 place-items-center rounded-full", task.done ? "bg-fill text-fill-ink" : "text-faint transition-[translate] duration-200 group-hover:translate-x-0.5")}>
                  <Icon name={task.done ? "check" : "next"} className="size-3.5" />
                </span>
              </span>
              <b className={cn("text-sm font-medium", task.done && "text-soft")}>{t(`start.${task.id}`)}</b>
            </Link>
          ))}
      </div>
    </div>
  );
}
