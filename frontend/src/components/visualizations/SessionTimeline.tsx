/**
 * SessionTimeline - D3 timeline visualization
 *
 * Shows session entries over time with entry type markers.
 * Animated path reveal with staggered markers.
 */

import * as d3 from "d3";
import React, { useCallback } from "react";
import styled from "styled-components";

import { theme, EntryType } from "../../styles/theme";
import { TIMING } from "../../styles/motion";
import { D3Container } from "../ui/D3Container";

interface TimelineEntry {
  id: string;
  timestamp: Date;
  type: EntryType;
  label: string;
}

interface SessionTimelineProps {
  entries: TimelineEntry[];
  onEntryClick?: (entry: TimelineEntry) => void;
  /** Highlight specific entry */
  highlightedEntryId?: string;
}

const TimelineWrapper = styled.div`
  background: ${theme.colors.background.elevated};
  border-radius: ${theme.borderRadius.lg};
  border: 1px solid ${theme.colors.border.light};
  padding: ${theme.spacing[4]};
`;

const Title = styled.h3`
  font-family: ${theme.fonts.heading};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.semibold};
  color: ${theme.colors.ink.graphite};
  margin: 0 0 ${theme.spacing[3]} 0;
  text-transform: uppercase;
  letter-spacing: 0.05em;
`;

function getEntryColor(type: EntryType): string {
  switch (type) {
    case "baseline":
      return theme.colors.ink.deep;
    case "hypothesis":
      return theme.colors.ink.graphite;
    case "assumption":
      return theme.colors.status.unverified;
    case "ai_prompt":
      return theme.colors.ink.pencil;
    case "ai_response":
      return theme.colors.ink.light;
    case "challenge":
      return theme.colors.status.questioned;
    case "reflection":
      return theme.colors.ink.graphite;
    case "revision":
      return theme.colors.status.supported;
    case "synthesis":
      return theme.colors.ink.black;
    default:
      return theme.colors.ink.pencil;
  }
}

