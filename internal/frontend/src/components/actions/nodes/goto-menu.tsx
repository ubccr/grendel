import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Link } from "@tanstack/react-router";
import {
  ArrowUpRight,
  ChevronDown,
  CircleArrowUp,
  CircleCheck,
  ListChecks,
  MapPin,
  Network,
  ScrollText,
  ShieldCheck,
  SlidersHorizontal,
} from "lucide-react";
import type { ComponentProps } from "react";

export default function NodesGoToMenu({
  nodes,
  ...button
}: { nodes: string } & Pick<ComponentProps<typeof Button>, "variant" | "size">) {
  return (
    <DropdownMenu>
      <DropdownMenuTrigger render={<Button {...button} />}>
        <ArrowUpRight />
        Go to
        <ChevronDown className="text-muted-foreground" />
      </DropdownMenuTrigger>
      <DropdownMenuContent className="w-60">
        <DropdownMenuGroup>
          <DropdownMenuLabel>Boot</DropdownMenuLabel>
          <DropdownMenuItem render={<Link to="/nodes/bootcheck/$nodes" params={{ nodes }} />}>
            <CircleCheck />
            Boot check
          </DropdownMenuItem>
          <DropdownMenuItem render={<Link to="/nodes/bios/$nodes" params={{ nodes }} />}>
            <SlidersHorizontal />
            BIOS settings
          </DropdownMenuItem>
          <DropdownMenuItem render={<Link to="/nodes/secureboot/$nodes" params={{ nodes }} />}>
            <ShieldCheck />
            Secure boot
          </DropdownMenuItem>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuLabel>Hardware</DropdownMenuLabel>
          <DropdownMenuItem
            render={<Link to="/add/node" search={{ tab: "boot", bootStep: "ports", nodes }} />}
          >
            <Network />
            Add interfaces
          </DropdownMenuItem>
          <DropdownMenuItem render={<Link to="/nodes/identity/$nodes" params={{ nodes }} />}>
            <MapPin />
            Asset tag and location
          </DropdownMenuItem>
          <DropdownMenuItem render={<Link to="/nodes/dell-firmware/$nodes" params={{ nodes }} />}>
            <CircleArrowUp />
            Firmware updates
            <Badge variant="outline" className="ml-auto">
              Dell
            </Badge>
          </DropdownMenuItem>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuLabel>Logs</DropdownMenuLabel>
          <DropdownMenuItem render={<Link to="/nodes/sel/$nodes" params={{ nodes }} />}>
            <ScrollText />
            System event log
          </DropdownMenuItem>
          <DropdownMenuItem render={<Link to="/nodes/jobs/$nodes" params={{ nodes }} />}>
            <ListChecks />
            Job queue
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
