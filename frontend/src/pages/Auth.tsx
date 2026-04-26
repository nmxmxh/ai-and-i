/**
 * Auth Pages - Login and Register
 *
 * Clean, minimal auth forms following the journal aesthetic.
 */

import { motion } from "framer-motion";
import React, { useState } from "react";
import { useNavigate, Link } from "react-router-dom";
import styled from "styled-components";
import { theme } from "../styles/theme";
import { useJournalStore } from "../store/journalStore";

// ═══════════════════════════════════════════════════════════════════════════════
// STYLED COMPONENTS
// ═══════════════════════════════════════════════════════════════════════════════

const AuthContainer = styled.div`
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: ${theme.spacing[8]};
  background: ${theme.colors.paper.white};
`;

const AuthCard = styled(motion.div)`
  width: 100%;
  max-width: 400px;
  background: ${theme.colors.background.elevated};
  border: 1px solid ${theme.colors.border.light};
  border-radius: ${theme.borderRadius.xl};
  padding: ${theme.spacing[10]};
  box-shadow: ${theme.shadows.card};
`;

const LogoLink = styled(Link)`
  display: flex;
  align-items: center;
  justify-content: center;
  gap: ${theme.spacing[2]};
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xl};
  font-weight: ${theme.fontWeights.bold};
  color: ${theme.colors.ink.black};
  text-decoration: none;
  margin-bottom: ${theme.spacing[8]};

  svg {
    width: 32px;
    height: 32px;
  }
`;

const Title = styled.h1`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xl};
  font-weight: ${theme.fontWeights.bold};
  color: ${theme.colors.ink.black};
  text-align: center;
  margin-bottom: ${theme.spacing[2]};
`;

const Subtitle = styled.p`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  color: ${theme.colors.ink.pencil};
  text-align: center;
  margin-bottom: ${theme.spacing[8]};
`;

const Form = styled.form`
  display: flex;
  flex-direction: column;
  gap: ${theme.spacing[4]};
`;

const FormGroup = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${theme.spacing[1]};
`;

const Label = styled.label`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  font-weight: ${theme.fontWeights.medium};
  text-transform: uppercase;
  letter-spacing: 0.1em;
  color: ${theme.colors.ink.pencil};
`;

const Input = styled.input`
  padding: ${theme.spacing[3]} ${theme.spacing[4]};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.base};
  color: ${theme.colors.ink.black};
  background: ${theme.colors.paper.white};
  transition: border-color ${theme.transitions.base}, box-shadow ${theme.transitions.base};

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
    box-shadow: 0 0 0 3px rgba(42, 42, 42, 0.1);
  }

  &::placeholder {
    color: ${theme.colors.ink.light};
  }
`;

const SubmitButton = styled.button`
  width: 100%;
  padding: ${theme.spacing[3]} ${theme.spacing[4]};
  margin-top: ${theme.spacing[4]};
  background: ${theme.colors.ink.black};
  color: ${theme.colors.paper.white};
  border: none;
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.base};
  font-weight: ${theme.fontWeights.medium};
  cursor: pointer;
  transition: background ${theme.transitions.base};

  &:hover {
    background: ${theme.colors.ink.deep};
  }

  &:disabled {
    background: ${theme.colors.ink.light};
    cursor: not-allowed;
  }
`;

const SwitchLink = styled.p`
  text-align: center;
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  color: ${theme.colors.ink.pencil};
  margin-top: ${theme.spacing[6]};

  a {
    color: ${theme.colors.ink.black};
    font-weight: ${theme.fontWeights.medium};
    text-decoration: none;

    &:hover {
      text-decoration: underline;
    }
  }
`;

const ErrorMessage = styled.div`
  background: rgba(184, 112, 112, 0.1);
  border: 1px solid rgba(184, 112, 112, 0.3);
  border-radius: ${theme.borderRadius.md};
  padding: ${theme.spacing[3]};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  color: ${theme.colors.status.contradicted};
  text-align: center;
`;

const FeatureList = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${theme.spacing[3]};
  margin-bottom: ${theme.spacing[6]};
  padding: ${theme.spacing[4]};
  background: rgba(122, 158, 122, 0.05);
  border: 1px solid rgba(122, 158, 122, 0.1);
  border-radius: ${theme.borderRadius.md};
`;

const FeatureItem = styled.div`
  display: flex;
  align-items: center;
  gap: ${theme.spacing[2]};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  color: ${theme.colors.ink.pencil};

  svg {
    width: 16px;
    height: 16px;
    color: ${theme.colors.status.supported};
    flex-shrink: 0;
  }
`;

// ═══════════════════════════════════════════════════════════════════════════════
// ICONS
// ═══════════════════════════════════════════════════════════════════════════════

