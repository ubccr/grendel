import { CopyButton } from "@/components/copy-button";
import { Card } from "@/components/ui/card";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { cn } from "cn";
import { ChevronRight, type LucideIcon } from "lucide-react";
import type { ReactNode } from "react";

export type Tone = "failed" | "access" | "missing";

// the node field's colours, so the tile reads as one of its cells
const tiles: Record<Tone, string> = {
  failed: "bg-(--node-amber)/15 text-(--node-amber) ring-1 ring-(--node-amber)/40",
  access: "bg-(--node-blue)/15 text-(--node-blue) ring-1 ring-(--node-blue)/40",
  missing: "border border-dashed border-muted-foreground/50 text-muted-foreground",
};

type Props = {
  tone: Tone;
  icon: LucideIcon;
  title: string;
  message: ReactNode;
  actions?: ReactNode;
  details?: string;
};

// inside another card, such as a node tab, the framed: classes drop this card's own frame so it doesn't draw a card inside the card
export function PageProblem({ tone, icon: Icon, title, message, actions, details }: Props) {
  return (
    <div className="flex flex-1 items-start justify-center px-2 py-6 sm:items-center sm:pb-[8vh] framed:contents">
      <Card className="w-full max-w-xl gap-0 py-0 framed:max-w-none framed:overflow-visible framed:rounded-none framed:bg-transparent framed:ring-0">
        <div className="grid gap-5 p-6 sm:p-8 framed:p-0">
          <div
            aria-hidden
            className={cn("flex size-10 items-center justify-center rounded-[5px]", tiles[tone])}
          >
            <Icon className="size-5" />
          </div>
          <div className="grid max-w-prose gap-1.5">
            <h2 className="text-xl leading-snug font-semibold text-balance">{title}</h2>
            <div className="text-sm/relaxed text-pretty break-words text-muted-foreground">
              {message}
            </div>
          </div>
          {actions && <div className="flex flex-wrap gap-2">{actions}</div>}
        </div>
        {details && <Details text={details} />}
      </Card>
    </div>
  );
}

function Details({ text }: { text: string }) {
  return (
    <Collapsible className="border-t bg-muted/30 framed:mt-6 framed:max-w-2xl framed:overflow-hidden framed:rounded-lg framed:border">
      <div className="flex items-center pr-3">
        <CollapsibleTrigger className="group flex flex-1 items-center gap-2 px-6 py-3 text-left text-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset sm:px-8 framed:px-3">
          <ChevronRight className="size-4 shrink-0 transition-transform group-data-panel-open:rotate-90 motion-reduce:transition-none" />
          Error details
        </CollapsibleTrigger>
        <CopyButton text={text} label="Copy error details" />
      </div>
      <CollapsibleContent>
        <pre className="max-h-80 overflow-auto border-t px-6 py-3 font-mono text-xs/relaxed whitespace-pre-wrap text-muted-foreground sm:px-8 framed:px-3">
          {text}
        </pre>
      </CollapsibleContent>
    </Collapsible>
  );
}
