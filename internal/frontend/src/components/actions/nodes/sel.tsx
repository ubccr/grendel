import { postV1BmcSelClearMutation } from "@/client/@tanstack/react-query.gen";
import { MutationButton } from "@/components/actions/mutation-button";
import NodesetView from "@/components/nodeset-view";
import { lookProps } from "@/components/selection-bar";
import { ScrollText } from "lucide-react";

export function SelClearButton({ nodes }: { nodes: string }) {
  return (
    <MutationButton
      {...lookProps("bar")}
      icon={ScrollText}
      mutation={{ ...postV1BmcSelClearMutation(), meta: { bmc: "Clear SEL" } }}
      variables={{ query: { nodeset: nodes } }}
      confirm={
        <>
          Every entry in the system event log will be deleted on:
          <NodesetView nodes={nodes} />
        </>
      }
    >
      Clear SEL
    </MutationButton>
  );
}
