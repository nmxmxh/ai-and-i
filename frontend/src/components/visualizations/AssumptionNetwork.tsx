/**
 * AssumptionNetwork - Interactive D3 force-directed graph
 *
 * Visualizes relationships between assumptions, hypotheses, and evidence.
 * Nodes are colored by status, links show relationships.
 */

import * as d3 from "d3";
import React, { useCallback } from "react";
import styled from "styled-components";

import { theme, AssumptionStatus } from "../../styles/theme";
import { D3Container } from "../ui/D3Container";

interface NetworkNode {
  id: string;
  label: string;
  type: "assumption" | "hypothesis" | "evidence" | "reflection";
  status?: AssumptionStatus;
}

interface SimulationNode extends NetworkNode, d3.SimulationNodeDatum {
  x?: number;
  y?: number;
  fx?: number | null;
  fy?: number | null;
}

interface NetworkLink {
  source: string;
  target: string;
  type: "supports" | "contradicts" | "questions" | "derives";
}

interface AssumptionNetworkProps {
  nodes: NetworkNode[];
  links: NetworkLink[];
  onNodeClick?: (node: NetworkNode) => void;
  /** Highlight specific node */
  highlightedNodeId?: string;
}

const NetworkWrapper = styled.div`
  background: ${theme.colors.background.secondary};
  border-radius: ${theme.borderRadius.lg};
  border: 1px solid ${theme.colors.border.light};
  overflow: hidden;

  svg {
    cursor: grab;
    &:active {
      cursor: grabbing;
    }
  }
`;

const Legend = styled.div`
  display: flex;
  gap: ${theme.spacing[4]};
  padding: ${theme.spacing[2]} ${theme.spacing[3]};
  border-top: 1px solid ${theme.colors.border.light};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.ink.light};
`;

const LegendItem = styled.div`
  display: flex;
  align-items: center;
  gap: ${theme.spacing[1]};
`;

const LegendDot = styled.span<{ $color: string }>`
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: ${(p) => p.$color};
`;

function getNodeColor(node: NetworkNode): string {
  if (node.status) {
    return theme.colors.status[node.status];
  }
  switch (node.type) {
    case "hypothesis":
      return theme.colors.ink.graphite;
    case "evidence":
      return theme.colors.ink.pencil;
    case "reflection":
      return theme.colors.ink.light;
    default:
      return theme.colors.status.unverified;
  }
}

function getLinkColor(type: NetworkLink["type"]): string {
  switch (type) {
    case "supports":
      return theme.colors.status.supported;
    case "contradicts":
      return theme.colors.status.contradicted;
    case "questions":
      return theme.colors.status.questioned;
    default:
      return theme.colors.ink.light;
  }
}

