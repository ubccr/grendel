import { PageProblem } from "@/components/page-problem";
import { Button } from "@/components/ui/button";
import { Link, NotFoundRouteProps, useCanGoBack, useRouter } from "@tanstack/react-router";
import { ArrowLeft, MapPinOff, SearchX } from "lucide-react";

function NotFoundActions() {
  const router = useRouter();
  const canGoBack = useCanGoBack();
  return (
    <>
      <Button render={<Link to="/nodes" />} nativeButton={false}>
        Go to nodes
      </Button>
      {canGoBack && (
        <Button variant="ghost" onClick={() => router.history.back()}>
          <ArrowLeft />
          Go back
        </Button>
      )}
    </>
  );
}

// a loader throws notFound({ data: { title, message } }) to say what it looked for
export function DefaultNotFound({ data }: NotFoundRouteProps) {
  const said = data as { title?: string; message?: string } | undefined;
  return (
    <PageProblem
      tone="missing"
      icon={SearchX}
      title={said?.title || "Not found"}
      message={said?.message || "Grendel has no record of what this page shows."}
      actions={<NotFoundActions />}
    />
  );
}

export function NoSuchPage() {
  const path = (
    <code className="rounded bg-muted px-1 py-0.5 font-mono text-[0.8125rem] text-foreground">
      {window.location.pathname}
    </code>
  );
  return (
    <PageProblem
      tone="missing"
      icon={MapPinOff}
      title="No page at this address"
      message={
        <>
          Nothing in Grendel lives at {path}. Check the address for a typo, or start from the node
          list.
        </>
      }
      actions={<NotFoundActions />}
    />
  );
}
