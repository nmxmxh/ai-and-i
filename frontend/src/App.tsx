/**
 * AI&I - Main Application
 *
 * Cognitive Journal for Human-AI Collaboration
 */

import { AnimatePresence, motion } from "framer-motion";
import React, { useEffect, useState, useCallback } from "react";
import { BrowserRouter, Routes, Route, Navigate } from "react-router-dom";
import styled from "styled-components";

import {
  sessionsAPI,
  entriesAPI,
  aiAPI,
  userAPI,
  transformSession,
  transformEntry,
  transformUser,
  APIError,
} from "./api";
import { JournalEntry } from "./components/journal";
import { CSIGauge, SessionTimeline, AssumptionNetwork } from "./components/visualizations";
import { Landing } from "./pages/Landing";
import { Login, Register } from "./pages/Auth";
import { GlobalStyles } from "./styles/GlobalStyles";
import { PAGE_VARIANTS, STAGGER_CONTAINER_VARIANTS, STAGGER_CHILD_VARIANTS } from "./styles/motion";
import { theme } from "./styles/theme";
import { useJournalStore, Entry, Session } from "./store";

// ═══════════════════════════════════════════════════════════════════════════════
// LAYOUT COMPONENTS
// ═══════════════════════════════════════════════════════════════════════════════

const AppContainer = styled.div`
  display: grid;
  grid-template-columns: 280px 1fr 320px;
  grid-template-rows: 64px 1fr;
  grid-template-areas:
    "header header header"
    "sidebar main aside";
  min-height: 100vh;
  background: ${theme.colors.background.primary};

  @media (max-width: ${theme.breakpoints.lg}) {
    grid-template-columns: 1fr;
    grid-template-areas:
      "header"
      "main";
  }
`;

const Header = styled.header`
  grid-area: header;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 ${theme.spacing[6]};
  background: ${theme.colors.background.elevated};
  border-bottom: 1px solid ${theme.colors.border.light};
`;

const Logo = styled.h1`
  font-family: ${theme.fonts.heading};
  font-size: ${theme.fontSizes.xl};
  font-weight: ${theme.fontWeights.bold};
  color: ${theme.colors.ink.black};
  display: flex;
  align-items: center;
  gap: ${theme.spacing[2]};
`;

const LogoIcon = styled.svg`
  width: 28px;
  height: 28px;
`;

const UserInfo = styled.div`
  display: flex;
  align-items: center;
  gap: ${theme.spacing[3]};
`;

const UserName = styled.span`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  color: ${theme.colors.ink.graphite};
`;

const LogoutButton = styled.button`
  padding: ${theme.spacing[2]} ${theme.spacing[3]};
  background: transparent;
  border: 1px solid ${theme.colors.border.medium};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.ink.pencil};
  cursor: pointer;
  transition: all ${theme.transitions.fast};

  &:hover {
    background: ${theme.colors.background.secondary};
    color: ${theme.colors.ink.deep};
  }
`;

const Sidebar = styled.aside`
  grid-area: sidebar;
  padding: ${theme.spacing[4]};
  background: ${theme.colors.background.secondary};
  border-right: 1px solid ${theme.colors.border.light};
  overflow-y: auto;

  @media (max-width: ${theme.breakpoints.lg}) {
    display: none;
  }
`;

const Main = styled(motion.main)`
  grid-area: main;
  padding: ${theme.spacing[6]};
  overflow-y: auto;
`;

const RightPanel = styled.aside`
  grid-area: aside;
  padding: ${theme.spacing[4]};
  background: ${theme.colors.background.secondary};
  border-left: 1px solid ${theme.colors.border.light};
  overflow-y: auto;

  @media (max-width: ${theme.breakpoints.lg}) {
    display: none;
  }
`;

const SectionTitle = styled.h2`
  font-family: ${theme.fonts.heading};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.semibold};
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: ${theme.colors.ink.light};
  margin-bottom: ${theme.spacing[3]};
`;

const SessionCard = styled(motion.button)<{ $active: boolean }>`
  width: 100%;
  text-align: left;
  padding: ${theme.spacing[3]};
  margin-bottom: ${theme.spacing[2]};
  background: ${(p) =>
    p.$active ? theme.colors.background.elevated : "transparent"};
  border: 1px solid ${(p) =>
    p.$active ? theme.colors.border.medium : "transparent"};
  border-radius: ${theme.borderRadius.lg};
  cursor: pointer;
  transition: all ${theme.transitions.fast};

  &:hover {
    background: ${theme.colors.background.elevated};
  }
`;

