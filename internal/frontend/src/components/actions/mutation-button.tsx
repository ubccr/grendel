import { ConfirmDialog } from "@/components/actions/confirm-dialog";
import { Button } from "@/components/ui/button";
import { useMutation, type UseMutationOptions } from "@tanstack/react-query";
import { LoaderCircle, Trash2, type LucideIcon } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { toast } from "sonner";

type ButtonLook = Pick<ComponentProps<typeof Button>, "variant" | "size" | "className">;

type Props<TData, TError, TVariables> = {
  mutation: UseMutationOptions<TData, TError, TVariables>;
  variables: TVariables;
  // confirm is what the confirmation says; without it the button runs on click
  confirm?: ReactNode;
  icon?: LucideIcon;
  disabled?: boolean;
  children: ReactNode;
} & ButtonLook;

export function MutationButton<TData, TError, TVariables>({
  mutation,
  variables,
  confirm,
  icon: Icon,
  disabled,
  children,
  ...look
}: Props<TData, TError, TVariables>) {
  const { mutate, isPending } = useMutation(mutation);
  const button = (
    <Button
      {...look}
      disabled={disabled || isPending}
      onClick={confirm ? undefined : () => mutate(variables)}
    >
      {isPending ? <LoaderCircle className="animate-spin" /> : Icon && <Icon />}
      {children}
    </Button>
  );
  if (!confirm) return button;
  return (
    <ConfirmDialog trigger={button} onConfirm={() => mutate(variables)}>
      {confirm}
    </ConfirmDialog>
  );
}

// The outcome is handled in the mutation's own options rather than passed to mutate, since deleting what the page shows can unmount the button before the delete settles, and callbacks passed to mutate are then dropped
export function DeleteButton<TData, TError, TVariables>({
  mutation,
  variables,
  done,
  onDeleted,
  confirm,
  variant,
  size,
}: {
  mutation: UseMutationOptions<TData, TError, TVariables>;
  variables: TVariables;
  done: string;
  onDeleted?: () => void;
  confirm: ReactNode;
} & Pick<ButtonLook, "variant" | "size">) {
  return (
    <MutationButton
      mutation={{
        ...mutation,
        onSuccess: () => {
          toast.success(done);
          onDeleted?.();
        },
      }}
      variables={variables}
      confirm={confirm}
      icon={Trash2}
      variant={variant}
      size={size}
      className="text-destructive hover:bg-destructive/10 hover:text-destructive"
    >
      Delete
    </MutationButton>
  );
}
