import { deleteV1ImagesMutation, getV1ImagesFindOptions } from "@/client/@tanstack/react-query.gen";
import { DeleteButton } from "@/components/actions/mutation-button";
import { ExportJson } from "@/components/actions/export-json";
import { lookProps, type BarLook } from "@/components/selection-bar";
import { Button } from "@/components/ui/button";
import { Braces } from "lucide-react";

export default function ImageActionButtons({
  names,
  look = "bar",
  onDeleted,
}: {
  names: string[];
  look?: BarLook;
  onDeleted?: () => void;
}) {
  const button = lookProps(look);
  const list = names.join(",");
  const noun = `${names.length} image${names.length === 1 ? "" : "s"}`;

  return (
    <>
      <ExportJson
        noun="image"
        options={getV1ImagesFindOptions({ query: { names: list } })}
        trigger={
          <Button {...button}>
            <Braces />
            Export
          </Button>
        }
      />
      <DeleteButton
        {...button}
        mutation={deleteV1ImagesMutation()}
        variables={{ query: { names: list } }}
        done={`Deleted ${noun}`}
        onDeleted={onDeleted}

        confirm={
          <>
            {names.length === 1 ? "This image is" : `These ${noun} are`} removed from Grendel
            permanently: <span className="font-mono">{names.join(", ")}</span>
          </>
        }
      />
    </>
  );
}
