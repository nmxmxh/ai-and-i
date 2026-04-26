/**
 * D3Container - High-performance D3 wrapper component
 *
 * Following inos_v1 patterns:
 * - React.memo stability to prevent parent re-renders
 * - ResizeObserver for responsive sizing
 * - Proper cleanup of D3 timers/transitions
 */

import * as d3 from "d3";
import React, { useCallback, useEffect, useRef, useState } from "react";
import styled from "styled-components";

interface D3ContainerProps {
  /** Render callback receives svg selection, width, height */
  render: (
    svg: d3.Selection<SVGSVGElement, unknown, null, undefined>,
    width: number,
    height: number
  ) => (() => void) | void;
  /** Dependencies that trigger re-render */
  deps?: unknown[];
  /** Minimum height */
  minHeight?: number;
  /** Aspect ratio (height = width / aspectRatio) */
  aspectRatio?: number;
  /** Custom className */
  className?: string;
}

const Container = styled.div`
  width: 100%;
  min-height: var(--min-height, 200px);

  svg {
    display: block;
    width: 100%;
    height: 100%;
  }
`;

export const D3Container = React.memo(function D3Container({
  render,
  deps = [],
  minHeight = 200,
  aspectRatio,
  className,
}: D3ContainerProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const svgRef = useRef<SVGSVGElement>(null);
  const cleanupRef = useRef<(() => void) | void>();
  const [dimensions, setDimensions] = useState({ width: 0, height: 0 });

  // Handle resize
  useEffect(() => {
    if (!containerRef.current) return;

    const resizeObserver = new ResizeObserver((entries) => {
      for (const entry of entries) {
        const width = entry.contentRect.width;
        if (width > 0) {
          const height = aspectRatio
            ? width / aspectRatio
            : Math.max(minHeight, entry.contentRect.height);
          setDimensions({ width, height });
        }
      }
    });

    resizeObserver.observe(containerRef.current);
    return () => resizeObserver.disconnect();
  }, [aspectRatio, minHeight]);

  // Render D3
  const renderD3 = useCallback(() => {
    if (!svgRef.current || dimensions.width === 0) return;

    const svg = d3.select(svgRef.current);

    // Cleanup previous render
    if (cleanupRef.current) {
      cleanupRef.current();
    }
    svg.selectAll("*").interrupt();
    svg.selectAll("*").remove();

    // Set viewBox
    svg.attr("viewBox", `0 0 ${dimensions.width} ${dimensions.height}`);

    // Run render callback
    cleanupRef.current = render(svg, dimensions.width, dimensions.height);
  }, [dimensions.width, dimensions.height, render]);

  // Re-render when dimensions or deps change
  useEffect(() => {
    renderD3();

    return () => {
      if (cleanupRef.current) {
        cleanupRef.current();
      }
      if (svgRef.current) {
        d3.select(svgRef.current).selectAll("*").interrupt();
      }
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [renderD3, ...deps]);

  return (
    <Container
      ref={containerRef}
      className={className}
      style={{ "--min-height": `${minHeight}px` } as React.CSSProperties}
    >
      <svg
        ref={svgRef}
        style={{ height: dimensions.height || minHeight }}
        preserveAspectRatio="xMidYMid meet"
      />
    </Container>
  );
});

export default D3Container;