export const SessionTimeline: React.FC<SessionTimelineProps> = ({
  entries,
  onEntryClick,
  highlightedEntryId,
}) => {
  const renderTimeline = useCallback(
    (
      svg: d3.Selection<SVGSVGElement, unknown, null, undefined>,
      width: number,
      height: number
    ) => {
      // Filter out invalid entries
      const validEntries = entries.filter(e => e && e.type && e.timestamp);
      if (validEntries.length === 0) return;

      const margin = { top: 20, right: 20, bottom: 30, left: 20 };
      const innerWidth = width - margin.left - margin.right;
      const innerHeight = height - margin.top - margin.bottom;

      // Time scale
      const timeExtent = d3.extent(validEntries, (d) => d.timestamp) as [Date, Date];
      const xScale = d3
        .scaleTime()
        .domain(timeExtent)
        .range([0, innerWidth]);

      // Main group
      const g = svg
        .append("g")
        .attr("transform", `translate(${margin.left}, ${margin.top})`);

      // Background grid
      const gridGroup = g.append("g").attr("class", "grid");

      const ticks = xScale.ticks(6);
      ticks.forEach((tick) => {
        gridGroup
          .append("line")
          .attr("x1", xScale(tick))
          .attr("x2", xScale(tick))
          .attr("y1", 0)
          .attr("y2", innerHeight)
          .attr("stroke", theme.colors.border.light)
          .attr("stroke-width", 1)
          .attr("stroke-dasharray", "2,4");
      });

      // Timeline path
      const lineY = innerHeight / 2;
      const pathData = `M 0 ${lineY} L ${innerWidth} ${lineY}`;

      const path = g
        .append("path")
        .attr("d", pathData)
        .attr("fill", "none")
        .attr("stroke", theme.colors.ink.light)
        .attr("stroke-width", 2);

      // Animate path drawing
      const totalLength = path.node()?.getTotalLength() || innerWidth;
      path
        .attr("stroke-dasharray", `${totalLength} ${totalLength}`)
        .attr("stroke-dashoffset", totalLength)
        .transition()
        .duration(TIMING.EMPHASIS)
        .ease(d3.easeCubicInOut)
        .attr("stroke-dashoffset", 0);

      // Entry markers
      const markers = g
        .append("g")
        .attr("class", "markers")
        .selectAll("g")
        .data(validEntries)
        .join("g")
        .attr("transform", (d) => `translate(${xScale(d.timestamp)}, ${lineY})`)
        .attr("cursor", "pointer");

      // Marker circles
      markers
        .append("circle")
        .attr("r", 0)
        .attr("fill", (d) => getEntryColor(d.type || "reflection"))
        .attr("stroke", (d) =>
          d.id === highlightedEntryId
            ? theme.colors.ink.black
            : theme.colors.paper.white
        )
        .attr("stroke-width", 2)
        .transition()
        .delay((_, i) => TIMING.EMPHASIS + i * 50)
        .duration(TIMING.STANDARD)
        .ease(d3.easeBackOut.overshoot(1.5))
        .attr("r", (d) => (d.id === highlightedEntryId ? 10 : 7));

      // Entry type labels
      markers
        .append("text")
        .attr("y", -16)
        .attr("text-anchor", "middle")
        .attr("font-family", theme.fonts.mono)
        .attr("font-size", "9px")
        .attr("fill", theme.colors.ink.pencil)
        .attr("opacity", 0)
        .text((d) => d.type ? d.type.charAt(0).toUpperCase() : "?")
        .transition()
        .delay((_, i) => TIMING.EMPHASIS + i * 50 + 100)
        .duration(TIMING.STANDARD)
        .attr("opacity", 1);

      // Tooltips on hover
      markers
        .on("mouseenter", function (_, d) {
          d3.select(this)
            .select("circle")
            .transition()
            .duration(TIMING.MICRO)
            .attr("r", 12);

          // Show tooltip
          const tooltip = g
            .append("g")
            .attr("class", "tooltip")
            .attr(
              "transform",
              `translate(${xScale(d.timestamp)}, ${lineY - 40})`
            );

          const textBg = tooltip
            .append("rect")
            .attr("fill", theme.colors.ink.deep)
            .attr("rx", 4)
            .attr("ry", 4);

          const text = tooltip
            .append("text")
            .attr("text-anchor", "middle")
            .attr("font-family", theme.fonts.body)
            .attr("font-size", "11px")
            .attr("fill", theme.colors.paper.white)
            .attr("y", 4)
            .text(d.label.length > 25 ? d.label.substring(0, 22) + "..." : d.label);

          const bbox = text.node()?.getBBox();
          if (bbox) {
            textBg
              .attr("x", bbox.x - 8)
              .attr("y", bbox.y - 4)
              .attr("width", bbox.width + 16)
              .attr("height", bbox.height + 8);
          }
        })
        .on("mouseleave", function (_, d) {
          d3.select(this)
            .select("circle")
            .transition()
            .duration(TIMING.MICRO)
            .attr("r", d.id === highlightedEntryId ? 10 : 7);

          g.select(".tooltip").remove();
        });

      // Click handler
      if (onEntryClick) {
        markers.on("click", (_, d) => {
          onEntryClick(d);
        });
      }

      // Time axis
      const timeFormat = d3.timeFormat("%H:%M");
      const axisGroup = g
        .append("g")
        .attr("transform", `translate(0, ${innerHeight + 10})`);

      ticks.forEach((tick) => {
        axisGroup
          .append("text")
          .attr("x", xScale(tick))
          .attr("y", 0)
          .attr("text-anchor", "middle")
          .attr("font-family", theme.fonts.mono)
          .attr("font-size", "10px")
          .attr("fill", theme.colors.ink.light)
          .text(timeFormat(tick));
      });
    },
    [entries, onEntryClick, highlightedEntryId]
  );

  if (entries.length === 0) {
    return (
      <TimelineWrapper>
        <Title>Session Timeline</Title>
        <div
          style={{
            height: 100,
            display: "flex",
            alignItems: "center",
            justifyContent: "center",
            color: theme.colors.ink.light,
            fontFamily: theme.fonts.body,
            fontSize: theme.fontSizes.sm,
          }}
        >
          No entries yet
        </div>
      </TimelineWrapper>
    );
  }

  return (
    <TimelineWrapper>
      <Title>Session Timeline</Title>
      <D3Container
        render={renderTimeline}
        deps={[entries, highlightedEntryId]}
        minHeight={120}
      />
    </TimelineWrapper>
  );
};

export default SessionTimeline;
