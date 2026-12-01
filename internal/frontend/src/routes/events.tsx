import type { GetV1GrendelEventsIdError, GetV1GrendelEventsIdResponse } from "@/client";
import {
  getV1GrendelEventsIdOptions,
  getV1GrendelEventsIdQueryKey,
} from "@/client/@tanstack/react-query.gen";
import { NodeLink } from "@/components/nodes/node-link";
import { DataTable, type DataTableTree, type RowTone } from "@/components/data-table/data-table";
import type { DataTableColumnDef, DataTableRow } from "@/components/data-table/features";
import { DataTableColumnHeader } from "@/components/data-table/header";
import { ErrorPanel } from "@/components/error-panel";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { RunRing } from "@/components/run-ring";
import AuthRedirect from "@/lib/auth";
import {
  eventRows,
  nodeNote,
  nodeSeverity,
  nodeStateRank,
  type EventNode,
  type EventRow,
} from "@/lib/events";
import { EVENTS_SHOWN, eventsOptions } from "@/lib/queries";
import { relativeTime, severityOf, severityVariant, type Severity } from "@/lib/utils";
import { useQueries, useQuery, useQueryClient, type UseQueryResult } from "@tanstack/react-query";
import type { ExpandedState } from "@tanstack/react-table";
import { createFileRoute } from "@tanstack/react-router";
import { LoaderCircle } from "lucide-react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";

export const Route = createFileRoute("/events")({
  staticData: { crumb: "Events" },
  component: RouteComponent,
  beforeLoad: AuthRedirect,
});

// A node's row carries its event's fields too, so a filter on the event's columns still finds the event's nodes
type EventTreeRow = EventRow & {
  node?: string;
  node_state?: EventNode["state"];
  node_note?: string;
  nodes?: EventTreeRow[];
};

const columns: DataTableColumnDef<EventTreeRow, any>[] = [
  {
    accessorKey: "message",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Event" />,
    cell: ({ getValue }) => (
      // a message can hold a long nodeset with no spaces, so it may break anywhere
      <span className="line-clamp-2 min-w-48 wrap-anywhere whitespace-normal" title={getValue()}>
        {getValue<string>()}
      </span>
    ),
  },
  {
    // the column sorts on the share of nodes that failed, so the worst runs come first sorting down and events with no nodes last, and filters on the words, such as "1 of 6 failed"
    id: "result",
    accessorFn: (row) => (row.total ? row.failed / row.total : -1),
    sortFn: "basic",
    filterFn: (row, _, value: string) =>
      row.original.result.toLowerCase().includes(String(value).toLowerCase()),
    header: ({ column }) => <DataTableColumnHeader column={column} title="Result" />,
    cell: ({ row }) => {
      const { succeeded, failed, going, stalled, total } = row.original;
      if (total === 0) return null;
      return (
        <span
          className="flex items-center gap-2 whitespace-nowrap tabular-nums"
          title={row.original.result}
        >
          <RunRing succeeded={succeeded} failed={failed} going={going} stalled={stalled} />
          <span>
            {succeeded}/{total}
          </span>
        </span>
      );
    },
  },
  {
    accessorKey: "severity",
    // severities sort by how bad they are rather than by name
    sortFn: (a, b) => severityRank(a.original.severity) - severityRank(b.original.severity),
    header: ({ column }) => <DataTableColumnHeader column={column} title="Severity" />,
    // an event still running has no outcome yet, so it says that it is running instead
    cell: ({ row, getValue }) =>
      row.original.state === "running" ? (
        <Badge variant="outline">running</Badge>
      ) : (
        <Badge variant={severityVariant(getValue<string>())}>{getValue<string>()}</Badge>
      ),
  },
  {
    accessorKey: "kind",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Kind" />,
  },
  {
    accessorKey: "state",
    header: ({ column }) => <DataTableColumnHeader column={column} title="State" />,
  },
  {
    accessorKey: "user",
    header: ({ column }) => <DataTableColumnHeader column={column} title="User" />,
  },
  {
    accessorKey: "time",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Time" />,
    cell: ({ getValue }) => {
      const time = relativeTime(getValue<string>());
      return (
        <span className="whitespace-nowrap" title={time.title}>
          {time.text}
        </span>
      );
    },
  },
  {
    accessorKey: "run",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Run" />,
    cell: ({ getValue }) => <span className="font-mono text-xs">{getValue<string>()}</span>,
  },
  // a node column filter would hide every event whose nodes are not loaded, so the node columns only sort
  {
    accessorKey: "node",
    enableColumnFilter: false,
    header: ({ column }) => <DataTableColumnHeader column={column} title="Node" />,
    cell: ({ row }) => row.original.node && <NodeLink node={row.original.node} />,
  },
  {
    accessorKey: "node_state",
    enableColumnFilter: false,
    sortFn: (a, b, id) =>
      nodeStateRank[a.getValue<EventNode["state"]>(id)] -
      nodeStateRank[b.getValue<EventNode["state"]>(id)],
    // the event rows have no node state, so sorting on it orders only the nodes under each event
    sortUndefined: "last",
    header: ({ column }) => <DataTableColumnHeader column={column} title="Status" />,
    cell: ({ getValue }) => {
      const state = getValue<EventNode["state"] | undefined>();
      return state && <Badge variant={severityVariant(nodeSeverity(state))}>{state}</Badge>;
    },
  },
  {
    accessorKey: "node_note",
    enableColumnFilter: false,
    enableSorting: false,
    header: ({ column }) => <DataTableColumnHeader column={column} title="Detail" />,
    cell: ({ getValue }) => (
      <span className="line-clamp-2 wrap-anywhere whitespace-normal text-muted-foreground">
        {getValue<string>()}
      </span>
    ),
  },
];

