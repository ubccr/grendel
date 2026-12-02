import {
  postV1BmcConfigureAutoMutation,
  postV1BmcConfigureImportMutation,
  postV1BmcIndicatorMutation,
  postV1BmcJobsClearMutation,
  postV1BmcPowerMutation,
  postV1BmcSelClearMutation,
} from "@/client/@tanstack/react-query.gen";
import { MutationButton } from "@/components/actions/mutation-button";
import { CopyButton } from "@/components/copy-button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import type { UseMutationOptions } from "@tanstack/react-query";
import {
  Lightbulb,
  LightbulbOff,
  ListX,
  Power,
  PowerOff,
  RefreshCcwDot,
  RotateCcw,
  ScrollText,
  TimerReset,
  type LucideIcon,
} from "lucide-react";
import { useId, useState, type ReactElement, type ReactNode } from "react";

const bootOptions = {
  None: "Normal boot",
  Pxe: "PXE",
  BiosSetup: "BIOS setup",
  Utilities: "Utilities",
  Diags: "Diagnostics",
  Usb: "USB",
  Hdd: "HDD",
};

const shutdownTypes = { NoReboot: "No reboot", Graceful: "Graceful", Forced: "Forced" };

function plural(count: number, noun = "node") {
  return `${count} ${noun}${count === 1 ? "" : "s"}`;
}

// A tile that asks before it runs takes the caution outline, so the ones that run on click stand apart
function Tile<TData, TError, TVariables>({
  label,
  ...rest
}: {
  icon: LucideIcon;
  label: string;
  mutation: UseMutationOptions<TData, TError, TVariables>;
  variables: TVariables;
  confirm?: ReactNode;
}) {
  return (
    <MutationButton
      {...rest}
      variant={rest.confirm ? "caution" : "outline"}
      className="h-16 flex-col gap-1.5 text-xs whitespace-normal [&_svg]:text-muted-foreground"
    >
      {label}
    </MutationButton>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="grid gap-2">
      <h3 className="text-sm font-medium text-muted-foreground">{title}</h3>
      {children}
    </section>
  );
}