const SessionTitle = styled.h3`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.semibold};
  color: ${theme.colors.ink.deep};
  margin-bottom: ${theme.spacing[1]};
`;

const SessionMeta = styled.p`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.ink.light};
`;

const EntriesList = styled(motion.div)`
  max-width: 720px;
  margin: 0 auto;
`;

const EmptyState = styled.div`
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 300px;
  text-align: center;
  color: ${theme.colors.ink.light};
`;

const EmptyIcon = styled.svg`
  width: 64px;
  height: 64px;
  margin-bottom: ${theme.spacing[4]};
  opacity: 0.5;
`;

const NewSessionButton = styled(motion.button)`
  width: 100%;
  padding: ${theme.spacing[3]};
  margin-bottom: ${theme.spacing[4]};
  background: ${theme.colors.ink.deep};
  color: ${theme.colors.background.primary};
  border: none;
  border-radius: ${theme.borderRadius.lg};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.semibold};
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: ${theme.spacing[2]};

  &:hover {
    background: ${theme.colors.ink.black};
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;

const Modal = styled(motion.div)`
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
`;

const ModalContent = styled(motion.div)`
  background: ${theme.colors.background.elevated};
  border-radius: ${theme.borderRadius.xl};
  padding: ${theme.spacing[6]};
  width: 100%;
  max-width: 480px;
  box-shadow: ${theme.shadows.lg};
`;

const ModalTitle = styled.h2`
  font-family: ${theme.fonts.heading};
  font-size: ${theme.fontSizes.xl};
  font-weight: ${theme.fontWeights.bold};
  color: ${theme.colors.ink.deep};
  margin-bottom: ${theme.spacing[4]};
`;

const FormGroup = styled.div`
  margin-bottom: ${theme.spacing[4]};
`;

const Label = styled.label`
  display: block;
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.medium};
  color: ${theme.colors.ink.graphite};
  margin-bottom: ${theme.spacing[2]};
`;

const Input = styled.input`
  width: 100%;
  padding: ${theme.spacing[3]};
  background: ${theme.colors.background.primary};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.base};
  color: ${theme.colors.ink.deep};

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
  }
`;

const TextArea = styled.textarea`
  width: 100%;
  padding: ${theme.spacing[3]};
  background: ${theme.colors.background.primary};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.journal};
  font-size: ${theme.fontSizes.base};
  color: ${theme.colors.ink.deep};
  resize: vertical;
  min-height: 100px;

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
  }
`;

const Select = styled.select`
  width: 100%;
  padding: ${theme.spacing[3]};
  background: ${theme.colors.background.primary};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.base};
  color: ${theme.colors.ink.deep};
  cursor: pointer;

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
  }
`;

const ButtonGroup = styled.div`
  display: flex;
  gap: ${theme.spacing[3]};
  justify-content: flex-end;
  margin-top: ${theme.spacing[5]};
