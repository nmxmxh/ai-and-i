/**
 * CSI Gauge - Cognitive Sustainability Index visualization
 *
 * A circular gauge showing the user's CSI score with animated arc.
 * Uses D3 for the arc generation and stroke-dasharray animation.
 */

import * as d3 from "d3";
import { motion } from "framer-motion";
import React, { useCallback } from "react";
import styled from "styled-components";

import { EASING, TIMING } from "../../styles/motion";
import { theme } from "../../styles/theme";
import { D3Container } from "../ui/D3Container";

interface CSIGaugeProps {
  /** CSI score (0-100) */
  score: number;
  /** Previous score for delta display */
  previousScore?: number;
  /** Size variant */
  size?: "sm" | "md" | "lg";
  /** Show delta badge */
  showDelta?: boolean;
}

const GaugeWrapper = styled.div<{ $size: string }>`
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: ${theme.spacing[2]};

  --gauge-size: ${(p) =>
    p.$size === "sm" ? "120px" : p.$size === "lg" ? "240px" : "180px"};
`;

const ScoreDisplay = styled.div`
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
`;

const ScoreValue = styled(motion.span)`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes["3xl"]};
  font-weight: ${theme.fontWeights.bold};
  color: ${theme.colors.ink.deep};
  display: block;
  font-variant-numeric: tabular-nums;
`;

const ScoreLabel = styled.span`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.xs};
  font-weight: ${theme.fontWeights.medium};
  color: ${theme.colors.ink.light};
  text-transform: uppercase;
  letter-spacing: 0.1em;
`;

const DeltaBadge = styled(motion.div)<{ $positive: boolean }>`
  position: absolute;
  top: 8px;
  right: 8px;
  padding: ${theme.spacing[1]} ${theme.spacing[2]};
  border-radius: ${theme.borderRadius.full};
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  font-weight: ${theme.fontWeights.semibold};
  background: ${(p) =>
    p.$positive ? theme.colors.status.supported : theme.colors.status.contradicted};
  color: ${theme.colors.paper.white};
`;

function getScoreColor(score: number): string {
  if (score >= 75) return theme.colors.status.supported;
  if (score >= 50) return theme.colors.status.unverified;
  if (score >= 25) return theme.colors.status.questioned;
  return theme.colors.status.contradicted;
}

export const CSIGauge: React.FC<CSIGaugeProps> = ({
  score,
  previousScore,
  size = "md",
  showDelta = true,
}) => {
  const delta = previousScore !== undefined ? score - previousScore : 0;
  const gaugeSize = size === "sm" ? 120 : size === "lg" ? 240 : 180;

  const renderGauge = useCallback(
    (
      svg: d3.Selection<SVGSVGElement, unknown, null, undefined>,
      width: number,
      height: number
    ) => {
      const centerX = width / 2;
      const centerY = height / 2;
      const radius = Math.min(width, height) / 2 - 16;
      const strokeWidth = size === "sm" ? 8 : size === "lg" ? 16 : 12;

      // Arc generator
      const arc = d3
        .arc<{ startAngle: number; endAngle: number }>()
        .innerRadius(radius - strokeWidth)
        .outerRadius(radius)
        .startAngle(-Math.PI * 0.75)
        .cornerRadius(strokeWidth / 2);

      const g = svg.append("g").attr("transform", `translate(${centerX}, ${centerY})`);

      // Background arc
      g.append("path")
        .datum({ startAngle: -Math.PI * 0.75, endAngle: Math.PI * 0.75 })
        .attr("d", arc)
        .attr("fill", theme.colors.border.light);

      // Score arc with animation
      const scoreAngle = -Math.PI * 0.75 + (Math.PI * 1.5 * score) / 100;
      const scorePath = g
        .append("path")
        .datum({ startAngle: -Math.PI * 0.75, endAngle: -Math.PI * 0.75 })
        .attr("d", arc)
        .attr("fill", getScoreColor(score));

      // Animate the arc
      scorePath
        .transition()
        .duration(TIMING.EMPHASIS * 2)
        .ease(d3.easeCubicOut)
        .attrTween("d", function () {
          const interpolate = d3.interpolate(-Math.PI * 0.75, scoreAngle);
          return function (t: number) {
            return arc({ startAngle: -Math.PI * 0.75, endAngle: interpolate(t) }) || "";
          };
        });

      // Tick marks
      const tickAngles = [0, 25, 50, 75, 100].map(
        (v) => -Math.PI * 0.75 + (Math.PI * 1.5 * v) / 100
      );

      tickAngles.forEach((angle, i) => {
        const tickRadius = radius + 4;
        const tickLength = i === 0 || i === 4 ? 8 : 4;
        const x1 = Math.cos(angle) * tickRadius;
        const y1 = Math.sin(angle) * tickRadius;
        const x2 = Math.cos(angle) * (tickRadius + tickLength);
        const y2 = Math.sin(angle) * (tickRadius + tickLength);

        g.append("line")
          .attr("x1", x1)
          .attr("y1", y1)
          .attr("x2", x2)
          .attr("y2", y2)
          .attr("stroke", theme.colors.ink.light)
          .attr("stroke-width", 1.5)
          .attr("stroke-linecap", "round");
      });
    },
    [score, size]
  );

  return (
    <GaugeWrapper $size={size}>
      <D3Container
        render={renderGauge}
        deps={[score]}
        minHeight={gaugeSize}
        aspectRatio={1}
      />
      <ScoreDisplay>
        <ScoreValue
          key={score}
          initial={{ opacity: 0, y: 10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: TIMING.STANDARD / 1000, ease: EASING.standard }}
        >
          {Math.round(score)}
        </ScoreValue>
        <ScoreLabel>CSI Score</ScoreLabel>
      </ScoreDisplay>
      {showDelta && delta !== 0 && (
        <DeltaBadge
          $positive={delta > 0}
          initial={{ opacity: 0, scale: 0.8 }}
          animate={{ opacity: 1, scale: 1 }}
          transition={{ delay: 0.5, duration: TIMING.STANDARD / 1000 }}
        >
          {delta > 0 ? "+" : ""}
          {delta.toFixed(1)}
        </DeltaBadge>
      )}
    </GaugeWrapper>
  );
};

export default CSIGauge;