const LogoIcon = () => (
  <svg viewBox="0 0 32 32" fill="none" xmlns="http://www.w3.org/2000/svg">
    <circle cx="16" cy="16" r="14" stroke="currentColor" strokeWidth="2"/>
    <circle cx="10" cy="14" r="3" fill="currentColor"/>
    <circle cx="22" cy="14" r="3" fill="currentColor"/>
    <path d="M10 22 Q16 26 22 22" stroke="currentColor" strokeWidth="2" fill="none"/>
  </svg>
);

const CheckIcon = () => (
  <svg viewBox="0 0 20 20" fill="currentColor">
    <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
  </svg>
);

// ═══════════════════════════════════════════════════════════════════════════════
// LOGIN PAGE
// ═══════════════════════════════════════════════════════════════════════════════

export const Login: React.FC = () => {
  const navigate = useNavigate();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);

    try {
      const response = await fetch("/api/v1/auth/login", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password }),
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Login failed");
      }

      // Store tokens
      localStorage.setItem("access_token", data.access_token);
      localStorage.setItem("refresh_token", data.refresh_token);

      // Update store
      useJournalStore.getState().setUser(data.user);
      useJournalStore.getState().setTokens(data.access_token);

      // Navigate to journal
      navigate("/journal");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Login failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <AuthContainer>
      <AuthCard
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <LogoLink to="/">
          <LogoIcon />
          AI&I
        </LogoLink>

        <Title>Welcome back</Title>
        <Subtitle>Sign in to continue your cognitive journey</Subtitle>

        {error && <ErrorMessage>{error}</ErrorMessage>}

        <Form onSubmit={handleSubmit}>
          <FormGroup>
            <Label htmlFor="email">Email</Label>
            <Input
              id="email"
              type="email"
              placeholder="you@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="password">Password</Label>
            <Input
              id="password"
              type="password"
              placeholder="Enter your password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
            />
          </FormGroup>

          <SubmitButton type="submit" disabled={loading}>
            {loading ? "Signing in..." : "Sign In"}
          </SubmitButton>
        </Form>

        <SwitchLink>
          Don't have an account? <Link to="/register">Create one</Link>
        </SwitchLink>
      </AuthCard>
    </AuthContainer>
  );
};

// ═══════════════════════════════════════════════════════════════════════════════
// REGISTER PAGE
// ═══════════════════════════════════════════════════════════════════════════════

export const Register: React.FC = () => {
  const navigate = useNavigate();
  const [displayName, setDisplayName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");

    if (password !== confirmPassword) {
      setError("Passwords don't match");
      return;
    }

    if (password.length < 8) {
      setError("Password must be at least 8 characters");
      return;
    }

    setLoading(true);

    try {
      const response = await fetch("/api/v1/auth/register", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ display_name: displayName, email, password }),
      });

      const data = await response.json();

      if (!response.ok) {
        throw new Error(data.error || "Registration failed");
      }

      // Store tokens
      localStorage.setItem("access_token", data.access_token);
      localStorage.setItem("refresh_token", data.refresh_token);

      // Update store
      useJournalStore.getState().setUser(data.user);
      useJournalStore.getState().setTokens(data.access_token);

      // Navigate to journal
      navigate("/journal");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Registration failed");
    } finally {
      setLoading(false);
    }
  };

  return (
    <AuthContainer>
      <AuthCard
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5 }}
      >
        <LogoLink to="/">
          <LogoIcon />
          AI&I
        </LogoLink>

        <Title>Start your journey</Title>
        <Subtitle>Create your cognitive journal account</Subtitle>

        <FeatureList>
          <FeatureItem>
            <CheckIcon />
            <span>Capture baseline thinking before AI interaction</span>
          </FeatureItem>
          <FeatureItem>
            <CheckIcon />
            <span>Track and challenge your assumptions</span>
          </FeatureItem>
          <FeatureItem>
            <CheckIcon />
            <span>Measure cognitive growth with CSI metrics</span>
          </FeatureItem>
        </FeatureList>

        {error && <ErrorMessage>{error}</ErrorMessage>}

        <Form onSubmit={handleSubmit}>
          <FormGroup>
            <Label htmlFor="displayName">Display Name</Label>
            <Input
              id="displayName"
              type="text"
              placeholder="How should we call you?"
              value={displayName}
              onChange={(e) => setDisplayName(e.target.value)}
              required
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="email">Email</Label>
            <Input
              id="email"
              type="email"
              placeholder="you@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="password">Password</Label>
            <Input
              id="password"
              type="password"
              placeholder="At least 8 characters"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              minLength={8}
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="confirmPassword">Confirm Password</Label>
            <Input
              id="confirmPassword"
              type="password"
              placeholder="Confirm your password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              required
            />
          </FormGroup>

          <SubmitButton type="submit" disabled={loading}>
            {loading ? "Creating account..." : "Create Account"}
          </SubmitButton>
        </Form>

        <SwitchLink>
          Already have an account? <Link to="/login">Sign in</Link>
        </SwitchLink>
      </AuthCard>
    </AuthContainer>
  );
};

export default { Login, Register };
