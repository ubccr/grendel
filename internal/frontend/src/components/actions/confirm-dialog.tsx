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
import React from "react";

type confirmProps = {
  trigger: React.ReactElement;
  children: React.ReactNode;
  onConfirm: () => void;
};

export function ConfirmDialog({ trigger, children, onConfirm }: confirmProps) {
  return (
    <Dialog>
      <DialogTrigger render={trigger} />
      <DialogContent className="max-h-dvh overflow-scroll">
        <DialogHeader>
          <DialogTitle>Are you sure?</DialogTitle>
          <DialogDescription render={<div />}>{children}</DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <DialogClose render={<Button variant="destructive" onClick={onConfirm} />}>
            Confirm
          </DialogClose>
          <DialogClose render={<Button />}>Cancel</DialogClose>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
