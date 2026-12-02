import { deleteV1NodesMutation, getV1NodesFindOptions } from "@/client/@tanstack/react-query.gen";
import { DeleteButton } from "@/components/actions/mutation-button";
import { ExportJson } from "@/components/actions/export-json";
import NodesActionsSheet from "@/components/actions/nodes/actions-sheet";
import NodesEditDialog from "@/components/actions/nodes/edit-dialog";
import NodesGoToMenu from "@/components/actions/nodes/goto-menu";
import NodesetView from "@/components/nodeset-view";
import { lookProps, type BarLook } from "@/components/selection-bar";
import { Button } from "@/components/ui/button";
import { Braces, Pencil, Power } from "lucide-react";

type Props = {
  nodes: string;
  count: number;
  look?: BarLook;
  // edit is left off where the page already holds the node's form
  edit?: boolean;
  onDeleted?: () => void;
};

export default function NodeActionButtons({
  nodes,
  count,
  look = "bar",
  edit = true,
  onDeleted,
}: Props) {
  const button = lookProps(look);
  const noun = `${count} node${count === 1 ? "" : "s"}`;

  return (
    <>
      {edit && (
        <NodesEditDialog
          nodes={nodes}
          count={count}
          trigger={
            <Button {...button}>
              <Pencil />
              Edit
            </Button>
          }
        />
      )}
      <NodesActionsSheet
        nodes={nodes}
        count={count}
        trigger={
          <Button {...button}>
            <Power />
            Actions
          </Button>
        }
      />
      <NodesGoToMenu nodes={nodes} {...button} />
      <ExportJson
        noun="node"
        options={getV1NodesFindOptions({ query: { nodeset: nodes } })}
        trigger={
          <Button {...button}>
            <Braces />
            Export
          </Button>
        }
      />
      <DeleteButton
        {...button}
        mutation={deleteV1NodesMutation()}
        variables={{ query: { nodeset: nodes } }}
        done={`Deleted ${noun}`}
        onDeleted={onDeleted}

        confirm={
          <>
            {count === 1 ? "This node is" : `These ${noun} are`} removed from Grendel permanently.
            Their BMCs are not touched.
            <NodesetView nodes={nodes} />
          </>
        }
      />
    </>
  );
}
