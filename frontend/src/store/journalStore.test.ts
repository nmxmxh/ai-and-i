import { describe, it, expect, beforeEach } from "vitest";

import { useJournalStore, Session, Entry } from "./journalStore";

describe("journalStore", () => {
  beforeEach(() => {
    // Reset store between tests
    useJournalStore.setState({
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
    });
  });

  describe("authentication", () => {
    it("sets user and isAuthenticated", () => {
      const mockUser = {
        id: "1",
        publicId: "uuid-123",
        email: "test@example.com",
        displayName: "Test User",
        csiScore: 50,
        reflectionStreak: 0,
        totalSessions: 0,
        totalEntries: 0,
      };

      useJournalStore.getState().setUser(mockUser);

      const state = useJournalStore.getState();
      expect(state.user).toEqual(mockUser);
      expect(state.isAuthenticated).toBe(true);
    });

    it("clears user on logout", () => {
      const mockUser = {
        id: "1",
        publicId: "uuid-123",
        email: "test@example.com",
        displayName: "Test User",
        csiScore: 50,
        reflectionStreak: 0,
        totalSessions: 0,
        totalEntries: 0,
      };

      useJournalStore.getState().setUser(mockUser);
      useJournalStore.getState().logout();

      const state = useJournalStore.getState();
      expect(state.user).toBeNull();
      expect(state.isAuthenticated).toBe(false);
      expect(state.sessions).toEqual([]);
    });
  });

  describe("sessions", () => {
    const mockSession: Session = {
      id: "1",
      publicId: "session-uuid",
      title: "Test Session",
      purpose: "Testing",
      sessionType: "exploration",
      status: "active",
      baselineCaptured: false,
      challengeCount: 0,
      reflectionCount: 0,
      aiResponseCount: 0,
      createdAt: new Date(),
      updatedAt: new Date(),
    };

    it("adds sessions", () => {
      useJournalStore.getState().addSession(mockSession);

      const state = useJournalStore.getState();
      expect(state.sessions).toHaveLength(1);
      expect(state.sessions[0]).toEqual(mockSession);
    });

    it("sets current session", () => {
      useJournalStore.getState().setCurrentSession(mockSession);

      const state = useJournalStore.getState();
      expect(state.currentSession).toEqual(mockSession);
      expect(state.entries).toEqual([]);
      expect(state.selectedEntryId).toBeNull();
    });

    it("updates session", () => {
      useJournalStore.getState().setSessions([mockSession]);
      useJournalStore.getState().updateSession("1", { title: "Updated Title" });

      const state = useJournalStore.getState();
      expect(state.sessions[0].title).toBe("Updated Title");
    });
  });

  describe("entries", () => {
    const mockEntry: Entry = {
      id: "1",
      publicId: "entry-uuid",
      sessionId: "session-1",
      type: "baseline",
      content: "Test content",
      createdAt: new Date(),
    };

    it("adds entries", () => {
      useJournalStore.getState().addEntry(mockEntry);

      const state = useJournalStore.getState();
      expect(state.entries).toHaveLength(1);
      expect(state.entries[0]).toEqual(mockEntry);
    });

    it("updates entry", () => {
      useJournalStore.getState().setEntries([mockEntry]);
      useJournalStore.getState().updateEntry("1", { content: "Updated content" });

      const state = useJournalStore.getState();
      expect(state.entries[0].content).toBe("Updated content");
    });

    it("selects entry", () => {
      useJournalStore.getState().setEntries([mockEntry]);
      useJournalStore.getState().selectEntry("1");

      const state = useJournalStore.getState();
      expect(state.selectedEntryId).toBe("1");
    });

    it("clears selection", () => {
      useJournalStore.getState().setEntries([mockEntry]);
      useJournalStore.getState().selectEntry("1");
      useJournalStore.getState().selectEntry(null);

      const state = useJournalStore.getState();
      expect(state.selectedEntryId).toBeNull();
    });
  });

  describe("ui state", () => {
    it("sets loading state", () => {
      useJournalStore.getState().setLoading(true);

      expect(useJournalStore.getState().isLoading).toBe(true);

      useJournalStore.getState().setLoading(false);

      expect(useJournalStore.getState().isLoading).toBe(false);
    });

    it("sets error state", () => {
      useJournalStore.getState().setError("Something went wrong");

      expect(useJournalStore.getState().error).toBe("Something went wrong");

      useJournalStore.getState().setError(null);

      expect(useJournalStore.getState().error).toBeNull();
    });
  });
});