const ranks: Record<Severity, number> = { success: 0, info: 1, warning: 2, error: 3 };

function severityRank(value?: string) {
  const severity = severityOf(value);
  return severity ? ranks[severity] : -1;
}

const tones: Partial<Record<Severity, RowTone>> = {
  success: "ok",
  warning: "warn",
  error: "error",
};

// an event's rail shows its severity, so a failed action stands out in the list; info events have none
function rowTone(row: DataTableRow<EventTreeRow>) {
  if (row.depth > 0) return undefined;
  const severity = severityOf(row.original.severity);
  return severity ? tones[severity] : undefined;
}

const tree: DataTableTree<EventTreeRow> = {
  getSubRows: (row) => row.nodes,
  groupColumns: ["message", "result", "severity", "kind", "state", "user", "time", "run"],
  hideCount: true,
};

// an event opens to show its nodes when it has any
const hasNodes = (row: DataTableRow<EventTreeRow>) => row.depth === 0 && row.original.total > 0;

const rowId = (row: EventTreeRow) => (row.node === undefined ? row.id : `${row.id}/${row.node}`);

type NodesResult = UseQueryResult<GetV1GrendelEventsIdResponse, GetV1GrendelEventsIdError>;

function RouteComponent() {
  // the header, which is on every page, keeps this list up to date
  const { data, isFetching, refetch } = useQuery(eventsOptions());
  const rows = useMemo(() => eventRows(data ?? []), [data]);

  // an event's nodes are fetched only while it is open
  const [expanded, setExpanded] = useState<ExpandedState>({});
  const openIds = useMemo(
    () =>
      expanded === true
        ? rows.filter((r) => r.total > 0).map((r) => r.id)
        : Object.keys(expanded).filter((id) => expanded[id]),
    [expanded, rows],
  );
  const nodes = useQueries({
    queries: openIds.map((id) => getV1GrendelEventsIdOptions({ path: { id } })),
    combine: useCallback(
      (results: NodesResult[]) => new Map(results.map((r, i) => [openIds[i], r])),
      [openIds],
    ),
  });
  useRefetchUpdated(rows);

  const treeRows = useMemo(
    () =>
      rows.map((r): EventTreeRow => ({
        ...r,
        nodes: nodes.get(r.id)?.data?.nodes?.map((n) => ({
          ...r,
          node: n.node,
          node_state: n.state,
          node_note: nodeNote(n),
        })),
      })),
    [rows, nodes],
  );

  return (
    <Card>
      <CardContent className="p-2">
        <DataTable
          columns={columns}
          data={treeRows}
          tree={tree}
          getRowId={rowId}
          getRowTone={rowTone}
          getRowCanExpand={hasNodes}
          expanded={{ state: expanded, onChange: setExpanded }}
          renderGroupDetail={(row) => nodesStatus(nodes.get(row.id))}
          // the nodes under each event start with the ones that failed or are still going
          initialSorting={[
            { id: "time", desc: true },
            { id: "node_state", desc: false },
          ]}
          initialVisibility={{ run: false, kind: false, state: false }}
          progress={isFetching || [...nodes.values()].some((r) => r.isFetching)}
          refresh={() => void refetch()}
        />
        {rows.length >= EVENTS_SHOWN && (
          <p className="px-2 pt-2 text-xs text-muted-foreground">
            These are the latest {EVENTS_SHOWN} events. Older ones are kept but not listed here.
          </p>
        )}
      </CardContent>
    </Card>
  );
}

// useRefetchUpdated fetches an event's nodes again when the list shows the event changed, so a running event's nodes keep up with no polling of their own. Nodes of a closed event are only marked stale, and fetched when it is next opened
function useRefetchUpdated(rows: EventRow[]) {
  const queryClient = useQueryClient();
  const seen = useRef(new Map<string, string>());
  useEffect(() => {
    for (const r of rows) {
      const before = seen.current.get(r.id);
      seen.current.set(r.id, r.updated);
      if (before !== undefined && before !== r.updated)
        void queryClient.invalidateQueries({
          queryKey: getV1GrendelEventsIdQueryKey({ path: { id: r.id } }),
        });
    }
  }, [rows, queryClient]);
}

// nodesStatus fills the gap under an open event until its nodes arrive, or says why they did not
function nodesStatus(result?: NodesResult) {
  if (result?.error)
    return <ErrorPanel title="Could not load the nodes" message={result.error.detail} />;
  if (!result?.isPending) return null;
  return (
    <div className="flex items-center gap-2 text-sm text-muted-foreground">
      <LoaderCircle className="size-4 animate-spin" /> Loading nodes
    </div>
  );
}
