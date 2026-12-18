import { NoSuchPage } from "@/components/default-not-found";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/$")({
  staticData: { nodeField: "full" },
  component: NoSuchPage,
});