export const AssumptionNetwork: React.FC<AssumptionNetworkProps> = ({
  nodes,
  links,
  onNodeClick,
  highlightedNodeId,
}) => {
  const renderNetwork = useCallback(
    (
      svg: d3.Selection<SVGSVGElement, unknown, null, undefined>,
      width: number,
      height: number
    ) => {
      if (nodes.length === 0) return;

      // Create node and link copies for D3
      const nodeData: SimulationNode[] = nodes.map((d) => ({ ...d }));
      const linkData = links.map((d) => ({ ...d }));

      // Define arrow markers
      const defs = svg.append("defs");

      ["supports", "contradicts", "questions", "derives"].forEach((type) => {
        defs
          .append("marker")
          .attr("id", `arrow-${type}`)
          .attr("viewBox", "0 -5 10 10")
          .attr("refX", 20)
          .attr("refY", 0)
          .attr("markerWidth", 6)
          .attr("markerHeight", 6)
          .attr("orient", "auto")
          .append("path")
          .attr("fill", getLinkColor(type as NetworkLink["type"]))
          .attr("d", "M0,-5L10,0L0,5");
      });

      // Create force simulation
      const simulation = d3
        .forceSimulation<SimulationNode>(nodeData)
        .force(
          "link",
          d3
            .forceLink(linkData)
            .id((d: d3.SimulationNodeDatum) => (d as SimulationNode).id)
            .distance(80)
        )
        .force("charge", d3.forceManyBody().strength(-200))
        .force("center", d3.forceCenter(width / 2, height / 2))
        .force("collision", d3.forceCollide().radius(30));

      // Create container group
      const g = svg.append("g");

      // Zoom behavior
      const zoom = d3
        .zoom<SVGSVGElement, unknown>()
        .scaleExtent([0.5, 3])
        .on("zoom", (event) => {
          g.attr("transform", event.transform);
        });

      svg.call(zoom);

      // Links
      const link = g
        .append("g")
        .attr("class", "links")
        .selectAll("line")
        .data(linkData)
        .join("line")
        .attr("stroke", (d) => getLinkColor(d.type))
        .attr("stroke-width", 1.5)
        .attr("stroke-opacity", 0.6)
        .attr("marker-end", (d) => `url(#arrow-${d.type})`);

      // Nodes
      const node = g
        .append("g")
        .attr("class", "nodes")
        .selectAll<SVGGElement, SimulationNode>("g")
        .data(nodeData)
        .join("g")
        .attr("cursor", "pointer")
        .call(
          d3
            .drag<SVGGElement, SimulationNode>()
            .on("start", (event, d) => {
              if (!event.active) simulation.alphaTarget(0.3).restart();
              d.fx = d.x;
              d.fy = d.y;
            })
            .on("drag", (event, d) => {
              d.fx = event.x;
              d.fy = event.y;
            })
            .on("end", (event, d) => {
              if (!event.active) simulation.alphaTarget(0);
              d.fx = null;
              d.fy = null;
            })
        );

      // Node circles
      node
        .append("circle")
        .attr("r", (d) => (d.id === highlightedNodeId ? 14 : 10))
        .attr("fill", getNodeColor)
        .attr("stroke", (d) =>
          d.id === highlightedNodeId ? theme.colors.ink.black : theme.colors.paper.white
        )
        .attr("stroke-width", (d) => (d.id === highlightedNodeId ? 3 : 2));

      // Node type icons
      node
        .append("text")
        .attr("text-anchor", "middle")
        .attr("dominant-baseline", "central")
        .attr("font-size", "10px")
        .attr("fill", theme.colors.paper.white)
        .attr("pointer-events", "none")
        .text((d) => {
          switch (d.type) {
            case "assumption":
              return "A";
            case "hypothesis":
              return "H";
            case "evidence":
              return "E";
            case "reflection":
              return "R";
            default:
              return "";
          }
        });

      // Labels
      node
        .append("text")
        .attr("x", 0)
        .attr("y", 22)
        .attr("text-anchor", "middle")
        .attr("font-family", theme.fonts.body)
        .attr("font-size", "11px")
        .attr("fill", theme.colors.ink.pencil)
        .attr("pointer-events", "none")
        .text((d) =>
          d.label.length > 20 ? d.label.substring(0, 17) + "..." : d.label
        );

      // Click handler
      if (onNodeClick) {
        node.on("click", (_, d) => {
          const originalNode = nodes.find((n) => n.id === d.id);
          if (originalNode) {
            onNodeClick(originalNode);
          }
        });
      }

      // Hover effects
      node
        .on("mouseenter", function () {
          d3.select(this).select("circle").transition().duration(150).attr("r", 14);
        })
        .on("mouseleave", function (_, d) {
          d3.select(this)
            .select("circle")
            .transition()
            .duration(150)
            .attr("r", d.id === highlightedNodeId ? 14 : 10);
        });

      // Update positions on tick
      simulation.on("tick", () => {
        link
          .attr("x1", (d) => (d.source as d3.SimulationNodeDatum).x ?? 0)
          .attr("y1", (d) => (d.source as d3.SimulationNodeDatum).y ?? 0)
          .attr("x2", (d) => (d.target as d3.SimulationNodeDatum).x ?? 0)
          .attr("y2", (d) => (d.target as d3.SimulationNodeDatum).y ?? 0);

        node.attr("transform", (d) => `translate(${d.x ?? 0}, ${d.y ?? 0})`);
      });

      // Return cleanup function
      return () => {
        simulation.stop();
      };
    },
    [nodes, links, onNodeClick, highlightedNodeId]
  );

  return (
    <NetworkWrapper>
      <D3Container render={renderNetwork} deps={[nodes, links, highlightedNodeId]} minHeight={300} />
      <Legend>
        <LegendItem>
          <LegendDot $color={theme.colors.status.unverified} />
          <span>Unverified</span>
        </LegendItem>
        <LegendItem>
          <LegendDot $color={theme.colors.status.supported} />
          <span>Supported</span>
        </LegendItem>
        <LegendItem>
          <LegendDot $color={theme.colors.status.contradicted} />
          <span>Contradicted</span>
        </LegendItem>
        <LegendItem>
          <LegendDot $color={theme.colors.status.questioned} />
          <span>Questioned</span>
        </LegendItem>
      </Legend>
    </NetworkWrapper>
  );
};

export default AssumptionNetwork;
