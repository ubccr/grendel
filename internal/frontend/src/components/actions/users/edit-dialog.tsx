import { patchV1UsersUsernamesEnable, patchV1UsersUsernamesRole } from "@/client";
import { getV1RolesOptions } from "@/client/@tanstack/react-query.gen";
import { ClearableSelect } from "@/components/clearable-select";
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
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group";
import { useMutation, useQuery } from "@tanstack/react-query";
import { LoaderCircle } from "lucide-react";
import { useId, useState, type ReactElement } from "react";
import { toast } from "sonner";

function EditForm({ users, onDone }: { users: string[]; onDone: () => void }) {
  const id = useId();
  const [role, setRole] = useState<string | null>(null);
  const [access, setAccess] = useState<string | null>(null);
  const roles = useQuery(getV1RolesOptions());
  const noun = `${users.length} user${users.length === 1 ? "" : "s"}`;

  const save = useMutation({
    mutationFn: async () => {
      const path = { usernames: users.join(",") };
      if (role !== null)
        await patchV1UsersUsernamesRole({ path, body: { role }, throwOnError: true });
      if (access !== null)
        await patchV1UsersUsernamesEnable({
          path,
          body: { enabled: access === "enabled" },
          throwOnError: true,
        });
    },
    onSuccess: () => {
      toast.success(`Saved ${noun}`);
      onDone();
    },
  });

  return (
    <>
      <div className="grid gap-5">
        <div className="grid gap-2">
          <Label htmlFor={`${id}-role`}>Role</Label>
          <ClearableSelect
            id={`${id}-role`}
            value={role}
            onChange={setRole}
            disabled={roles.isPending}
            options={(roles.data?.roles ?? []).flatMap((r) =>
              r.name ? [{ value: r.name, label: r.name }] : [],
            )}
          />
        </div>
        <div className="grid gap-2">
          <Label id={`${id}-access`}>Account access</Label>
          {/* pressing the pressed option again lets go of it, leaving access unchanged */}
          <ToggleGroup
            variant="outline"
            spacing={0}
            aria-labelledby={`${id}-access`}
            value={access ? [access] : []}
            onValueChange={(v) => setAccess(v[0] ?? null)}
          >
            <ToggleGroupItem
              value="enabled"
              className="gap-2 px-4 aria-pressed:bg-emerald-500/15 aria-pressed:text-emerald-700 dark:aria-pressed:text-emerald-300"
            >
              <span className="size-2 rounded-full bg-emerald-500" />
              Enabled
            </ToggleGroupItem>
            <ToggleGroupItem value="disabled" className="gap-2 px-4 aria-pressed:bg-foreground/10">
              <span className="size-2 rounded-full bg-muted-foreground/60" />
              Disabled
            </ToggleGroupItem>
          </ToggleGroup>
          <p className="text-sm text-muted-foreground">
            A disabled account keeps its role and password, but can't sign in.
          </p>
        </div>
      </div>
      <DialogFooter>
        <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
        <Button
          disabled={(role === null && access === null) || save.isPending}
          onClick={() => save.mutate()}
        >
          {save.isPending && <LoaderCircle className="animate-spin" />}
          Save {noun}
        </Button>
      </DialogFooter>
    </>
  );
}

export default function UsersEditDialog({
  users,
  trigger,
}: {
  users: string[];
  trigger: ReactElement;
}) {
  const [open, setOpen] = useState(false);
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={trigger} />
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            Edit {users.length} user{users.length === 1 ? "" : "s"}
          </DialogTitle>
          <DialogDescription className="break-all">{users.join(", ")}</DialogDescription>
        </DialogHeader>
        <EditForm users={users} onDone={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}
