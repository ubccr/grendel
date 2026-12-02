import { deleteV1RolesNamesMutation } from "@/client/@tanstack/react-query.gen";
import { DeleteButton } from "@/components/actions/mutation-button";
import { lookProps, type BarLook } from "@/components/selection-bar";

export default function RoleActionButtons({
  names,
  look = "bar",
  onDeleted,
}: {
  names: string[];
  look?: BarLook;
  onDeleted?: () => void;
}) {
  const noun = `${names.length} role${names.length === 1 ? "" : "s"}`;
  return (
    <DeleteButton
      {...lookProps(look)}
      mutation={deleteV1RolesNamesMutation()}
      variables={{ path: { names: names.join(",") } }}
      done={`Deleted ${noun}`}
      onDeleted={onDeleted}

      confirm={
        <>
          {names.length === 1 ? "This role is" : `These ${noun} are`} removed from Grendel
          permanently: <span className="font-mono">{names.join(", ")}</span>
        </>
      }
    />
  );
}