`;

const Button = styled.button<{ $variant?: "primary" | "secondary" }>`
  padding: ${theme.spacing[2]} ${theme.spacing[4]};
  background: ${(p) =>
    p.$variant === "primary" ? theme.colors.ink.deep : "transparent"};
  color: ${(p) =>
    p.$variant === "primary" ? theme.colors.background.primary : theme.colors.ink.graphite};
  border: 1px solid ${(p) =>
    p.$variant === "primary" ? theme.colors.ink.deep : theme.colors.border.medium};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.medium};
  cursor: pointer;
  transition: all ${theme.transitions.fast};

  &:hover {
    background: ${(p) =>
      p.$variant === "primary" ? theme.colors.ink.black : theme.colors.background.secondary};
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;

const EntryInputContainer = styled.div`
  position: sticky;
  bottom: 0;
  background: ${theme.colors.background.primary};
  padding: ${theme.spacing[4]} 0;
  border-top: 1px solid ${theme.colors.border.light};
  margin-top: ${theme.spacing[4]};
`;

const EntryInputWrapper = styled.div`
  max-width: 720px;
  margin: 0 auto;
  display: flex;
  gap: ${theme.spacing[3]};
`;

const EntryInput = styled.textarea`
  flex: 1;
  padding: ${theme.spacing[3]};
  background: ${theme.colors.background.elevated};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: ${theme.borderRadius.lg};
  font-family: ${theme.fonts.journal};
  font-size: ${theme.fontSizes.base};
  color: ${theme.colors.ink.deep};
  resize: none;
  min-height: 60px;

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
  }

  &::placeholder {
    color: ${theme.colors.ink.light};
  }
`;

const SendButton = styled(motion.button)`
  padding: ${theme.spacing[3]} ${theme.spacing[4]};
  background: ${theme.colors.ink.deep};
  color: ${theme.colors.background.primary};
  border: none;
  border-radius: ${theme.borderRadius.lg};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.semibold};
  cursor: pointer;
  align-self: flex-end;

  &:hover {
    background: ${theme.colors.ink.black};
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;

const EntryTypeSelect = styled.select`
  padding: ${theme.spacing[2]} ${theme.spacing[4]};
  padding-right: ${theme.spacing[8]};
  background: ${theme.colors.background.elevated};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.medium};
  color: ${theme.colors.ink.graphite};
  cursor: pointer;
  align-self: flex-end;
  appearance: none;
  background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12'%3E%3Cpath fill='%23666' d='M3 4.5l3 3 3-3'/%3E%3C/svg%3E");
  background-repeat: no-repeat;
  background-position: right ${theme.spacing[2]} center;
  transition: border-color ${theme.transitions.base}, box-shadow ${theme.transitions.base};

  &:hover {
    border-color: ${theme.colors.ink.pencil};
  }

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
    box-shadow: 0 0 0 2px rgba(0, 0, 0, 0.05);
  }

  option {
    padding: ${theme.spacing[2]};
  }

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
  }
`;

const LoadingSpinner = styled.div`
  width: 20px;
  height: 20px;
  border: 2px solid ${theme.colors.border.light};
  border-top-color: ${theme.colors.ink.graphite};
  border-radius: 50%;
  animation: spin 1s linear infinite;

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
`;

const ErrorMessage = styled.div`
  background: rgba(184, 112, 112, 0.1);
  border: 1px solid ${theme.colors.status.contradicted};
  color: ${theme.colors.status.contradicted};
  padding: ${theme.spacing[3]};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.sm};
  margin-bottom: ${theme.spacing[4]};
