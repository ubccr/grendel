import { patchV1NodesImage, patchV1NodesProvision, patchV1NodesTagsAction } from "@/client";
import { getV1ImagesOptions, getV1NodesFindOptions } from "@/client/@tanstack/react-query.gen";
import { ClearableSelect } from "@/components/clearable-select";
import { TagCombobox } from "@/components/tag-combobox";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Label } from "@/components/ui/label";
import { Skeleton } from "@/components/ui/skeleton";
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { cn } from "@/lib/utils";
import { useMutation, useQuery } from "@tanstack/react-query";
import { LoaderCircle, RotateCcw, X } from "lucide-react";
import { useId, useMemo, useState, type ReactElement } from "react";
import { toast } from "sonner";

// unset clears the image so the node boots the default one; a field left empty is not changed
const unset = "__unset__";

function EditForm({ nodes, count, onDone }: { nodes: string; count: number; onDone: () => void }) {
  const id = useId();
  const [provision, setProvision] = useState<string | null>(null);
  const [image, setImage] = useState<string | null>(null);
  const [added, setAdded] = useState<string[]>([]);
  const [removed, setRemoved] = useState<Set<string>>(new Set());

  const images = useQuery(getV1ImagesOptions());
  const hosts = useQuery(getV1NodesFindOptions({ query: { nodeset: nodes } }));
  const current = useMemo(
    () => [...new Set((hosts.data ?? []).flatMap((h) => h.tags ?? []))].sort(),
    [hosts.data],
  );

  const toggleRemoved = (tag: string) =>
    setRemoved((prev) => {
      const next = new Set(prev);
      if (!next.delete(tag)) next.add(tag);
      return next;
    });

  const value = (v: string) => (v === unset ? "" : v);
  const changed = provision !== null || image !== null || added.length > 0 || removed.size > 0;

  const save = useMutation({
    mutationFn: async () => {
      const query = { nodeset: nodes };
      if (provision !== null)
        await patchV1NodesProvision({
          query,
          body: { provision: provision === "on" },
          throwOnError: true,
        });
      if (image !== null)
        await patchV1NodesImage({ query, body: { image: value(image) }, throwOnError: true });
      if (added.length > 0)
        await patchV1NodesTagsAction({
          path: { action: "add" },
          query,
          body: { tags: added.join(",") },
          throwOnError: true,
        });
      if (removed.size > 0)
        await patchV1NodesTagsAction({
          path: { action: "remove" },
          query,
          body: { tags: [...removed].join(",") },
          throwOnError: true,
        });
    },
    onSuccess: () => {
      toast.success(`Saved ${count} node${count === 1 ? "" : "s"}`);
      onDone();
    },
  });

  return (
    <>
      <div className="grid gap-5">
        <div className="grid gap-2">
          <Label id={`${id}-provision`}>Provision</Label>
          {/* pressing the pressed option again lets go of it, leaving provision unchanged */}
          <ToggleGroup
            variant="outline"
            spacing={0}
            aria-labelledby={`${id}-provision`}
            value={provision ? [provision] : []}
            onValueChange={(v) => setProvision(v[0] ?? null)}
          >
            <ToggleGroupItem
              value="on"
              className="gap-2 px-4 aria-pressed:bg-emerald-500/15 aria-pressed:text-emerald-700 dark:aria-pressed:text-emerald-300"
            >
              <span className="size-2 rounded-full bg-emerald-500" />
              On
            </ToggleGroupItem>
            <ToggleGroupItem value="off" className="gap-2 px-4 aria-pressed:bg-foreground/10">
              <span className="size-2 rounded-full bg-muted-foreground/60" />
              Off
            </ToggleGroupItem>
          </ToggleGroup>
        </div>

        <div className="grid gap-2">
          <Label htmlFor={`${id}-image`}>Boot image</Label>
          <ClearableSelect
            id={`${id}-image`}
            value={image}
            onChange={setImage}
            lead={{ value: unset, label: "Default image" }}
            options={(images.data ?? []).flatMap((i) =>
              i.name ? [{ value: i.name, label: i.name }] : [],
            )}
          />
        </div>

        <div className="grid gap-2">
          <Label htmlFor={`${id}-tags`}>Tags</Label>
          {hosts.isPending ? (
            <Skeleton className="h-7 w-48" />
          ) : (
            current.length > 0 && (
              <ul className="flex flex-wrap gap-1.5">
                {current.map((tag) => {
                  const gone = removed.has(tag);
                  return (
                    <li
                      key={tag}
                      className={cn(
                        "flex h-7 items-center gap-1 rounded-md border border-transparent bg-muted pr-0.5 pl-2.5 text-sm",
                        gone &&
                          "border-destructive/40 bg-destructive/10 text-destructive line-through",
                      )}
                    >
                      {tag}
                      <Button
                        variant="ghost"
                        size="icon-xs"
                        aria-label={gone ? `Keep ${tag}` : `Remove ${tag}`}
                        onClick={() => toggleRemoved(tag)}
                      >
                        {gone ? <RotateCcw /> : <X />}
                      </Button>
                    </li>
                  );
                })}
              </ul>
            )
          )}
          <TagCombobox
            id={`${id}-tags`}
            value={added}
            onValueChange={setAdded}
            placeholder="Add a tag"
          />
        </div>
      </div>
      <DialogFooter>
        <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
        <Button disabled={!changed || save.isPending} onClick={() => save.mutate()}>
          {save.isPending && <LoaderCircle className="animate-spin" />}
          Save {count} node{count === 1 ? "" : "s"}
        </Button>
      </DialogFooter>
    </>
  );
}

export default function NodesEditDialog({
  nodes,
  count,
  trigger,
}: {
  nodes: string;
  count: number;
  trigger: ReactElement;
}) {
  const [open, setOpen] = useState(false);
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={trigger} />
      <DialogContent className="max-h-[calc(100dvh-2rem)] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>
            Edit {count} node{count === 1 ? "" : "s"}
          </DialogTitle>
          <DialogDescription className="font-mono break-all">{nodes}</DialogDescription>
        </DialogHeader>
        <EditForm nodes={nodes} count={count} onDone={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
