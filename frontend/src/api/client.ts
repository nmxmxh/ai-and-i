/**
 * API Client for AI&I Backend
 *
 * Handles all communication with the backend API including
 * sessions, entries, and AI interactions.
 */

const API_BASE_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

// ═══════════════════════════════════════════════════════════════════════════════
// ERROR HANDLING
// ═══════════════════════════════════════════════════════════════════════════════

export class APIError extends Error {
  constructor(
    public status: number,
    public statusText: string,
    public data?: unknown
  ) {
    super(`API Error: ${status} ${statusText}`);
    this.name = "APIError";
  }
}

// ═══════════════════════════════════════════════════════════════════════════════
// REQUEST HELPERS
// ═══════════════════════════════════════════════════════════════════════════════

function getAuthHeaders(): Record<string, string> {
  const token = localStorage.getItem("access_token");
  return token ? { Authorization: `Bearer ${token}` } : {};
}

async function request<T>(
  endpoint: string,
  options: RequestInit = {}
): Promise<T> {
  const url = `${API_BASE_URL}${endpoint}`;

  const response = await fetch(url, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...getAuthHeaders(),
      ...options.headers,
    },
  });

  if (!response.ok) {
    let data;
    try {
      data = await response.json();
    } catch {
      data = null;
    }
    throw new APIError(response.status, response.statusText, data);
  }

  // Handle empty responses
  const text = await response.text();
  if (!text) return {} as T;

  return JSON.parse(text);
}

// ═══════════════════════════════════════════════════════════════════════════════
// SESSION API
// ═══════════════════════════════════════════════════════════════════════════════

export interface CreateSessionRequest {
  title: string;
  purpose: string;
  session_type: "exploration" | "analysis" | "creation" | "review" | "learning";
}

export interface SessionResponse {
  id: string;
  public_id: string;
  user_id: string;
  title: string;
  purpose: string;
  session_type: string;
  status: "active" | "closed" | "archived";
  baseline_captured: boolean;
  challenge_count: number;
  reflection_count: number;
  ai_response_count: number;
  created_at: string;
  updated_at: string;
  closed_at?: string;
}

export interface SessionListResponse {
  sessions: SessionResponse[];
  total: number;
  page: number;
  limit: number;
}

