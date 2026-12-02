import { BmcResponseModelBmcFirmwareUpdates } from "@/client";
import { NodeLink } from "@/components/nodes/node-link";
import FirmwareUpgradeAction from "@/components/actions/firmware/upgrade";
import { JobsClearDialog } from "@/components/actions/jobs/delete";
import { lookProps } from "@/components/selection-bar";
import { Button } from "@/components/ui/button";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet";
import { DataTable } from "@/components/data-table/data-table";
import { DataTableColumnHeader } from "@/components/data-table/header";
import { Card, CardContent } from "@/components/ui/card";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { firmwareUpdatesOptions } from "@/lib/queries";
import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import type { DataTableColumnDef, DataTableRow } from "@/components/data-table/features";
import { fold } from "@/lib/nodeset";
import { CircleAlert, CircleArrowUp, OctagonAlert, TriangleAlert } from "lucide-react";

type NodeFirmware = NonNullable<BmcResponseModelBmcFirmwareUpdates["results"]>[number];

export const Route = createFileRoute("/nodes/dell-firmware/$nodes")({
  staticData: { crumb: { nodesPage: "Dell firmware" } },
  component: RouteComponent,
  // BMCs are only logged into once the page is opened, not when its link is hovered
  preload: false,
  loader: ({ context: { queryClient }, params: { nodes } }) =>
    queryClient.ensureQueryData(firmwareUpdatesOptions(nodes)),
});

const columns: DataTableColumnDef<NodeFirmware, any>[] = [
  {
    accessorKey: "node",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Node" />,
    cell: ({ row }) => {
      const name = row.original?.node;
      return <NodeLink node={name ?? "unknown"}>{name}</NodeLink>;
    },
  },
  {
    id: "status",
    accessorFn: (row) => (row.success ? "success" : "failed"),
    header: ({ column }) => <DataTableColumnHeader column={column} title="Status" />,
  },
  {
    accessorKey: "message",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Message" />,
  },
  {
    id: "updates",
    accessorFn: (row) => row.data?.updates?.length ?? 0,
    header: ({ column }) => <DataTableColumnHeader column={column} title="Updates" />,
  },
  {
    id: "reboot_type",
    accessorFn: (row) => row.data?.reboot_type ?? "",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Reboot Type" />,
  },
];

function FirmwareButtons({ nodes }: { nodes: string }) {
  return (
    <>
      <Sheet>
        <SheetTrigger render={<Button {...lookProps("bar")} />}>
          <CircleArrowUp />
          Update firmware
        </SheetTrigger>
        <SheetContent className="w-full overflow-y-auto data-[side=right]:sm:max-w-2xl">
          <SheetHeader>
            <SheetTitle>Update firmware</SheetTitle>
            <SheetDescription>
              Each BMC downloads the catalog and compares its installed firmware against it.
            </SheetDescription>
          </SheetHeader>
          <div className="px-4 pb-4">
            <FirmwareUpgradeAction nodes={nodes} />
          </div>
        </SheetContent>
      </Sheet>
      <JobsClearDialog allNodes={nodes} />
    </>
  );
}

function RouteComponent() {
  const { data, isFetching } = useSuspenseQuery(firmwareUpdatesOptions(Route.useParams().nodes));

  const renderSubComponent = ({ row }: { row: DataTableRow<NodeFirmware> }) => {
    const data = row.original.data?.updates;
    return (
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>Criticality</TableHead>
            <TableHead>Name</TableHead>
            <TableHead>Installed Version</TableHead>
            <TableHead>Package Version</TableHead>
            <TableHead>Reboot Type</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {data &&
            data.map((row, i) => (
              <TableRow key={i}>
                <TableCell>{displayCriticality(row?.criticality ?? "")}</TableCell>
                <TableCell>{row?.display_name}</TableCell>
                <TableCell className="text-muted-foreground">{row?.installed_version}</TableCell>
                <TableCell>{row?.package_version}</TableCell>
                <TableCell className={row?.reboot_type == "NONE" ? "text-muted-foreground" : ""}>
                  {row?.reboot_type}
                </TableCell>
              </TableRow>
            ))}
        </TableBody>
      </Table>
    );
  };

  const getRowCanExpand = (row: DataTableRow<NodeFirmware>) => {
    const len = row.original.data?.updates?.length ?? 0;
    if (len > 0) return true;
    return false;
  };

  return (
    <Card>
      <CardContent className="p-2">
        <DataTable
          selectable
          getRowId={(result, i) => result.node ?? String(i)}
          columns={columns}
          renderSubComponent={renderSubComponent}
          getRowCanExpand={getRowCanExpand}
          getRowTone={(row) =>
            !row.original.success ? "error" : getRowCanExpand(row) ? "warn" : undefined
          }
          selectionBar={{
            noun: "node",
            render: (table) => (
              <FirmwareButtons
                nodes={fold(
                  table
                    .getSelectedRowModel()
                    .rows.flatMap((r) => (r.original.node ? [r.original.node] : [])),
                )}
              />
            ),
          }}
          data={data?.results ?? []}
          progress={isFetching}
        />
      </CardContent>
    </Card>
  );
}

// TODO: move into component
function displayCriticality(criticality: string) {
  let icon = <></>;
  switch (criticality) {
    case "1":
      icon = <TriangleAlert className="text-yellow-500" />;
      break;
    case "2":
      icon = <OctagonAlert className="text-red-500" />;
      break;
    case "3":
      icon = <CircleAlert className="text-blue-500" />;
      break;
  }

  return <span>{icon}</span>;
}