`;

// ═══════════════════════════════════════════════════════════════════════════════
// DEMO DATA
// ═══════════════════════════════════════════════════════════════════════════════

const DEMO_USER = {
  id: "1",
  publicId: "a0000000-0000-0000-0000-000000000001",
  email: "super.user@ovasabi.studio",
  displayName: "Super User",
  csiScore: 72.25,
  reflectionStreak: 7,
  totalSessions: 12,
  totalEntries: 48,
};

const DEMO_SESSIONS: Session[] = [
  {
    id: "1",
    publicId: "b0000000-0000-0000-0000-000000000001",
    title: "Understanding Cognitive Biases",
    purpose: "Explore how confirmation bias affects my decision-making",
    sessionType: "exploration",
    status: "closed",
    baselineCaptured: true,
    challengeCount: 3,
    reflectionCount: 2,
    aiResponseCount: 4,
    createdAt: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000),
    updatedAt: new Date(Date.now() - 6 * 24 * 60 * 60 * 1000),
    closedAt: new Date(Date.now() - 6 * 24 * 60 * 60 * 1000),
  },
  {
    id: "2",
    publicId: "b0000000-0000-0000-0000-000000000002",
    title: "Learning Rust Memory Model",
    purpose: "Build mental model of ownership and borrowing",
    sessionType: "learning",
    status: "active",
    baselineCaptured: true,
    challengeCount: 1,
    reflectionCount: 1,
    aiResponseCount: 2,
    createdAt: new Date(Date.now() - 1 * 24 * 60 * 60 * 1000),
    updatedAt: new Date(Date.now() - 2 * 60 * 60 * 1000),
  },
];

const DEMO_ENTRIES: Entry[] = [
  {
    id: "1",
    publicId: "c0000000-0000-0000-0000-000000000001",
    sessionId: "1",
    type: "baseline",
    content:
      "I believe I'm generally good at evaluating information objectively. I try to consider multiple perspectives before making decisions. However, I've noticed I sometimes seek out news sources that align with my existing views.",
    confidenceBefore: 0.7,
    createdAt: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000),
  },
  {
    id: "2",
    publicId: "c0000000-0000-0000-0000-000000000002",
    sessionId: "1",
    type: "assumption",
    content: "My decisions are mostly rational and based on evidence rather than emotion.",
    assumptionStatus: "questioned",
    createdAt: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000 + 5 * 60 * 1000),
  },
  {
    id: "3",
    publicId: "c0000000-0000-0000-0000-000000000003",
    sessionId: "1",
    type: "ai_response",
    content:
      "Research suggests that even people who consider themselves objective thinkers are susceptible to confirmation bias. A study by Lord, Ross, and Lepper (1979) showed that people with opposing views on capital punishment both became more entrenched in their positions after reading the same mixed evidence.\n\nWhat recent decision have you made where you might have unconsciously favored information supporting your initial preference?",
    modelId: "claude-sonnet-4-20250514",
    promptTokens: 245,
    completionTokens: 187,
    createdAt: new Date(Date.now() - 7 * 24 * 60 * 60 * 1000 + 10 * 60 * 1000),
  },
  {
    id: "4",
    publicId: "c0000000-0000-0000-0000-000000000004",
    sessionId: "1",
    type: "challenge",
    content:
      "You mentioned seeking news sources that align with your views. Consider: if you were truly objective, wouldn't you actively seek out sources that challenge your perspective? What would it look like to deliberately expose yourself to opposing viewpoints for one week?",
    challengeType: "devils_advocate",
    challengeAnswered: true,
    createdAt: new Date(Date.now() - 6 * 24 * 60 * 60 * 1000 + 30 * 60 * 1000),
  },
  {
    id: "5",
    publicId: "c0000000-0000-0000-0000-000000000005",
    sessionId: "1",
    type: "reflection",
    content:
      "The AI's challenge made me realize that my news consumption is more curated than I thought. I'm going to try the one-week experiment of deliberately reading sources I usually avoid. I now suspect my assumption about being evidence-based is less true than I believed.",
    confidenceBefore: 0.7,
    confidenceAfter: 0.45,
    wasChallenged: true,
    createdAt: new Date(Date.now() - 6 * 24 * 60 * 60 * 1000 + 60 * 60 * 1000),
  },
];

// ═══════════════════════════════════════════════════════════════════════════════
// PROTECTED ROUTE WRAPPER
// ═══════════════════════════════════════════════════════════════════════════════

const ProtectedRoute: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const accessToken = useJournalStore((state) => state.accessToken);
  const localToken = localStorage.getItem("access_token");

  if (!accessToken && !localToken) {
    return <Navigate to="/login" replace />;
  }

  return <>{children}</>;
};

// ═══════════════════════════════════════════════════════════════════════════════
// JOURNAL PAGE COMPONENT
// ═══════════════════════════════════════════════════════════════════════════════

const JournalPage: React.FC = () => {
  const {
    user,
    sessions,
    currentSession,
    entries,
    selectedEntryId,
    isLoading,
    error,
    setUser,
    setSessions,
    setCurrentSession,
    setEntries,
    addEntry,
    selectEntry,
    setLoading,
    setError,
    logout,
  } = useJournalStore();

  const [showNewSessionModal, setShowNewSessionModal] = useState(false);
  const [newSessionTitle, setNewSessionTitle] = useState("");
  const [newSessionPurpose, setNewSessionPurpose] = useState("");
  const [newSessionType, setNewSessionType] = useState<Session["sessionType"]>("exploration");
  const [entryContent, setEntryContent] = useState("");
  const [entryType, setEntryType] = useState<"baseline" | "hypothesis" | "assumption" | "ai_prompt" | "reflection" | "revision" | "synthesis">("reflection");
  const [isSending, setIsSending] = useState(false);

  // Fetch user and sessions on mount
  const fetchInitialData = useCallback(async () => {
    setLoading(true);
    setError(null);

    try {
      // Fetch current user
      const userData = await userAPI.me();
      setUser(transformUser(userData));

      // Fetch sessions
      const sessionData = await sessionsAPI.list(1, 50);
      const transformedSessions = sessionData.sessions.map(transformSession);
      setSessions(transformedSessions);

      // Auto-select first active session
      const activeSession = transformedSessions.find((s) => s.status === "active");
      if (activeSession) {
        setCurrentSession(activeSession);
        await fetchSessionEntries(activeSession.publicId);
      }
    } catch (err) {
      console.error("Failed to fetch initial data:", err);
      if (err instanceof APIError && err.status === 401) {
        // Token expired, redirect to login
        localStorage.removeItem("access_token");
        window.location.href = "/login";
        return;
      }
      // Fall back to demo data for development
      if (!user) {
        setUser(DEMO_USER);
        setSessions(DEMO_SESSIONS);
        setCurrentSession(DEMO_SESSIONS[0]);
        setEntries(DEMO_ENTRIES);
      }
    } finally {
      setLoading(false);
    }
  }, [setUser, setSessions, setCurrentSession, setEntries, setLoading, setError, user]);

  const fetchSessionEntries = async (sessionPublicId: string) => {
    try {
      const entryData = await entriesAPI.listBySession(sessionPublicId);
      const transformedEntries = entryData.entries.map(transformEntry);
      setEntries(transformedEntries);
    } catch (err) {
      console.error("Failed to fetch entries:", err);
      setEntries([]);
    }
  };

  useEffect(() => {
    fetchInitialData();
  }, []);

  const handleSessionClick = async (session: Session) => {
    setCurrentSession(session);
    selectEntry(null);
    await fetchSessionEntries(session.publicId);
  };

  const handleCreateSession = async () => {
    if (!newSessionTitle.trim() || !newSessionPurpose.trim()) return;

    setLoading(true);
    try {
      const newSession = await sessionsAPI.create({
        title: newSessionTitle.trim(),
        purpose: newSessionPurpose.trim(),
        session_type: newSessionType,
      });

      const transformed = transformSession(newSession);
      setSessions([transformed, ...sessions]);
      setCurrentSession(transformed);
      setEntries([]);
      setShowNewSessionModal(false);
      setNewSessionTitle("");
      setNewSessionPurpose("");
      setNewSessionType("exploration");
    } catch (err) {
      console.error("Failed to create session:", err);
      setError("Failed to create session. Please try again.");
    } finally {
      setLoading(false);
    }
  };

  const handleSendEntry = async () => {
    if (!entryContent.trim() || !currentSession || isSending) return;

    setIsSending(true);
    try {
      // Create the entry
      const newEntry = await entriesAPI.createInSession(currentSession.publicId, {
        entry_type: entryType,
        content: entryContent.trim(),
      });

      addEntry(transformEntry(newEntry));
      setEntryContent("");

      // If it's a prompt to AI, get a response
      if (entryType === "ai_prompt") {
        await aiAPI.chat({
          session_id: currentSession.publicId,
          messages: [{ role: "user", content: entryContent.trim() }],
          use_context: true,
        });

        // The AI response should be automatically added as an entry
        // Refresh entries to get the AI response
        await fetchSessionEntries(currentSession.publicId);
      }
    } catch (err) {
      console.error("Failed to send entry:", err);
      setError("Failed to send entry. Please try again.");
    } finally {
      setIsSending(false);
    }
  };

  const handleLogout = () => {
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
    logout();
    window.location.href = "/";
  };

  const timelineEntries = entries
    .filter((e) => e.type && e.createdAt)
    .map((e) => ({
      id: e.id,
      timestamp: e.createdAt instanceof Date ? e.createdAt : new Date(e.createdAt),
      type: e.type,
      label: e.content.substring(0, 50),
    }));

  // Network nodes from assumptions
  const networkNodes = entries
    .filter((e) => e.type === "assumption" || e.type === "hypothesis" || e.type === "reflection")
    .map((e) => ({
      id: e.id,
      label: e.content.substring(0, 30),
      type: e.type as "assumption" | "hypothesis" | "reflection",
      status: e.assumptionStatus,
    }));

  const networkLinks = entries
    .filter((e) => e.wasChallenged)
    .map((e) => ({
      source: e.id,
      target: entries.find((r) => r.type === "reflection" && r.createdAt > e.createdAt)?.id || "",
      type: "questions" as const,
    }))
    .filter((l) => l.target && networkNodes.find((n) => n.id === l.source) && networkNodes.find((n) => n.id === l.target));

  return (
    <AppContainer>
      <Header>
        <Logo>
          <LogoIcon viewBox="0 0 28 28" fill="none" stroke="currentColor" strokeWidth="2">
            <circle cx="14" cy="14" r="12" />
            <path d="M14 6v8l5 3" />
            <circle cx="14" cy="14" r="3" fill="currentColor" />
          </LogoIcon>
          AI&I
        </Logo>
        <UserInfo>
          {user && (
            <>
              <UserName>{user.displayName}</UserName>
              <LogoutButton onClick={handleLogout}>Sign Out</LogoutButton>
            </>
          )}
        </UserInfo>
      </Header>

      <Sidebar>
        <NewSessionButton
          onClick={() => setShowNewSessionModal(true)}
          whileHover={{ scale: 1.02 }}
          whileTap={{ scale: 0.98 }}
        >
          <svg width="16" height="16" viewBox="0 0 16 16" fill="currentColor">
            <path d="M8 2v12M2 8h12" stroke="currentColor" strokeWidth="2" fill="none" />
          </svg>
          New Session
        </NewSessionButton>

        <SectionTitle>Sessions</SectionTitle>
        {isLoading && sessions.length === 0 ? (
          <div style={{ display: "flex", justifyContent: "center", padding: theme.spacing[4] }}>
            <LoadingSpinner />
          </div>
        ) : (
          <AnimatePresence>
            {sessions.map((session) => (
              <SessionCard
                key={session.id}
                $active={currentSession?.id === session.id}
                onClick={() => handleSessionClick(session)}
                whileHover={{ scale: 1.02 }}
                whileTap={{ scale: 0.98 }}
              >
                <SessionTitle>{session.title}</SessionTitle>
                <SessionMeta>
                  {session.status === "active" ? "Active" : "Closed"} ·{" "}
                  {session.aiResponseCount} exchanges
                </SessionMeta>
              </SessionCard>
            ))}
          </AnimatePresence>
        )}
      </Sidebar>

      <Main
        variants={PAGE_VARIANTS}
        initial="initial"
        animate="animate"
        exit="exit"
      >
        {error && <ErrorMessage>{error}</ErrorMessage>}

        {currentSession ? (
          <>
            <h2 style={{ marginBottom: theme.spacing[4] }}>
              {currentSession.title}
            </h2>
            <p
              style={{
                color: theme.colors.ink.pencil,
                marginBottom: theme.spacing[6],
                fontFamily: theme.fonts.journal,
              }}
            >
              {currentSession.purpose}
            </p>

            {timelineEntries.length > 0 && (
              <SessionTimeline
                entries={timelineEntries}
                onEntryClick={(e) => selectEntry(e.id)}
                highlightedEntryId={selectedEntryId ?? undefined}
              />
            )}

            <EntriesList
              variants={STAGGER_CONTAINER_VARIANTS}
              initial="initial"
              animate="animate"
              style={{ marginTop: theme.spacing[6] }}
            >
              <AnimatePresence>
                {entries.map((entry) => (
                  <motion.div key={entry.id} variants={STAGGER_CHILD_VARIANTS}>
                    <JournalEntry
                      entry={entry}
                      isSelected={selectedEntryId === entry.id}
                      onSelect={() => selectEntry(entry.id)}
                    />
                  </motion.div>
                ))}
              </AnimatePresence>
            </EntriesList>

            {currentSession.status === "active" && (
              <EntryInputContainer>
                <EntryInputWrapper>
                  <EntryTypeSelect
                    value={entryType}
                    onChange={(e) => setEntryType(e.target.value as typeof entryType)}
                  >
                    <option value="reflection">Reflection</option>
                    <option value="baseline">Baseline</option>
                    <option value="hypothesis">Hypothesis</option>
                    <option value="assumption">Assumption</option>
                    <option value="ai_prompt">Ask AI</option>
                    <option value="synthesis">Synthesis</option>
                  </EntryTypeSelect>
                  <EntryInput
                    value={entryContent}
                    onChange={(e) => setEntryContent(e.target.value)}
                    placeholder={
                      entryType === "ai_prompt"
                        ? "Ask Claude a question..."
                        : "Write your thoughts..."
                    }
                    onKeyDown={(e) => {
                      if (e.key === "Enter" && e.metaKey) {
                        handleSendEntry();
                      }
                    }}
                  />
                  <SendButton
                    onClick={handleSendEntry}
                    disabled={!entryContent.trim() || isSending}
                    whileHover={{ scale: 1.02 }}
                    whileTap={{ scale: 0.98 }}
                  >
                    {isSending ? <LoadingSpinner /> : "Send"}
                  </SendButton>
                </EntryInputWrapper>
              </EntryInputContainer>
            )}
          </>
        ) : (
          <EmptyState>
            <EmptyIcon viewBox="0 0 64 64" fill="none" stroke="currentColor" strokeWidth="2">
              <rect x="8" y="8" width="48" height="48" rx="4" />
              <line x1="16" y1="20" x2="48" y2="20" />
              <line x1="16" y1="32" x2="40" y2="32" />
              <line x1="16" y1="44" x2="32" y2="44" />
            </EmptyIcon>
            <p>Select a session or create a new one to begin journaling</p>
          </EmptyState>
        )}
      </Main>

      <RightPanel>
        <SectionTitle>CSI Score</SectionTitle>
        <CSIGauge score={user?.csiScore ?? 50} previousScore={68.5} size="md" />

        {networkNodes.length > 0 && (
          <div style={{ marginTop: theme.spacing[6] }}>
            <SectionTitle>Assumption Network</SectionTitle>
            <AssumptionNetwork
              nodes={networkNodes}
              links={networkLinks}
              onNodeClick={(node) => selectEntry(node.id)}
              highlightedNodeId={selectedEntryId ?? undefined}
            />
          </div>
        )}
      </RightPanel>

      {/* New Session Modal */}
      <AnimatePresence>
        {showNewSessionModal && (
          <Modal
            initial={{ opacity: 0 }}
            animate={{ opacity: 1 }}
            exit={{ opacity: 0 }}
            onClick={() => setShowNewSessionModal(false)}
          >
            <ModalContent
              initial={{ scale: 0.9, opacity: 0 }}
              animate={{ scale: 1, opacity: 1 }}
              exit={{ scale: 0.9, opacity: 0 }}
              onClick={(e) => e.stopPropagation()}
            >
              <ModalTitle>Start New Session</ModalTitle>

              <FormGroup>
                <Label htmlFor="session-title">What are you exploring?</Label>
                <Input
                  id="session-title"
                  type="text"
                  value={newSessionTitle}
                  onChange={(e) => setNewSessionTitle(e.target.value)}
                  placeholder="e.g., Understanding my decision-making patterns"
                />
              </FormGroup>

              <FormGroup>
                <Label htmlFor="session-purpose">Purpose</Label>
                <TextArea
                  id="session-purpose"
                  value={newSessionPurpose}
                  onChange={(e) => setNewSessionPurpose(e.target.value)}
                  placeholder="What do you want to achieve in this session?"
                />
              </FormGroup>

              <FormGroup>
                <Label htmlFor="session-type">Session Type</Label>
                <Select
                  id="session-type"
                  value={newSessionType}
                  onChange={(e) => setNewSessionType(e.target.value as Session["sessionType"])}
                >
                  <option value="exploration">Exploration - Open-ended inquiry</option>
                  <option value="analysis">Analysis - Examining a specific topic</option>
                  <option value="creation">Creation - Developing new ideas</option>
                  <option value="review">Review - Reflecting on past decisions</option>
                  <option value="learning">Learning - Building understanding</option>
                </Select>
              </FormGroup>

              <ButtonGroup>
                <Button onClick={() => setShowNewSessionModal(false)}>Cancel</Button>
                <Button
                  $variant="primary"
                  onClick={handleCreateSession}
                  disabled={!newSessionTitle.trim() || !newSessionPurpose.trim() || isLoading}
                >
                  {isLoading ? <LoadingSpinner /> : "Begin Session"}
                </Button>
              </ButtonGroup>
            </ModalContent>
          </Modal>
        )}
      </AnimatePresence>
    </AppContainer>
  );
};

// ═══════════════════════════════════════════════════════════════════════════════
// APP COMPONENT WITH ROUTING
// ═══════════════════════════════════════════════════════════════════════════════

export const App: React.FC = () => {
  return (
    <>
      <GlobalStyles />
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<Landing />} />
          <Route path="/login" element={<Login />} />
          <Route path="/register" element={<Register />} />
          <Route
            path="/journal"
            element={
              <ProtectedRoute>
                <JournalPage />
              </ProtectedRoute>
            }
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </BrowserRouter>
    </>
  );
};

export default App;
