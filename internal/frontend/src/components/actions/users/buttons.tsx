import { deleteV1UsersUsernamesMutation } from "@/client/@tanstack/react-query.gen";
import { DeleteButton } from "@/components/actions/mutation-button";
import UsersEditDialog from "@/components/actions/users/edit-dialog";
import { lookProps } from "@/components/selection-bar";
import { Button } from "@/components/ui/button";
import { Pencil } from "lucide-react";

export default function UserActionButtons({ users }: { users: string[] }) {
  const button = lookProps("bar");
  const noun = `${users.length} user${users.length === 1 ? "" : "s"}`;
  return (
    <>
      <UsersEditDialog
        users={users}
        trigger={
          <Button {...button}>
            <Pencil />
            Edit
          </Button>
        }
      />
      <DeleteButton
        {...button}
        mutation={deleteV1UsersUsernamesMutation()}
        variables={{ path: { usernames: users.join(",") } }}
        done={`Deleted ${noun}`}

        confirm={
          <>
            {users.length === 1 ? "This account is" : `These ${noun} are`} removed permanently:{" "}
            <span className="font-mono">{users.join(", ")}</span>
          </>
        }
      />
    </>
  );
}
