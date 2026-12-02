import { Button } from "@/components/ui/button";
import { X } from "lucide-react";
import { AnimatePresence, motion, useReducedMotion } from "motion/react";
import type { ReactNode } from "react";

const ease = [0.2, 0.8, 0.2, 1] as const;
const hidden = "inset(0% 100% 0% 0% round 10px)";
const shown = "inset(0% 0% 0% 0% round 10px)";

// SelectionBar wipes in from the left while count is above zero and holds the controls for what is selected. It is as tall as a default button, so a toolbar keeps its height as it comes and goes
export function SelectionBar({
  count,
  noun,
  onClear,
  children,
}: {
  count: number;
  noun: string;
  onClear?: () => void;
  children: ReactNode;
}) {
  const label = `${count} ${noun}${count === 1 ? "" : "s"} selected`;
  const reduce = useReducedMotion();
  return (
    <AnimatePresence initial={false}>
      {count > 0 && (
        <motion.div
          role="toolbar"
          aria-label={label}
          className="flex h-8 max-w-full items-center gap-0.5 overflow-x-auto rounded-[10px] border border-border px-0.5 dark:border-input"
          initial={reduce ? { opacity: 0 } : { clipPath: hidden, opacity: 0, x: -6 }}
          animate={reduce ? { opacity: 1 } : { clipPath: shown, opacity: 1, x: 0 }}
          exit={
            reduce
              ? { opacity: 0 }
              : {
                  clipPath: hidden,
                  opacity: 0,
                  x: -6,
                  transition: { duration: 0.2, ease: "easeIn" },
                }
          }
          transition={{ duration: 0.32, ease }}
        >
          {onClear && (
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label="Clear selection"
              className="text-muted-foreground"
              onClick={onClear}
            >
              <X />
            </Button>
          )}
          <span className="px-1.5 text-sm font-medium whitespace-nowrap tabular-nums">{label}</span>
          <span aria-hidden className="mx-1 h-4 w-px bg-border" />
          {children}
        </motion.div>
      )}
    </AnimatePresence>
  );
}

// bar is the compact ghost button of a selection bar, header the secondary button of a page header
export type BarLook = "bar" | "header";
export function lookProps(look: BarLook) {
  return look === "bar"
    ? ({ variant: "ghost", size: "sm" } as const)
    : ({ variant: "secondary" } as const);
}
