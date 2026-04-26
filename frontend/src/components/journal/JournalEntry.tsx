/**
 * JournalEntry - Core entry display component
 *
 * Renders different entry types with appropriate styling and animations.
 * Uses ink reveal animation for appearing entries.
 */

import { motion, AnimatePresence } from "framer-motion";
import React from "react";
import styled from "styled-components";

import { INK_REVEAL_VARIANTS, STATUS_CHANGE_VARIANTS } from "../../styles/motion";
import { theme, EntryType, AssumptionStatus } from "../../styles/theme";

interface JournalEntryData {
  id: string;
  publicId: string;
  type: EntryType;
  content: string;
  assumptionStatus?: AssumptionStatus;
  confidenceBefore?: number;
  confidenceAfter?: number;
  wasChallenged?: boolean;
  modelId?: string;
  createdAt: Date;
}

interface JournalEntryProps {
  entry: JournalEntryData;
  isSelected?: boolean;
  onSelect?: () => void;
  onStatusChange?: (status: AssumptionStatus) => void;
}

const EntryWrapper = styled(motion.article)<{ $type: EntryType; $selected: boolean }>`
  position: relative;
  padding: ${theme.spacing[4]};
  margin-bottom: ${theme.spacing[3]};
  background: ${theme.colors.background.elevated};
  border-radius: ${theme.borderRadius.lg};
  border: 1px solid ${(p) =>
    p.$selected ? theme.colors.ink.graphite : theme.colors.border.light};
  box-shadow: ${(p) => (p.$selected ? theme.shadows.card : theme.shadows.paper)};
  transition: border-color ${theme.transitions.base}, box-shadow ${theme.transitions.base};
  cursor: pointer;

  &:hover {
    border-color: ${theme.colors.border.medium};
  }

  /* Entry type indicator */
  &::before {
    content: "";
    position: absolute;
    left: 0;
    top: ${theme.spacing[3]};
    bottom: ${theme.spacing[3]};
    width: 3px;
    border-radius: 0 2px 2px 0;
    background: ${(p) => getTypeColor(p.$type)};
  }
`;

const EntryHeader = styled.div`
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: ${theme.spacing[2]};
`;

const EntryTypeLabel = styled.span<{ $type: EntryType }>`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  font-weight: ${theme.fontWeights.semibold};
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: ${(p) => getTypeColor(p.$type)};
`;

const EntryTime = styled.time`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.ink.light};
`;

const EntryContent = styled.div<{ $type: EntryType }>`
  font-family: ${(p) =>
    p.$type === "ai_response" || p.$type === "ai_prompt"
      ? theme.fonts.body
      : theme.fonts.journal};
  font-size: ${theme.fontSizes.base};
  line-height: ${theme.lineHeights.relaxed};
  color: ${theme.colors.ink.deep};
  white-space: pre-wrap;

  ${(p) =>
    (p.$type === "ai_response" || p.$type === "ai_prompt") &&
    `
    background: ${theme.colors.background.secondary};
    padding: ${theme.spacing[3]};
    border-radius: ${theme.borderRadius.md};
    font-size: ${theme.fontSizes.sm};
  `}
`;

const StatusBadge = styled(motion.span)<{ $status: AssumptionStatus }>`
  display: inline-flex;
  align-items: center;
  gap: ${theme.spacing[1]};
  padding: ${theme.spacing[1]} ${theme.spacing[2]};
  border-radius: ${theme.borderRadius.full};
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  font-weight: ${theme.fontWeights.medium};
  text-transform: uppercase;
  letter-spacing: 0.05em;
  background: ${(p) => getStatusBackground(p.$status)};
  color: ${(p) => theme.colors.status[p.$status]};
`;

const ConfidenceIndicator = styled.div`
  display: flex;
  align-items: center;
  gap: ${theme.spacing[2]};
  margin-top: ${theme.spacing[2]};
  padding-top: ${theme.spacing[2]};
  border-top: 1px solid ${theme.colors.border.light};
`;

const ConfidenceBar = styled.div<{ $value: number }>`
  flex: 1;
  height: 4px;
  background: ${theme.colors.border.light};
  border-radius: ${theme.borderRadius.full};
  overflow: hidden;

  &::after {
    content: "";
    display: block;
    height: 100%;
    width: ${(p) => p.$value * 100}%;
    background: ${theme.colors.ink.graphite};
    transition: width ${theme.transitions.status};
  }
`;

