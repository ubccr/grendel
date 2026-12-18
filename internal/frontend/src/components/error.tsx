import { PageProblem, type Tone } from "@/components/page-problem";
import { Button } from "@/components/ui/button";
import { describeError, type ErrorKind } from "@/lib/describe-error";
import { useQueryErrorResetBoundary } from "@tanstack/react-query";
import { ErrorComponentProps, useRouter } from "@tanstack/react-router";
import {
  Bug,
  LoaderCircle,
  RotateCw,
  SearchX,
  ServerCrash,
  ServerOff,
  ShieldOff,
  type LucideIcon,
} from "lucide-react";
import { useEffect, useState } from "react";

const looks: Record<ErrorKind, { icon: LucideIcon; tone: Tone }> = {
  unreachable: { icon: ServerOff, tone: "failed" },
  forbidden: { icon: ShieldOff, tone: "access" },
  "not-found": { icon: SearchX, tone: "missing" },
  http: { icon: ServerCrash, tone: "failed" },
  bug: { icon: Bug, tone: "failed" },
};

export function DefaultErrorComponent({ error, reset }: ErrorComponentProps) {
  const described = describeError(error);
  const router = useRouter();
  const [retrying, setRetrying] = useState(false);

  // a query that failed stays failed until its boundary is reset, so without this a retry would rethrow the same error without fetching
  const queryErrorResetBoundary = useQueryErrorResetBoundary();
  useEffect(() => queryErrorResetBoundary.reset(), [queryErrorResetBoundary]);

  const retry = async () => {
    setRetrying(true);
    try {
      await router.invalidate();
      // invalidate only clears the error of a route with a loader, so an error thrown while rendering needs its boundary reset too
      reset();
    } finally {
      setRetrying(false);
    }
  };

  return (
    <PageProblem
      {...looks[described.kind]}
      title={described.title}
      message={described.message}
      details={described.details}
      actions={
        <Button onClick={() => void retry()} disabled={retrying}>
          {retrying ? <LoaderCircle className="animate-spin" /> : <RotateCw />}
          Try again
        </Button>
      }
    />
  );
}
