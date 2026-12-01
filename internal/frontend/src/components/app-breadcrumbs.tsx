import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb";
import { parseNodeSet } from "@/lib/nodeset";
import { nodeOptions } from "@/lib/queries";
import { cn } from "@/lib/utils";
import { useQuery } from "@tanstack/react-query";
import { Link, useMatch, useMatches } from "@tanstack/react-router";
import { Fragment } from "react";

// a crumb part is a fixed label, the value of one of the route's path params (a name, like a node, set in mono), a link to a list the route isn't nested under, like Nodes for /add/node, or the title of a page about the nodeset in its nodes param
export type CrumbPart =
  | string
  | { param: string }
  | { label: string; to: string }
  | { nodesPage: string };

// routes name their place in the breadcrumbs through their static data; a route with several parts links only its last one to itself
declare module "@tanstack/react-router" {
  interface StaticDataRouteOption {
    crumb?: CrumbPart | CrumbPart[];
  }
}

export type Crumb = {
  label: string;
  name?: boolean;
  link?: { to: string; params?: Record<string, string> };
};

type CrumbMatch = {
  routeId: string;
  fullPath: string;
  params: Record<string, string>;
  staticData: { crumb?: CrumbPart | CrumbPart[] };
};

// A node opened from its rack is shown under that rack in place of the node list
export function crumbsFrom(matches: CrumbMatch[], rack?: string): Crumb[] {
  return matches.flatMap((match): Crumb[] => {
    if (rack && match.routeId === "/nodes") {
      return [
        { label: "Racks", link: { to: "/racks" } },
        { label: rack, name: true, link: { to: "/racks/$rack", params: { rack } } },
      ];
    }
    const crumb = match.staticData.crumb;
    if (crumb === undefined) return [];
    const parts = Array.isArray(crumb) ? crumb : [crumb];
    return parts.flatMap((part, i): Crumb[] => {
      const self =
        i === parts.length - 1 ? { to: match.fullPath, params: match.params } : undefined;
      if (typeof part === "string") return [{ label: part, link: self }];
      if ("param" in part) return [{ label: match.params[part.param], name: true, link: self }];
      if ("nodesPage" in part) return nodesPageCrumbs(part.nodesPage, match.params.nodes, self);
      return [{ label: part.label, link: { to: part.to } }];
    });
  });
}

// A page about one node sits under that node's own page; for several nodes the nodeset follows the title
function nodesPageCrumbs(title: string, nodes: string, self: Crumb["link"]): Crumb[] {
  const node = onlyNode(nodes);
  if (node) {
    return [
      { label: node, name: true, link: { to: "/nodes/$node", params: { node } } },
      { label: title, link: self },
    ];
  }
  return [{ label: title }, { label: nodes, name: true, link: self }];
}

// onlyNode is the name of the one node a nodeset holds, such as cpn-01 for cpn-[01]
function onlyNode(nodes: string) {
  try {
    const set = parseNodeSet(nodes);
    return set.len() === 1 ? [...set][0] : undefined;
  } catch {
    return undefined;
  }
}

export function useCrumbs(): Crumb[] {
  const matches = useMatches();
  const node = useMatch({ from: "/nodes/$node", shouldThrow: false });
  // only trust the rack a link says a node came from when the node is tagged with it
  const from = node?.search.from;
  const { data: hosts } = useQuery({ ...nodeOptions(node?.params.node ?? ""), enabled: !!from });
  const rack = from && hosts?.[0]?.tags?.includes(`rack=${from}`) ? from : undefined;
  return crumbsFrom(matches, rack);
}

export function AppBreadcrumbs({ crumbs, className }: { crumbs: Crumb[]; className?: string }) {
  return (
    <Breadcrumb className={cn("min-w-0", className)}>
      <BreadcrumbList className="flex-nowrap">
        {crumbs.map((crumb, i) => {
          const last = i === crumbs.length - 1;
          // capped so a long nodeset cannot crowd out the other crumbs
          const label = cn("truncate", crumb.name && "max-w-[24ch] font-mono");
          const title = crumb.name ? crumb.label : undefined;
          return (
            <Fragment key={i}>
              <BreadcrumbItem className={cn("min-w-0", !last && "hidden md:inline-flex")}>
                {last ? (
                  <BreadcrumbPage className={label} title={title}>
                    {crumb.label}
                  </BreadcrumbPage>
                ) : crumb.link ? (
                  <BreadcrumbLink className={label} title={title} render={<Link {...crumb.link} />}>
                    {crumb.label}
                  </BreadcrumbLink>
                ) : (
                  <span className={label} title={title}>
                    {crumb.label}
                  </span>
                )}
              </BreadcrumbItem>
              {!last && <BreadcrumbSeparator className="hidden md:block" />}
            </Fragment>
          );
        })}
      </BreadcrumbList>
    </Breadcrumb>
  );
}