export const sessionsAPI = {
  list: async (
    page = 1,
    limit = 20,
    status?: string
  ): Promise<SessionListResponse> => {
    const params = new URLSearchParams({
      page: page.toString(),
      limit: limit.toString(),
    });
    if (status) params.append("status", status);

    return request<SessionListResponse>(`/api/v1/sessions?${params}`);
  },

  get: async (sessionId: string): Promise<SessionResponse> => {
    return request<SessionResponse>(`/api/v1/sessions/${sessionId}`);
  },

  create: async (data: CreateSessionRequest): Promise<SessionResponse> => {
    return request<SessionResponse>("/api/v1/sessions", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  close: async (sessionId: string): Promise<SessionResponse> => {
    return request<SessionResponse>(`/api/v1/sessions/${sessionId}/close`, {
      method: "POST",
    });
  },

  getContext: async (sessionId: string): Promise<{ cwf: string }> => {
    return request<{ cwf: string }>(`/api/v1/sessions/${sessionId}/context`);
  },

  getAssumptions: async (
    sessionId: string
  ): Promise<{ assumptions: EntryResponse[] }> => {
    return request<{ assumptions: EntryResponse[] }>(
      `/api/v1/sessions/${sessionId}/assumptions`
    );
  },
};

// ═══════════════════════════════════════════════════════════════════════════════
// ENTRY API
// ═══════════════════════════════════════════════════════════════════════════════

export interface CreateEntryRequest {
  session_id?: string;
  entry_type:
    | "baseline"
    | "hypothesis"
    | "assumption"
    | "ai_prompt"
    | "reflection"
    | "revision"
    | "synthesis";
  content: string;
  confidence?: number;
  assumption_status?: "unverified" | "supported" | "contradicted" | "questioned";
}

export interface EntryResponse {
  id: string;
  public_id: string;
  session_id: string;
  type: string;
  content: string;
  content_compact?: string;
  assumption_status?: string;
  confidence_before?: number;
  confidence_after?: number;
  was_challenged?: boolean;
  was_revised?: boolean;
  model_id?: string;
  prompt_tokens?: number;
  completion_tokens?: number;
  challenge_type?: string;
  challenge_answered?: boolean;
  created_at: string;
  updated_at: string;
}

export interface EntryListResponse {
  entries: EntryResponse[];
  total: number;
}

export const entriesAPI = {
  listBySession: async (sessionId: string): Promise<EntryListResponse> => {
    return request<EntryListResponse>(`/api/v1/sessions/${sessionId}/entries`);
  },

  create: async (data: CreateEntryRequest): Promise<EntryResponse> => {
    return request<EntryResponse>("/api/v1/entries", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  createInSession: async (
    sessionId: string,
    data: Omit<CreateEntryRequest, "session_id">
  ): Promise<EntryResponse> => {
    return request<EntryResponse>(`/api/v1/sessions/${sessionId}/entries`, {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  get: async (entryId: string): Promise<EntryResponse> => {
    return request<EntryResponse>(`/api/v1/entries/${entryId}`);
  },

  updateAssumption: async (
    entryId: string,
    status: "unverified" | "supported" | "contradicted" | "questioned"
  ): Promise<EntryResponse> => {
    return request<EntryResponse>(`/api/v1/entries/${entryId}/assumption`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    });
  },

  challenge: async (
    entryId: string,
    challengeType: string
  ): Promise<EntryResponse> => {
    return request<EntryResponse>(`/api/v1/entries/${entryId}/challenge`, {
      method: "POST",
      body: JSON.stringify({ challenge_type: challengeType }),
    });
  },
};

// ═══════════════════════════════════════════════════════════════════════════════
// AI API
// ═══════════════════════════════════════════════════════════════════════════════

export interface ChatMessage {
  role: "user" | "assistant";
  content: string;
}

export interface ChatRequest {
  session_id?: string;
  messages: ChatMessage[];
  use_context?: boolean;
}

export interface ChatResponse {
  response: string;
  model_id: string;
  input_tokens: number;
  output_tokens: number;
  entry_id?: string;
}

export interface ChallengeRequest {
  session_id: string;
  challenge_type:
    | "devils_advocate"
    | "blind_spot_explorer"
    | "feynman_tutor"
    | "logic_auditor";
  content?: string;
}

export interface ChallengeResponse {
  challenge: string;
  challenge_type: string;
  entry_id: string;
}

export const aiAPI = {
  chat: async (data: ChatRequest): Promise<ChatResponse> => {
    return request<ChatResponse>("/api/v1/ai/chat", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  createChallenge: async (data: ChallengeRequest): Promise<ChallengeResponse> => {
    return request<ChallengeResponse>("/api/v1/ai/challenge", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  getSuggestedChallenges: async (
    sessionId: string
  ): Promise<{ suggestions: Array<{ type: string; reason: string }> }> => {
    return request<{ suggestions: Array<{ type: string; reason: string }> }>(
      `/api/v1/sessions/${sessionId}/challenges/suggested`
    );
  },

  generateReflectionPrompt: async (
    sessionId: string
  ): Promise<{ prompt: string }> => {
    return request<{ prompt: string }>(
      `/api/v1/sessions/${sessionId}/reflection-prompt`,
      { method: "POST" }
    );
  },

  analyzeAssumptions: async (
    sessionId: string
  ): Promise<{ analysis: string }> => {
    return request<{ analysis: string }>(
      `/api/v1/sessions/${sessionId}/analyze-assumptions`,
      { method: "POST" }
    );
  },
};

// ═══════════════════════════════════════════════════════════════════════════════
// USER API
// ═══════════════════════════════════════════════════════════════════════════════

export interface UserResponse {
  id: string;
  public_id: string;
  email: string;
  display_name: string;
  csi_score: number;
  reflection_streak: number;
  total_sessions: number;
  total_entries: number;
  created_at: string;
}

export const userAPI = {
  me: async (): Promise<UserResponse> => {
    return request<UserResponse>("/api/v1/auth/me");
  },
};

// ═══════════════════════════════════════════════════════════════════════════════
// METRICS API
// ═══════════════════════════════════════════════════════════════════════════════

export interface CSIResponse {
  current_score: number;
  previous_score: number;
  delta: number;
  components: {
    autonomy: number;
    reflection: number;
    challenge: number;
    divergence: number;
  };
}

export const metricsAPI = {
  getCSI: async (): Promise<CSIResponse> => {
    return request<CSIResponse>("/api/v1/metrics/csi");
  },

  getStats: async (): Promise<{
    total_sessions: number;
    total_entries: number;
    total_reflections: number;
    avg_session_duration: number;
  }> => {
    return request("/api/v1/metrics/stats");
  },
};

// ═══════════════════════════════════════════════════════════════════════════════
// DATA TRANSFORMERS
// ═══════════════════════════════════════════════════════════════════════════════

import type { Session, Entry, User } from "../store";

export function transformSession(data: SessionResponse): Session {
  return {
    id: data.id,
    publicId: data.public_id,
    title: data.title,
    purpose: data.purpose,
    sessionType: data.session_type as Session["sessionType"],
    status: data.status,
    baselineCaptured: data.baseline_captured,
    challengeCount: data.challenge_count,
    reflectionCount: data.reflection_count,
    aiResponseCount: data.ai_response_count,
    createdAt: new Date(data.created_at),
    updatedAt: new Date(data.updated_at),
    closedAt: data.closed_at ? new Date(data.closed_at) : undefined,
  };
}

export function transformEntry(data: EntryResponse): Entry {
  return {
    id: data.id,
    publicId: data.public_id,
    sessionId: data.session_id,
    type: data.type as Entry["type"],
    content: data.content,
    assumptionStatus: data.assumption_status as Entry["assumptionStatus"],
    confidenceBefore: data.confidence_before,
    confidenceAfter: data.confidence_after,
    wasChallenged: data.was_challenged,
    wasRevised: data.was_revised,
    modelId: data.model_id,
    promptTokens: data.prompt_tokens,
    completionTokens: data.completion_tokens,
    challengeType: data.challenge_type as Entry["challengeType"],
    challengeAnswered: data.challenge_answered,
    createdAt: new Date(data.created_at),
  };
}

export function transformUser(data: UserResponse): User {
  return {
    id: data.id,
    publicId: data.public_id,
    email: data.email,
    displayName: data.display_name,
    csiScore: data.csi_score,
    reflectionStreak: data.reflection_streak,
    totalSessions: data.total_sessions,
    totalEntries: data.total_entries,
  };
}
