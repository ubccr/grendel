import { BmcResponseModelBmcJobList } from "@/client";
import { JobsClearDialog } from "@/components/actions/jobs/delete";
import { DataTable } from "@/components/data-table/data-table";
import { DataTableColumnHeader } from "@/components/data-table/header";
import {
  nodeColumns,
  nodeRowId,
  nodeRowTone,
  nodeTree,
  nodeTreeTable,
  type NodeTreeRow,
} from "@/components/nodes/bmc-columns";
import type { DataTableColumnDef, DataTableInstance } from "@/components/data-table/features";
import { Card, CardContent } from "@/components/ui/card";
import { jobsOptions } from "@/lib/queries";
import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";
import { useMemo } from "react";

type ArrayElement<T> = T extends (infer U)[] ? U : never;
type Result = ArrayElement<NonNullable<BmcResponseModelBmcJobList["results"]>>;
type Job = ArrayElement<NonNullable<NonNullable<Result["data"]>["jobs"]>>;

type nodeJob = NodeTreeRow<Job>;

const columns: DataTableColumnDef<nodeJob, any>[] = [
  ...nodeColumns<Job>(),
  {
    accessorKey: "id",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Job ID" />,
  },
  {
    accessorKey: "status",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Job Status" />,
  },
  {
    accessorKey: "state",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Job State" />,
  },
  {
    accessorKey: "percent_complete",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Percent Complete" />,
  },
  {
    accessorKey: "name",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Job Name" />,
  },
  {
    accessorKey: "message",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Job Message" />,
  },
];

export const Route = createFileRoute("/nodes/jobs/$nodes")({
  staticData: { crumb: { nodesPage: "Jobs" } },
  component: RouteComponent,
  // BMCs are only logged into once the page is opened, not when its link is hovered
  preload: false,
  loader: ({ context: { queryClient }, params: { nodes } }) =>
    queryClient.ensureQueryData(jobsOptions(nodes)),
});

// the selection holds node rows too, when a whole node is checked, so only the job rows under them count
function selectedJobs(table: DataTableInstance<nodeJob>) {
  return table
    .getSelectedRowModel()
    .flatRows.filter((r) => r.depth > 0 && r.original.id)
    .map((r) => r.original);
}

function jobsByNode(jobs: nodeJob[]) {
  const byNode: Record<string, string[]> = {};
  for (const { node, id } of jobs) (byNode[node] ??= []).push(id!);
  return byNode;
}

function RouteComponent() {
  const { data, isFetching } = useSuspenseQuery(jobsOptions(Route.useParams().nodes));

  const nodeJobList = useMemo(
    () => nodeTree<Job>((data.results ?? []).map((r) => ({ ...r, items: r.data?.jobs }))),
    [data],
  );

  return (
    <Card>
      <CardContent className="p-2">
        <DataTable
          getRowId={nodeRowId}
          columns={columns}
          selectionBar={{
            noun: "job",
            count: (table) => selectedJobs(table).length,
            render: (table) => <JobsClearDialog list={jobsByNode(selectedJobs(table))} />,
          }}
          selectable
          tree={nodeTreeTable}
          getRowTone={nodeRowTone}
          data={nodeJobList}
          progress={isFetching}
        />
      </CardContent>
    </Card>
  );
}