const ConfidenceLabel = styled.span`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.ink.light};
  min-width: 40px;
`;

const ModelBadge = styled.span`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.ink.light};
  background: ${theme.colors.background.secondary};
  padding: ${theme.spacing[1]} ${theme.spacing[2]};
  border-radius: ${theme.borderRadius.sm};
`;

const ChallengedBadge = styled.span`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.status.questioned};
  display: flex;
  align-items: center;
  gap: ${theme.spacing[1]};
`;

function getTypeColor(type: EntryType): string {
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

function getStatusBackground(status: AssumptionStatus): string {
  const colors = {
    unverified: "rgba(212, 165, 116, 0.15)",
    supported: "rgba(122, 158, 122, 0.15)",
    contradicted: "rgba(184, 112, 112, 0.15)",
    questioned: "rgba(139, 139, 96, 0.15)",
  };
  return colors[status];
}

function formatEntryType(type: EntryType): string {
  const labels: Record<EntryType, string> = {
    baseline: "Baseline",
    hypothesis: "Hypothesis",
    assumption: "Assumption",
    ai_prompt: "To AI",
    ai_response: "AI Response",
    challenge: "Challenge",
    reflection: "Reflection",
    revision: "Revision",
    synthesis: "Synthesis",
  };
  return labels[type] || type;
}

function formatTime(date: Date | string | undefined): string {
  if (!date) return "--:--";
  const d = date instanceof Date ? date : new Date(date);
  if (isNaN(d.getTime())) return "--:--";
  return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
}

export const JournalEntry: React.FC<JournalEntryProps> = ({
  entry,
  isSelected = false,
  onSelect,
  onStatusChange: _onStatusChange,
}) => {
  const showConfidence =
    entry.confidenceBefore !== undefined || entry.confidenceAfter !== undefined;
  const showModel = entry.type === "ai_response" && entry.modelId;

  return (
    <EntryWrapper
      $type={entry.type}
      $selected={isSelected}
      variants={INK_REVEAL_VARIANTS}
      initial="initial"
      animate="animate"
      exit="exit"
      onClick={onSelect}
      layout
    >
      <EntryHeader>
        <div style={{ display: "flex", alignItems: "center", gap: theme.spacing[2] }}>
          <EntryTypeLabel $type={entry.type}>{formatEntryType(entry.type)}</EntryTypeLabel>
          {entry.assumptionStatus && (
            <AnimatePresence mode="wait">
              <StatusBadge
                key={entry.assumptionStatus}
                $status={entry.assumptionStatus}
                variants={STATUS_CHANGE_VARIANTS}
                initial="initial"
                animate="animate"
              >
                {entry.assumptionStatus}
              </StatusBadge>
            </AnimatePresence>
          )}
          {entry.wasChallenged && (
            <ChallengedBadge>
              <svg width="12" height="12" viewBox="0 0 16 16" fill="currentColor">
                <path d="M8 4a4 4 0 100 8 4 4 0 000-8zm0 10v2" />
              </svg>
              Challenged
            </ChallengedBadge>
          )}
        </div>
        <div style={{ display: "flex", alignItems: "center", gap: theme.spacing[2] }}>
          {showModel && <ModelBadge>{entry.modelId}</ModelBadge>}
          <EntryTime dateTime={entry.createdAt instanceof Date && !isNaN(entry.createdAt.getTime()) ? entry.createdAt.toISOString() : ""}>
            {formatTime(entry.createdAt)}
          </EntryTime>
        </div>
      </EntryHeader>

      <EntryContent $type={entry.type}>{entry.content}</EntryContent>

      {showConfidence && (
        <ConfidenceIndicator>
          <ConfidenceLabel>Confidence</ConfidenceLabel>
          <ConfidenceBar $value={entry.confidenceAfter ?? entry.confidenceBefore ?? 0.5} />
          <ConfidenceLabel>
            {Math.round((entry.confidenceAfter ?? entry.confidenceBefore ?? 0.5) * 100)}%
          </ConfidenceLabel>
        </ConfidenceIndicator>
      )}
    </EntryWrapper>
  );
};

export default JournalEntry;