function PowerSection({ nodes, count }: { nodes: string; count: number }) {
  const id = useId();
  const [boot, setBoot] = useState("None");
  const power = (action: string, label: string, icon: LucideIcon) => (
    <Tile
      key={action}
      icon={icon}
      label={label}
      mutation={{ ...postV1BmcPowerMutation(), meta: { bmc: label } }}
      variables={{
        query: { nodeset: nodes },
        body: { target: "host", action, boot_override: boot === "None" ? "" : boot },
      }}
      confirm={`${label} ${plural(count)}${boot === "None" ? "" : `, then boot once from ${bootOptions[boot as keyof typeof bootOptions]}`}.`}
    />
  );

  return (
    <Section title="Power">
      <div className="grid gap-3 rounded-xl border bg-card p-3">
        <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
          {power("On", "Power on", Power)}
          {power("ForceOff", "Power off", PowerOff)}
          {power("ForceRestart", "Power cycle", RotateCcw)}
          {power("GracefulRestart", "Graceful restart", TimerReset)}
        </div>
        <div className="flex items-center gap-2">
          <Label htmlFor={id} className="font-normal text-muted-foreground">
            Then boot once from
          </Label>
          <Select value={boot} onValueChange={(v) => setBoot(v ?? "None")} items={bootOptions}>
            <SelectTrigger id={id} size="sm">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {Object.entries(bootOptions).map(([value, label]) => (
                <SelectItem key={value} value={value}>
                  {label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>
    </Section>
  );
}

function BmcSection({ nodes, count }: { nodes: string; count: number }) {
  const query = { nodeset: nodes };
  return (
    <Section title="BMC">
      <div className="grid grid-cols-2 gap-2 rounded-xl border bg-card p-3 sm:grid-cols-5">
        {/* off is its own button, so every node can be set off in one go whatever state each is in */}
        <div className="col-span-2 grid grid-cols-2 *:rounded-none *:first:rounded-l-lg *:last:rounded-r-lg *:last:border-l-0">
          <Tile
            icon={Lightbulb}
            label="LED on"
            mutation={{ ...postV1BmcIndicatorMutation(), meta: { bmc: "Locate LED on" } }}
            variables={{ query, body: { state: "on" } }}
          />
          <Tile
            icon={LightbulbOff}
            label="LED off"
            mutation={{ ...postV1BmcIndicatorMutation(), meta: { bmc: "Locate LED off" } }}
            variables={{ query, body: { state: "off" } }}
          />
        </div>
        <Tile
          icon={RefreshCcwDot}
          label="Reboot BMC"
          mutation={{ ...postV1BmcPowerMutation(), meta: { bmc: "BMC reboot" } }}
          variables={{ query, body: { target: "bmc" } }}
          confirm={`Reboot ${plural(count, "BMC")}. The hosts keep running, but the BMCs are unreachable for a few minutes.`}
        />
        <Tile
          icon={ScrollText}
          label="Clear SEL"
          mutation={{ ...postV1BmcSelClearMutation(), meta: { bmc: "Clear SEL" } }}
          variables={{ query }}
          confirm={`Delete every entry in the system event log on ${plural(count)}.`}
        />
        <Tile
          icon={ListX}
          label="Clear jobs"
          mutation={{ ...postV1BmcJobsClearMutation(), meta: { bmc: "Clear jobs" } }}
          variables={{ query, body: { all: true } }}
          confirm={`Delete every job in the queue on ${plural(count)}.`}
        />
      </div>
    </Section>
  );
}

function DellSection({ nodes, count }: { nodes: string; count: number }) {
  const [file, setFile] = useState("");
  const [shutdown, setShutdown] = useState<keyof typeof shutdownTypes>("NoReboot");

  return (
    <Section title="Dell iDRAC">
      <div className="divide-y rounded-xl border bg-card">
        <div className="grid gap-2 p-3 sm:grid-cols-[10rem_1fr] sm:items-center">
          <span className="text-sm font-medium">Import system config</span>
          <div className="flex flex-wrap gap-2">
            <Input
              aria-label="Template file"
              placeholder="idrac-config.json"
              value={file}
              onChange={(e) => setFile(e.target.value)}
              className="min-w-40 flex-1"
            />
            <Select
              value={shutdown}
              onValueChange={(v) => v && setShutdown(v as keyof typeof shutdownTypes)}
              items={shutdownTypes}
            >
              <SelectTrigger aria-label="Shutdown">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {Object.entries(shutdownTypes).map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <MutationButton
              variant="caution"
              disabled={!file}
              mutation={{ ...postV1BmcConfigureImportMutation(), meta: { bmc: "Import config" } }}
              variables={{ query: { nodeset: nodes }, body: { file, shutdown_type: shutdown } }}
              confirm={`Import ${file} on ${plural(count)}, with a ${shutdownTypes[shutdown].toLowerCase()} shutdown.`}
            >
              Import
            </MutationButton>
          </div>
        </div>
        <div className="grid gap-2 p-3 sm:grid-cols-[10rem_1fr_auto] sm:items-center">
          <span className="text-sm font-medium">Auto configure</span>
          <span className="text-sm text-muted-foreground">
            Renews the BMC's DHCP lease and requests a config file from Grendel.
          </span>
          <MutationButton
            variant="caution"
            mutation={{ ...postV1BmcConfigureAutoMutation(), meta: { bmc: "Auto configure" } }}
            variables={{ query: { nodeset: nodes } }}
            confirm={`Renew the DHCP lease on ${plural(count, "BMC")} and request a config file from Grendel.`}
          >
            Configure
          </MutationButton>
        </div>
      </div>
    </Section>
  );
}

export default function NodesActionsSheet({
  nodes,
  count,
  trigger,
}: {
  nodes: string;
  count: number;
  trigger: ReactElement;
}) {
  return (
    <Sheet>
      <SheetTrigger render={trigger} />
      <SheetContent className="w-full overflow-y-auto data-[side=right]:sm:max-w-2xl">
        <SheetHeader>
          <SheetTitle>Actions</SheetTitle>
          <SheetDescription render={<div />} className="flex items-center gap-2">
            <span className="font-mono break-all text-foreground">{nodes}</span>
            <span className="shrink-0">{plural(count)}</span>
            <CopyButton text={nodes} label="Copy nodeset" />
          </SheetDescription>
        </SheetHeader>
        <div className="grid gap-6 px-4 pb-6">
          <PowerSection nodes={nodes} count={count} />
          <BmcSection nodes={nodes} count={count} />
          <DellSection nodes={nodes} count={count} />
        </div>
      </SheetContent>
    </Sheet>
  );
}
