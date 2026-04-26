/**
 * Journal Store - Zustand state management
 *
 * Manages sessions, entries, and user state.
 */

import { create } from "zustand";

import { EntryType, AssumptionStatus } from "../styles/theme";

// ═══════════════════════════════════════════════════════════════════════════════
// TYPES
// ═══════════════════════════════════════════════════════════════════════════════

export interface User {
  id: string;
  publicId: string;
  email: string;
  displayName: string;
  csiScore: number;
  reflectionStreak: number;
  totalSessions: number;
  totalEntries: number;
}

export interface Session {
  id: string;
  publicId: string;
  title: string;
  purpose: string;
  sessionType: "exploration" | "analysis" | "creation" | "review" | "learning";
  status: "active" | "closed" | "archived";
  baselineCaptured: boolean;
  challengeCount: number;
  reflectionCount: number;
  aiResponseCount: number;
  createdAt: Date;
  updatedAt: Date;
  closedAt?: Date;
}

export interface Entry {
  id: string;
  publicId: string;
  sessionId: string;
  type: EntryType;
  content: string;
  assumptionStatus?: AssumptionStatus;
  confidenceBefore?: number;
  confidenceAfter?: number;
  wasChallenged?: boolean;
  wasRevised?: boolean;
  modelId?: string;
  promptTokens?: number;
  completionTokens?: number;
  challengeType?: "devils_advocate" | "blind_spot_explorer" | "feynman_tutor" | "logic_auditor";
  challengeAnswered?: boolean;
  createdAt: Date;
}

export interface CSIMetrics {
  periodDate: Date;
  autonomyScore: number;
  reflectionEntries: number;
  challengesIssued: number;
  challengesEngaged: number;
  aiResponsesTotal: number;
  aiResponsesModified: number;
  creativeDivergence: number;
  csiScore: number;
}

interface JournalState {
  // Auth
  user: User | null;
  isAuthenticated: boolean;
  accessToken: string | null;

  // Sessions
  sessions: Session[];
  currentSession: Session | null;

  // Entries
  entries: Entry[];
  selectedEntryId: string | null;

  // Metrics
  csiHistory: CSIMetrics[];

  // UI State
  isLoading: boolean;
  error: string | null;

  // Actions - Auth
  setUser: (user: User | null) => void;
  setTokens: (accessToken: string | null) => void;
  logout: () => void;

  // Actions - Sessions
  setSessions: (sessions: Session[]) => void;
  setCurrentSession: (session: Session | null) => void;
  addSession: (session: Session) => void;
  updateSession: (sessionId: string, updates: Partial<Session>) => void;

  // Actions - Entries
  setEntries: (entries: Entry[]) => void;
  addEntry: (entry: Entry) => void;
  updateEntry: (entryId: string, updates: Partial<Entry>) => void;
  selectEntry: (entryId: string | null) => void;

  // Actions - Metrics
  setCSIHistory: (history: CSIMetrics[]) => void;

  // Actions - UI
  setLoading: (loading: boolean) => void;
  setError: (error: string | null) => void;
}

// ═══════════════════════════════════════════════════════════════════════════════
// STORE
// ═══════════════════════════════════════════════════════════════════════════════

export const useJournalStore = create<JournalState>((set) => ({
  // Initial state
  user: null,
  isAuthenticated: false,
  accessToken: null,
  sessions: [],
  currentSession: null,
  entries: [],
  selectedEntryId: null,
  csiHistory: [],
  isLoading: false,
  error: null,

  // Auth actions
  setUser: (user) =>
    set({ user, isAuthenticated: user !== null }),

  setTokens: (accessToken) =>
    set({ accessToken }),

  logout: () =>
    set({
      user: null,
      isAuthenticated: false,
      accessToken: null,
      sessions: [],
      currentSession: null,
      entries: [],
      selectedEntryId: null,
      csiHistory: [],
    }),

  // Session actions
  setSessions: (sessions) => set({ sessions }),

  setCurrentSession: (session) =>
    set({ currentSession: session, entries: [], selectedEntryId: null }),

  addSession: (session) =>
    set((state) => ({ sessions: [session, ...state.sessions] })),

  updateSession: (sessionId, updates) =>
    set((state) => ({
      sessions: state.sessions.map((s) =>
        s.id === sessionId ? { ...s, ...updates } : s
      ),
      currentSession:
        state.currentSession?.id === sessionId
          ? { ...state.currentSession, ...updates }
          : state.currentSession,
    })),

  // Entry actions
  setEntries: (entries) => set({ entries }),

  addEntry: (entry) =>
    set((state) => ({ entries: [...state.entries, entry] })),

  updateEntry: (entryId, updates) =>
    set((state) => ({
      entries: state.entries.map((e) =>
        e.id === entryId ? { ...e, ...updates } : e
      ),
    })),

  selectEntry: (entryId) => set({ selectedEntryId: entryId }),

  // Metrics actions
  setCSIHistory: (csiHistory) => set({ csiHistory }),

  // UI actions
  setLoading: (isLoading) => set({ isLoading }),
  setError: (error) => set({ error }),
}));

// ═══════════════════════════════════════════════════════════════════════════════
// SELECTORS
// ═══════════════════════════════════════════════════════════════════════════════

export const useUser = () => useJournalStore((state) => state.user);
export const useIsAuthenticated = () => useJournalStore((state) => state.isAuthenticated);
export const useSessions = () => useJournalStore((state) => state.sessions);
export const useCurrentSession = () => useJournalStore((state) => state.currentSession);
export const useEntries = () => useJournalStore((state) => state.entries);
export const useSelectedEntry = () =>
  useJournalStore((state) =>
    state.entries.find((e) => e.id === state.selectedEntryId)
  );
export const useCSIHistory = () => useJournalStore((state) => state.csiHistory);
export const useIsLoading = () => useJournalStore((state) => state.isLoading);
export const useError = () => useJournalStore((state) => state.error);

// Derived selectors
export const useActiveSessions = () =>
  useJournalStore((state) =>
    state.sessions.filter((s) => s.status === "active")
  );

export const useAssumptions = () =>
  useJournalStore((state) =>
    state.entries.filter((e) => e.type === "assumption")
  );

export const useUnverifiedAssumptions = () =>
  useJournalStore((state) =>
    state.entries.filter(
      (e) => e.type === "assumption" && e.assumptionStatus === "unverified"
    )
  );

export const useLatestCSI = () =>
  useJournalStore((state) =>
    state.csiHistory.length > 0
      ? state.csiHistory[state.csiHistory.length - 1]
      : null
  );
