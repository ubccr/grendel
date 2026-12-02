import { Button } from "@/components/ui/button";
import { copyText } from "@/lib/clipboard";
import { CopyCheckIcon, CopyIcon } from "lucide-react";
import { useState, type ComponentProps } from "react";

export function CopyButton({
  text,
  label,
  variant = "ghost",
  size = "icon-xs",
}: { text: string; label: string } & Pick<ComponentProps<typeof Button>, "variant" | "size">) {
  const [copied, setCopied] = useState(false);
  return (
    <Button
      variant={variant}
      size={size}
      aria-label={label}
      onClick={async () => {
        if (!(await copyText(text))) return;
        setCopied(true);
        setTimeout(() => setCopied(false), 3000);
      }}
    >
      {copied ? <CopyCheckIcon className="text-green-600" /> : <CopyIcon />}
    </Button>
  );
}
