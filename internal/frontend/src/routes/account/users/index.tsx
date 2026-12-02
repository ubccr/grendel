import { User } from "@/client";
import { getV1UsersOptions } from "@/client/@tanstack/react-query.gen";
import UserActionButtons from "@/components/actions/users/buttons";
import { DataTable } from "@/components/data-table/data-table";
import { DataTableColumnHeader } from "@/components/data-table/header";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import AuthRedirect from "@/lib/auth";
import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import type { DataTableColumnDef } from "@/components/data-table/features";

export const Route = createFileRoute("/account/users/")({
  staticData: { crumb: "Users" },
  component: RouteComponent,
  beforeLoad: AuthRedirect,
  loader: ({ context: { queryClient } }) => queryClient.ensureQueryData(getV1UsersOptions()),
});

const columns: DataTableColumnDef<User, any>[] = [
  {
    accessorKey: "username",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Username" />,
    cell: ({ row }) => {
      return <span>{row.original.username}</span>;
    },
  },
  {
    accessorKey: "role",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Role" />,
    cell: ({ row }) => {
      return (
        <Badge variant="secondary" className="rounded-sm">
          {row.original.role}
        </Badge>
      );
    },
  },
  {
    accessorKey: "enabled",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Enabled" />,
    cell: ({ row }) => {
      return (
        <Badge variant="secondary" className="rounded-sm">
          {row.original.enabled?.toString()}
        </Badge>
      );
    },
  },
  {
    accessorKey: "modified_at",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Modified At" />,
    cell: ({ row }) => {
      const date = new Date(row.original.modified_at ?? "");
      return <span>{date.toLocaleString()}</span>;
    },
  },
  {
    accessorKey: "created_at",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Created At" />,
    cell: ({ row }) => {
      const date = new Date(row.original.created_at ?? "");
      return <span>{date.toLocaleString()}</span>;
    },
  },
];

function RouteComponent() {
  const { data, isFetching } = useSuspenseQuery(getV1UsersOptions());

  return (
    <Card>
      <CardContent>
        <DataTable
          selectable
          getRowId={(user, i) => user.username ?? String(i)}
          columns={columns}
          data={data}
          selectionBar={{
            noun: "user",
            render: (table) => (
              <UserActionButtons
                users={table
                  .getSelectedRowModel()
                  .rows.flatMap((r) => (r.original.username ? [r.original.username] : []))}
              />
            ),
          }}
          progress={isFetching}
        />
      </CardContent>
    </Card>
  );
}
