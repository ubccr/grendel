import { expandOrEmpty, parseNodeSet } from "@/lib/nodeset";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "./ui/tabs";
import { ScrollArea } from "./ui/scroll-area";
import { useState } from "react";
import { CopyButton } from "./copy-button";
import clsx from "clsx";

export default function NodesetView({ nodes, size = "md" }: { nodes: string; size?: "md" | "sm" }) {
  const nodeset = parseNodeSet(nodes);
  const [tab, setTab] = useState("nodeset");
  const list = expandOrEmpty(nodes).join(",") || nodes;

  return (
    <Tabs value={tab} onValueChange={setTab} className="mt-2">
      <div className="flex justify-between">
        <TabsList>
          <TabsTrigger value="nodeset">Nodeset</TabsTrigger>
          <TabsTrigger value="nodes">Nodes</TabsTrigger>
        </TabsList>
        <CopyButton
          text={tab === "nodeset" ? nodeset.toString() : list}
          label="Copy"
          variant="outline"
          size="icon"
        />
      </div>
      <ScrollArea
        className={clsx(
          "m-2 overflow-scroll text-sm text-muted-foreground",
          {
            "max-h-28": size === "sm",
          },
          {
            "max-h-56": size === "md",
          },
        )}
      >
        <TabsContent value="nodeset">{nodeset.toString()}</TabsContent>
        <TabsContent value="nodes">{list}</TabsContent>
      </ScrollArea>
    </Tabs>
  );
}
