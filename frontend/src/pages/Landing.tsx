/**
 * Landing Page - AI&I Cognitive Symbiosis Engine
 *
 * Minimal, narrative-driven introduction with clean typography
 * and proper spacing.
 */

import { motion, useInView } from "framer-motion";
import React, { useRef, useState } from "react";
import { Link } from "react-router-dom";
import styled from "styled-components";
import { theme } from "../styles/theme";

// ═══════════════════════════════════════════════════════════════════════════════
// ANIMATIONS
// ═══════════════════════════════════════════════════════════════════════════════

const slideUp = {
  initial: { opacity: 0, y: 24 },
  animate: { opacity: 1, y: 0 },
  transition: { duration: 0.6 }
};

// ═══════════════════════════════════════════════════════════════════════════════
// LAYOUT
// ═══════════════════════════════════════════════════════════════════════════════

const Page = styled.div`
  min-height: 100vh;
  background: ${theme.colors.paper.white};
`;

const Header = styled.header`
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 100;
  padding: ${theme.spacing[5]} ${theme.spacing[10]};
  display: flex;
  justify-content: space-between;
  align-items: center;
  backdrop-filter: blur(16px);
  background: rgba(250, 250, 250, 0.9);
  border-bottom: 1px solid ${theme.colors.border.light};

  @media (max-width: 768px) {
    padding: ${theme.spacing[4]} ${theme.spacing[6]};
  }
`;

const Logo = styled(Link)`
  display: flex;
  align-items: center;
  gap: ${theme.spacing[3]};
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.lg};
  font-weight: ${theme.fontWeights.bold};
  color: ${theme.colors.ink.black};
  text-decoration: none;
  letter-spacing: -0.02em;
`;

const LogoMark = styled.div`
  width: 32px;
  height: 32px;
  background: ${theme.colors.ink.black};
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: ${theme.colors.paper.white};
  font-size: 14px;
  font-weight: 700;
`;

const Nav = styled.nav`
  display: flex;
  align-items: center;
  gap: ${theme.spacing[8]};

  @media (max-width: 768px) {
    gap: ${theme.spacing[4]};
  }
`;

const NavLink = styled.a`
  font-family: ${theme.fonts.mono};
  font-size: 11px;
  font-weight: ${theme.fontWeights.medium};
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: ${theme.colors.ink.pencil};
  text-decoration: none;
  transition: color 0.2s;

  &:hover {
    color: ${theme.colors.ink.black};
  }

  @media (max-width: 768px) {
    display: none;
  }
`;

const AuthNav = styled.div`
  display: flex;
  align-items: center;
  gap: ${theme.spacing[4]};
`;

const SignInLink = styled(Link)`
  font-family: ${theme.fonts.mono};
  font-size: 11px;
  font-weight: ${theme.fontWeights.medium};
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: ${theme.colors.ink.graphite};
  text-decoration: none;
  transition: color 0.2s;

  &:hover {
    color: ${theme.colors.ink.black};
  }
`;

const GetStartedBtn = styled(Link)`
  font-family: ${theme.fonts.mono};
  font-size: 11px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: ${theme.colors.paper.white};
  background: ${theme.colors.ink.black};
  padding: ${theme.spacing[2]} ${theme.spacing[4]};
  border-radius: 6px;
  text-decoration: none;
  transition: background 0.2s;

  &:hover {
    background: ${theme.colors.ink.deep};
  }
`;

// ═══════════════════════════════════════════════════════════════════════════════
// HERO
// ═══════════════════════════════════════════════════════════════════════════════

const Hero = styled.section`
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: ${theme.spacing[20]} ${theme.spacing[10]};
  max-width: 1400px;
  margin: 0 auto;

  @media (max-width: 768px) {
    padding: ${theme.spacing[16]} ${theme.spacing[6]};
  }
`;

const HeroLabel = styled(motion.div)`
  font-family: ${theme.fonts.mono};
  font-size: 10px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.2em;
  text-transform: uppercase;
  color: ${theme.colors.ink.light};
  margin-bottom: ${theme.spacing[6]};
`;

const HeroTitle = styled(motion.h1)`
  font-family: ${theme.fonts.mono};
  font-size: clamp(2.5rem, 7vw, 5rem);
  font-weight: ${theme.fontWeights.bold};
  line-height: 1.05;
  letter-spacing: -0.03em;
  color: ${theme.colors.ink.black};
  margin-bottom: ${theme.spacing[8]};
  max-width: 900px;

  span {
    color: ${theme.colors.ink.light};
  }
`;

const HeroDescription = styled(motion.p)`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.lg};
  line-height: 1.7;
  color: ${theme.colors.ink.pencil};
  max-width: 560px;
  margin-bottom: ${theme.spacing[10]};
`;

const HeroActions = styled(motion.div)`
  display: flex;
  gap: ${theme.spacing[4]};
  align-items: center;
`;

const PrimaryBtn = styled(Link)`
  font-family: ${theme.fonts.mono};
  font-size: 12px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: ${theme.colors.paper.white};
  background: ${theme.colors.ink.black};
  padding: ${theme.spacing[4]} ${theme.spacing[6]};
  border-radius: 8px;
  text-decoration: none;
  transition: background 0.2s;

  &:hover {
    background: ${theme.colors.ink.deep};
  }
`;

const SecondaryBtn = styled.a`
  font-family: ${theme.fonts.mono};
  font-size: 12px;
  font-weight: ${theme.fontWeights.medium};
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: ${theme.colors.ink.graphite};
  padding: ${theme.spacing[4]} ${theme.spacing[6]};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: 8px;
  text-decoration: none;
  transition: all 0.2s;

  &:hover {
    border-color: ${theme.colors.ink.graphite};
    color: ${theme.colors.ink.black};
  }
`;

// ═══════════════════════════════════════════════════════════════════════════════
// SECTIONS
// ═══════════════════════════════════════════════════════════════════════════════

const Section = styled.section<{ $dark?: boolean }>`
  padding: ${theme.spacing[20]} ${theme.spacing[10]};
  background: ${(p) => p.$dark ? theme.colors.ink.black : theme.colors.paper.white};

  @media (max-width: 768px) {
    padding: ${theme.spacing[16]} ${theme.spacing[6]};
  }
`;

const SectionInner = styled.div`
  max-width: 1200px;
  margin: 0 auto;
`;

const SectionLabel = styled(motion.div)<{ $light?: boolean }>`
  font-family: ${theme.fonts.mono};
  font-size: 10px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.2em;
  text-transform: uppercase;
  color: ${(p) => p.$light ? theme.colors.ink.light : theme.colors.ink.pencil};
  margin-bottom: ${theme.spacing[4]};
`;

const SectionTitle = styled(motion.h2)<{ $light?: boolean }>`
  font-family: ${theme.fonts.mono};
  font-size: clamp(1.5rem, 4vw, 2.25rem);
  font-weight: ${theme.fontWeights.bold};
  line-height: 1.2;
  letter-spacing: -0.02em;
  color: ${(p) => p.$light ? theme.colors.paper.white : theme.colors.ink.black};
  margin-bottom: ${theme.spacing[6]};
  max-width: 700px;
`;

const SectionDesc = styled(motion.p)<{ $light?: boolean }>`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.base};
  line-height: 1.7;
  color: ${(p) => p.$light ? theme.colors.ink.light : theme.colors.ink.pencil};
  max-width: 600px;
`;

// ═══════════════════════════════════════════════════════════════════════════════
// PROBLEM CARDS
// ═══════════════════════════════════════════════════════════════════════════════

const CardGrid = styled.div`
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: ${theme.spacing[6]};
  margin-top: ${theme.spacing[12]};

  @media (max-width: 1024px) {
    grid-template-columns: repeat(2, 1fr);
  }

  @media (max-width: 640px) {
    grid-template-columns: 1fr;
  }
`;

const Card = styled(motion.div)`
  padding: ${theme.spacing[8]};
  background: ${theme.colors.paper.cream};
  border-radius: 12px;
`;

const CardNumber = styled.div<{ $accent?: boolean }>`
  font-family: ${theme.fonts.mono};
  font-size: 11px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: ${(p) => p.$accent ? theme.colors.status.supported : theme.colors.ink.light};
  margin-bottom: ${theme.spacing[4]};
`;

const CardTitle = styled.h3`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.base};
  font-weight: ${theme.fontWeights.semibold};
  color: ${theme.colors.ink.black};
  margin-bottom: ${theme.spacing[3]};
`;

const CardText = styled.p`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  line-height: 1.6;
  color: ${theme.colors.ink.pencil};
`;

// ═══════════════════════════════════════════════════════════════════════════════
// ARCHITECTURE
// ═══════════════════════════════════════════════════════════════════════════════

const ArchGrid = styled.div`
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: ${theme.spacing[16]};
  align-items: center;
  margin-top: ${theme.spacing[12]};

  @media (max-width: 1024px) {
    grid-template-columns: 1fr;
    gap: ${theme.spacing[10]};
  }
`;

const ArchDiagram = styled(motion.div)`
  background: ${theme.colors.ink.deep};
  border-radius: 16px;
  padding: ${theme.spacing[10]};
  display: flex;
  flex-direction: column;
  gap: ${theme.spacing[6]};
`;

const DiagramLayer = styled.div<{ $level: number }>`
  display: flex;
  gap: ${theme.spacing[3]};
  justify-content: center;
  padding-left: ${(p) => p.$level * 20}px;
  padding-right: ${(p) => p.$level * 20}px;
`;

const DiagramNode = styled(motion.div)<{ $highlight?: boolean }>`
  background: ${(p) => p.$highlight ? theme.colors.status.supported : theme.colors.ink.graphite};
  border: 1px solid ${(p) => p.$highlight ? 'rgba(122, 158, 122, 0.5)' : theme.colors.ink.light};
  border-radius: 8px;
  padding: ${theme.spacing[3]} ${theme.spacing[4]};
  font-family: ${theme.fonts.mono};
  font-size: 10px;
  font-weight: ${theme.fontWeights.medium};
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: ${theme.colors.paper.white};
  text-align: center;
  flex: 1;
  max-width: 140px;
`;

const DiagramConnector = styled.div`
  display: flex;
  justify-content: center;
  padding: ${theme.spacing[2]} 0;

  svg {
    width: 24px;
    height: 24px;
    color: ${theme.colors.ink.light};
    opacity: 0.5;
  }
`;

const FeatureList = styled.div`
  display: flex;
  flex-direction: column;
  gap: ${theme.spacing[6]};
`;

const Feature = styled(motion.div)`
  display: flex;
  gap: ${theme.spacing[4]};
`;

const FeatureIcon = styled.div`
  width: 32px;
  height: 32px;
  background: rgba(122, 158, 122, 0.1);
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;

  svg {
    width: 16px;
    height: 16px;
    color: ${theme.colors.status.supported};
  }
`;

const FeatureContent = styled.div``;

const FeatureTitle = styled.div`
  font-family: ${theme.fonts.mono};
  font-size: 12px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: ${theme.colors.paper.white};
  margin-bottom: ${theme.spacing[1]};
`;

const FeatureDesc = styled.div`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  color: ${theme.colors.ink.light};
  line-height: 1.5;
`;

// ═══════════════════════════════════════════════════════════════════════════════
// CWF COMPARISON
// ═══════════════════════════════════════════════════════════════════════════════

const CWFGrid = styled.div`
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: ${theme.spacing[8]};
  margin-top: ${theme.spacing[12]};

  @media (max-width: 768px) {
    grid-template-columns: 1fr;
  }
`;

const CodeBlock = styled(motion.div)<{ $type: 'before' | 'after' }>`
  background: ${(p) => p.$type === 'before' ? 'rgba(184, 112, 112, 0.03)' : 'rgba(122, 158, 122, 0.03)'};
  border: 1px solid ${(p) => p.$type === 'before' ? 'rgba(184, 112, 112, 0.15)' : 'rgba(122, 158, 122, 0.15)'};
  border-radius: 12px;
  overflow: hidden;
`;

const CodeHeader = styled.div<{ $type: 'before' | 'after' }>`
  background: ${(p) => p.$type === 'before' ? 'rgba(184, 112, 112, 0.08)' : 'rgba(122, 158, 122, 0.08)'};
  padding: ${theme.spacing[4]} ${theme.spacing[5]};
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid ${(p) => p.$type === 'before' ? 'rgba(184, 112, 112, 0.15)' : 'rgba(122, 158, 122, 0.15)'};
`;

const CodeLabel = styled.span`
  font-family: ${theme.fonts.mono};
  font-size: 10px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: ${theme.colors.ink.graphite};
`;

const TokenBadge = styled.span<{ $type: 'before' | 'after' }>`
  font-family: ${theme.fonts.mono};
  font-size: 10px;
  font-weight: ${theme.fontWeights.semibold};
  padding: ${theme.spacing[1]} ${theme.spacing[2]};
  border-radius: 4px;
  background: ${(p) => p.$type === 'before' ? 'rgba(184, 112, 112, 0.12)' : 'rgba(122, 158, 122, 0.12)'};
  color: ${(p) => p.$type === 'before' ? theme.colors.status.contradicted : theme.colors.status.supported};
`;

const CodePre = styled.pre`
  margin: 0;
  padding: ${theme.spacing[5]};
  font-family: ${theme.fonts.mono};
  font-size: 12px;
  line-height: 1.7;
  color: ${theme.colors.ink.graphite};
  overflow-x: auto;
  white-space: pre-wrap;
`;

const SavingsBanner = styled(motion.div)`
  display: flex;
  justify-content: center;
  margin-top: ${theme.spacing[8]};
`;

const SavingsInner = styled.div`
  display: flex;
  align-items: center;
  gap: ${theme.spacing[4]};
  padding: ${theme.spacing[4]} ${theme.spacing[8]};
  background: rgba(122, 158, 122, 0.08);
  border: 1px solid rgba(122, 158, 122, 0.2);
  border-radius: 100px;
`;

const SavingsValue = styled.span`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xl};
  font-weight: ${theme.fontWeights.bold};
  color: ${theme.colors.status.supported};
`;

const SavingsText = styled.span`
  font-family: ${theme.fonts.mono};
  font-size: 11px;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: ${theme.colors.ink.pencil};
`;

// ═══════════════════════════════════════════════════════════════════════════════
// DEMO
// ═══════════════════════════════════════════════════════════════════════════════

const DemoBox = styled.div`
  margin-top: ${theme.spacing[12]};
  background: ${theme.colors.paper.cream};
  border: 1px solid ${theme.colors.border.light};
  border-radius: 16px;
  overflow: hidden;
`;

const DemoHeader = styled.div`
  background: ${theme.colors.ink.black};
  padding: ${theme.spacing[4]} ${theme.spacing[6]};
  display: flex;
  align-items: center;
  gap: ${theme.spacing[4]};
`;

const DemoDots = styled.div`
  display: flex;
  gap: 6px;

  span {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    &:nth-child(1) { background: #ff5f57; }
    &:nth-child(2) { background: #febc2e; }
    &:nth-child(3) { background: #28c840; }
  }
`;

const DemoTitle = styled.span`
  font-family: ${theme.fonts.mono};
  font-size: 11px;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: ${theme.colors.ink.light};
`;

const DemoContent = styled.div`
  padding: ${theme.spacing[8]};
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: ${theme.spacing[8]};

  @media (max-width: 768px) {
    grid-template-columns: 1fr;
  }
`;

const DemoColumn = styled.div``;

const DemoLabel = styled.label`
  display: block;
  font-family: ${theme.fonts.mono};
  font-size: 10px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: ${theme.colors.ink.pencil};
  margin-bottom: ${theme.spacing[3]};
`;

const DemoTextarea = styled.textarea`
  width: 100%;
  min-height: 180px;
  padding: ${theme.spacing[4]};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: 8px;
  font-family: ${theme.fonts.journal};
  font-size: ${theme.fontSizes.sm};
  line-height: 1.6;
  resize: vertical;
  background: ${theme.colors.paper.white};

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
  }
`;

const DemoOutput = styled.div`
  width: 100%;
  min-height: 180px;
  padding: ${theme.spacing[4]};
  border: 1px solid ${theme.colors.border.light};
  border-radius: 8px;
  font-family: ${theme.fonts.mono};
  font-size: 11px;
  line-height: 1.7;
  background: ${theme.colors.paper.white};
  color: ${theme.colors.ink.graphite};
  white-space: pre-wrap;
`;

const DemoBtn = styled.button<{ $loading?: boolean }>`
  width: 100%;
  margin-top: ${theme.spacing[4]};
  padding: ${theme.spacing[3]} ${theme.spacing[4]};
  font-family: ${theme.fonts.mono};
  font-size: 11px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: ${theme.colors.paper.white};
  background: ${theme.colors.ink.black};
  border: none;
  border-radius: 8px;
  cursor: ${(p) => p.$loading ? 'wait' : 'pointer'};
  transition: all 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: ${theme.spacing[2]};
  opacity: ${(p) => p.$loading ? 0.8 : 1};

  &:hover:not(:disabled) {
    background: ${theme.colors.ink.deep};
    transform: translateY(-1px);
  }

  &:active:not(:disabled) {
    transform: translateY(0);
  }

  &:disabled {
    cursor: not-allowed;
    opacity: 0.5;
  }
`;

const DemoSpinner = styled.div`
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: white;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;

  @keyframes spin {
    to { transform: rotate(360deg); }
  }
`;

// ═══════════════════════════════════════════════════════════════════════════════
// TIMELINE
// ═══════════════════════════════════════════════════════════════════════════════

const Timeline = styled.div`
  margin-top: ${theme.spacing[12]};
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: ${theme.spacing[6]};

  @media (max-width: 1024px) {
    grid-template-columns: repeat(2, 1fr);
  }

  @media (max-width: 640px) {
    grid-template-columns: 1fr;
  }
`;

const TimelineCard = styled(motion.div)`
  position: relative;
`;

const TimelineNum = styled.div`
  font-family: ${theme.fonts.mono};
  font-size: 10px;
  font-weight: ${theme.fontWeights.semibold};
  letter-spacing: 0.15em;
  text-transform: uppercase;
  color: ${theme.colors.status.supported};
  margin-bottom: ${theme.spacing[3]};
`;

const TimelineTitle = styled.h4`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.semibold};
  color: ${theme.colors.paper.white};
  margin-bottom: ${theme.spacing[2]};
`;

const TimelineText = styled.p`
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  line-height: 1.6;
  color: ${theme.colors.ink.light};
`;

// ═══════════════════════════════════════════════════════════════════════════════
// FOOTER
// ═══════════════════════════════════════════════════════════════════════════════

const Footer = styled.footer`
  padding: ${theme.spacing[16]} ${theme.spacing[10]};
  background: ${theme.colors.ink.black};
  text-align: center;
`;

const FooterQuote = styled.blockquote`
  font-family: ${theme.fonts.journal};
  font-size: ${theme.fontSizes.lg};
  font-style: italic;
  color: ${theme.colors.ink.light};
  max-width: 600px;
  margin: 0 auto ${theme.spacing[10]};
  line-height: 1.7;

  &::before, &::after {
    content: '"';
    color: ${theme.colors.status.supported};
  }
`;

const FooterMeta = styled.p`
  font-family: ${theme.fonts.mono};
  font-size: 10px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: ${theme.colors.ink.pencil};
`;

// ═══════════════════════════════════════════════════════════════════════════════
// ICONS
// ═══════════════════════════════════════════════════════════════════════════════

const CheckIcon = () => (
  <svg viewBox="0 0 16 16" fill="currentColor">
    <path d="M13.78 4.22a.75.75 0 010 1.06l-7.25 7.25a.75.75 0 01-1.06 0L2.22 9.28a.75.75 0 011.06-1.06L6 10.94l6.72-6.72a.75.75 0 011.06 0z"/>
  </svg>
);

const ArrowIcon = () => (
  <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2">
    <path d="M8 3v10M4 9l4 4 4-4"/>
  </svg>
);

// ═══════════════════════════════════════════════════════════════════════════════
// COMPONENT
// ═══════════════════════════════════════════════════════════════════════════════

export const Landing: React.FC = () => {
  const heroRef = useRef(null);
  const archRef = useRef(null);
  const cwfRef = useRef(null);

  const heroInView = useInView(heroRef, { once: true });
  const archInView = useInView(archRef, { once: true, margin: "-100px" });
  const cwfInView = useInView(cwfRef, { once: true, margin: "-100px" });

  const [input, setInput] = useState("I believe the main threat is Company Y's pricing.\n\nHypothesis: They'll undercut us in Q3.\n\n- Competitor pricing is static\n- Customers are price-sensitive\n\nReflection: Need to validate these assumptions.");
  const [output, setOutput] = useState("");
  const [isConverting, setIsConverting] = useState(false);

  const convert = () => {
    setIsConverting(true);

    // Simulate processing delay for UX
    setTimeout(() => {
      const lines = input.split('\n').filter(l => l.trim());
      let cwf = "SESSION|Market Analysis|analysis|Evaluate positioning\n";
      let entryCount = 0;

      lines.forEach(line => {
        const trimmed = line.trim();
        const lower = trimmed.toLowerCase();

        // Baseline patterns: "I believe", "I think", "My view is", "In my opinion"
        if (/^(i believe|i think|my view is|in my opinion|i feel that)/i.test(lower)) {
          const content = trimmed.replace(/^(i believe|i think|my view is|in my opinion|i feel that)\s*/i, '');
          cwf += `BASELINE|${content}|0.7\n`;
          entryCount++;
        }
        // Hypothesis patterns: "Hypothesis:", "Theory:", "Prediction:"
        else if (/^(hypothesis|theory|prediction|expectation)[\s:]/i.test(lower)) {
          const content = trimmed.replace(/^(hypothesis|theory|prediction|expectation)[\s:]+/i, '');
          cwf += `HYPO|${content}|0.6\n`;
          entryCount++;
        }
        // Assumption patterns: bullet points, "Assuming", "Given that"
        else if (/^[-•*]\s+/.test(trimmed)) {
          const content = trimmed.replace(/^[-•*]\s+/, '');
          cwf += `ASMP|U|${content}\n`;
          entryCount++;
        }
        else if (/^(assuming|given that|if we assume)/i.test(lower)) {
          const content = trimmed.replace(/^(assuming|given that|if we assume)\s*/i, '');
          cwf += `ASMP|U|${content}\n`;
          entryCount++;
        }
        // Reflection patterns: "Reflection:", "Upon reflection", "Looking back"
        else if (/^(reflection|upon reflection|looking back|on second thought)[\s:]/i.test(lower)) {
          const content = trimmed.replace(/^(reflection|upon reflection|looking back|on second thought)[\s:]+/i, '');
          cwf += `REFL|${content}\n`;
          entryCount++;
        }
        // Challenge patterns: "But what if", "However", "On the other hand"
        else if (/^(but what if|however|on the other hand|alternatively)/i.test(lower)) {
          const content = trimmed.replace(/^(but what if|however|on the other hand|alternatively)[\s,]*/i, '');
          cwf += `CHAL|devils_advocate|${content}\n`;
          entryCount++;
        }
        // Synthesis patterns: "In conclusion", "To summarize", "Overall"
        else if (/^(in conclusion|to summarize|overall|in summary)/i.test(lower)) {
          const content = trimmed.replace(/^(in conclusion|to summarize|overall|in summary)[\s,]*/i, '');
          cwf += `SYNTH|${content}\n`;
          entryCount++;
        }
        // Fallback: treat as general content if it's substantial
        else if (trimmed.length > 20 && entryCount === 0) {
          cwf += `BASELINE|${trimmed}|0.5\n`;
          entryCount++;
        }
      });

      setOutput(cwf);
      setIsConverting(false);
    }, 300);
  };

  return (
    <Page>
      {/* Header */}
      <Header>
        <Logo to="/">
          <LogoMark>AI</LogoMark>
          AI&I
        </Logo>
        <Nav>
          <NavLink href="#why">WHY</NavLink>
          <NavLink href="#how">HOW</NavLink>
          <NavLink href="#cwf">CWF</NavLink>
          <NavLink href="#demo">DEMO</NavLink>
        </Nav>
        <AuthNav>
          <SignInLink to="/login">SIGN IN</SignInLink>
          <GetStartedBtn to="/register">GET STARTED</GetStartedBtn>
        </AuthNav>
      </Header>

      {/* Hero */}
      <Hero ref={heroRef}>
        <HeroLabel
          initial={{ opacity: 0 }}
          animate={heroInView ? { opacity: 1 } : {}}
          transition={{ duration: 0.6 }}
        >
          POWERED BY CLAUDE · MCP NATIVE · 78% STORAGE SAVINGS
        </HeroLabel>

        <HeroTitle
          initial={{ opacity: 0, y: 24 }}
          animate={heroInView ? { opacity: 1, y: 0 } : {}}
          transition={{ duration: 0.7, delay: 0.1 }}
        >
          Your thoughts.<br />
          <span>Then</span> Claude's.
        </HeroTitle>

        <HeroDescription
          initial={{ opacity: 0, y: 20 }}
          animate={heroInView ? { opacity: 1, y: 0 } : {}}
          transition={{ duration: 0.6, delay: 0.2 }}
        >
          AI&I is a cognitive journal that captures your baseline beliefs
          before you ask AI. Track assumptions. Get Socratic challenges.
          Measure your intellectual autonomy with the Cognitive Symbiosis Index.
        </HeroDescription>

        <HeroActions
          initial={{ opacity: 0, y: 16 }}
          animate={heroInView ? { opacity: 1, y: 0 } : {}}
          transition={{ duration: 0.5, delay: 0.3 }}
        >
          <PrimaryBtn to="/register">START FREE</PrimaryBtn>
          <SecondaryBtn href="#demo">SEE HOW IT WORKS</SecondaryBtn>
        </HeroActions>
      </Hero>

      {/* Why Section */}
      <Section id="why">
        <SectionInner>
          <SectionLabel {...slideUp}>THE PROBLEM</SectionLabel>
          <SectionTitle {...slideUp}>
            Every time you ask AI first, you forget what you knew.
          </SectionTitle>
          <SectionDesc {...slideUp}>
            Claude is brilliant. But using it wrong makes you intellectually lazy.
            AI&I ensures you think first, then collaborate - growing stronger with each interaction.
          </SectionDesc>

          <CardGrid>
            <Card
              initial={{ opacity: 0, y: 20 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.5 }}
            >
              <CardNumber>PROBLEM 01</CardNumber>
              <CardTitle>Baseline Erosion</CardTitle>
              <CardText>
                When you ask AI before thinking, you never discover what you already know.
                Your intellectual baseline fades. You become dependent, not enhanced.
              </CardText>
            </Card>

            <Card
              initial={{ opacity: 0, y: 20 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.5, delay: 0.1 }}
            >
              <CardNumber>PROBLEM 02</CardNumber>
              <CardTitle>Invisible Assumptions</CardTitle>
              <CardText>
                Every decision rests on hidden assumptions. Without tracking them,
                you build confident conclusions on shaky foundations that crumble under pressure.
              </CardText>
            </Card>

            <Card
              initial={{ opacity: 0, y: 20 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ duration: 0.5, delay: 0.2 }}
            >
              <CardNumber $accent>SOLUTION</CardNumber>
              <CardTitle>Cognitive Symbiosis</CardTitle>
              <CardText>
                AI&I captures your thinking before you ask Claude.
                It challenges your assumptions with Socratic questions.
                You stay sharp. AI makes you sharper.
              </CardText>
            </Card>
          </CardGrid>
        </SectionInner>
      </Section>

      {/* Architecture Section */}
      <Section $dark id="how" ref={archRef}>
        <SectionInner>
          <SectionLabel $light {...slideUp}>CLAUDE-NATIVE ARCHITECTURE</SectionLabel>
          <SectionTitle $light {...slideUp}>
            MCP server for Claude Desktop. Zero-copy for speed.
          </SectionTitle>
          <SectionDesc $light {...slideUp}>
            AI&I integrates directly with Claude via the Model Context Protocol.
            Your cognitive journal becomes part of Claude's context - instantly available in every conversation.
          </SectionDesc>

          <ArchGrid>
            <ArchDiagram
              initial={{ opacity: 0, scale: 0.98 }}
              animate={archInView ? { opacity: 1, scale: 1 } : {}}
              transition={{ duration: 0.6 }}
            >
              <DiagramLayer $level={0}>
                <DiagramNode $highlight>YOUR BASELINE</DiagramNode>
              </DiagramLayer>

              <DiagramConnector><ArrowIcon /></DiagramConnector>

              <DiagramLayer $level={1}>
                <DiagramNode>BELIEFS</DiagramNode>
                <DiagramNode>HYPOTHESES</DiagramNode>
                <DiagramNode>ASSUMPTIONS</DiagramNode>
              </DiagramLayer>

              <DiagramConnector><ArrowIcon /></DiagramConnector>

              <DiagramLayer $level={2}>
                <DiagramNode>CWF FORMAT</DiagramNode>
                <DiagramNode>MCP SERVER</DiagramNode>
              </DiagramLayer>

              <DiagramConnector><ArrowIcon /></DiagramConnector>

              <DiagramLayer $level={3}>
                <DiagramNode $highlight>CLAUDE OPUS 4</DiagramNode>
              </DiagramLayer>
            </ArchDiagram>

            <FeatureList>
              <Feature
                initial={{ opacity: 0, x: 20 }}
                animate={archInView ? { opacity: 1, x: 0 } : {}}
                transition={{ duration: 0.5, delay: 0.2 }}
              >
                <FeatureIcon><CheckIcon /></FeatureIcon>
                <FeatureContent>
                  <FeatureTitle>MCP INTEGRATION</FeatureTitle>
                  <FeatureDesc>Use with Claude Desktop. Your journal is always in context.</FeatureDesc>
                </FeatureContent>
              </Feature>

              <Feature
                initial={{ opacity: 0, x: 20 }}
                animate={archInView ? { opacity: 1, x: 0 } : {}}
                transition={{ duration: 0.5, delay: 0.3 }}
              >
                <FeatureIcon><CheckIcon /></FeatureIcon>
                <FeatureContent>
                  <FeatureTitle>BROTLI + BINARY</FeatureTitle>
                  <FeatureDesc>78% storage savings. Zero-copy binary format with fast decompression.</FeatureDesc>
                </FeatureContent>
              </Feature>

              <Feature
                initial={{ opacity: 0, x: 20 }}
                animate={archInView ? { opacity: 1, x: 0 } : {}}
                transition={{ duration: 0.5, delay: 0.4 }}
              >
                <FeatureIcon><CheckIcon /></FeatureIcon>
                <FeatureContent>
                  <FeatureTitle>SOCRATIC CHALLENGES</FeatureTitle>
                  <FeatureDesc>Devil's advocate, blind spot explorer, Feynman tutor, logic auditor.</FeatureDesc>
                </FeatureContent>
              </Feature>

              <Feature
                initial={{ opacity: 0, x: 20 }}
                animate={archInView ? { opacity: 1, x: 0 } : {}}
                transition={{ duration: 0.5, delay: 0.5 }}
              >
                <FeatureIcon><CheckIcon /></FeatureIcon>
                <FeatureContent>
                  <FeatureTitle>CSI SCORE</FeatureTitle>
                  <FeatureDesc>Measure your intellectual autonomy over time.</FeatureDesc>
                </FeatureContent>
              </Feature>
            </FeatureList>
          </ArchGrid>
        </SectionInner>
      </Section>

      {/* CWF Section */}
      <Section id="cwf" ref={cwfRef}>
        <SectionInner>
          <SectionLabel {...slideUp}>COGNITIVE WIRE FORMAT</SectionLabel>
          <SectionTitle {...slideUp}>
            78% smaller storage. 50% fewer tokens. Zero data loss.
          </SectionTitle>
          <SectionDesc {...slideUp}>
            CWF is a pipe-delimited format optimized for Claude's context window.
            With Brotli compression, your entire cognitive history fits in minimal space.
          </SectionDesc>

          <CWFGrid>
            <CodeBlock
              $type="before"
              initial={{ opacity: 0, x: -20 }}
              animate={cwfInView ? { opacity: 1, x: 0 } : {}}
              transition={{ duration: 0.5 }}
            >
              <CodeHeader $type="before">
                <CodeLabel>TRADITIONAL JSON</CodeLabel>
                <TokenBadge $type="before">3195 BYTES</TokenBadge>
              </CodeHeader>
              <CodePre>{`{
  "session": {
    "title": "Career Decision",
    "type": "analysis"
  },
  "entries": [
    {
      "type": "baseline",
      "content": "I believe switching jobs now is risky",
      "confidence": 0.7
    },
    {
      "type": "assumption",
      "status": "unverified",
      "content": "The market is unstable"
    }
  ]
}`}</CodePre>
            </CodeBlock>

            <CodeBlock
              $type="after"
              initial={{ opacity: 0, x: 20 }}
              animate={cwfInView ? { opacity: 1, x: 0 } : {}}
              transition={{ duration: 0.5, delay: 0.1 }}
            >
              <CodeHeader $type="after">
                <CodeLabel>CWF + BROTLI</CodeLabel>
                <TokenBadge $type="after">684 BYTES</TokenBadge>
              </CodeHeader>
              <CodePre>{`SESSION|Career Decision|analysis|Evaluate job change
BASELINE|Switching jobs now is risky|0.7
ASMP|U|The market is unstable
ASMP|Q|My skills are transferable
CHAL|devils_advocate|What if staying is riskier?
REFL|The fear may be loss aversion, not logic`}</CodePre>
            </CodeBlock>
          </CWFGrid>

          <SavingsBanner
            initial={{ opacity: 0, y: 16 }}
            animate={cwfInView ? { opacity: 1, y: 0 } : {}}
            transition={{ duration: 0.5, delay: 0.3 }}
          >
            <SavingsInner>
              <SavingsValue>78%</SavingsValue>
              <SavingsText>STORAGE SAVINGS (VERIFIED BY 31 TESTS)</SavingsText>
            </SavingsInner>
          </SavingsBanner>
        </SectionInner>
      </Section>

      {/* Demo Section */}
      <Section id="demo">
        <SectionInner>
          <SectionLabel {...slideUp}>LIVE DEMO</SectionLabel>
          <SectionTitle {...slideUp}>
            See CWF conversion in action
          </SectionTitle>
          <SectionDesc {...slideUp}>
            Enter your thoughts and watch them transform into
            token-efficient Cognitive Wire Format.
          </SectionDesc>

          <DemoBox>
            <DemoHeader>
              <DemoDots><span /><span /><span /></DemoDots>
              <DemoTitle>CWF CONVERTER</DemoTitle>
            </DemoHeader>

            <DemoContent>
              <DemoColumn>
                <DemoLabel>YOUR THINKING</DemoLabel>
                <DemoTextarea
                  value={input}
                  onChange={(e) => setInput(e.target.value)}
                  placeholder="Enter your thoughts..."
                />
                <DemoBtn onClick={convert} disabled={isConverting} $loading={isConverting}>
                  {isConverting ? <><DemoSpinner /> CONVERTING...</> : 'CONVERT TO CWF'}
                </DemoBtn>
              </DemoColumn>

              <DemoColumn>
                <DemoLabel>CWF OUTPUT</DemoLabel>
                <DemoOutput>
                  {output || "Click convert to see output..."}
                </DemoOutput>
              </DemoColumn>
            </DemoContent>
          </DemoBox>
        </SectionInner>
      </Section>

      {/* How We Built It */}
      <Section $dark>
        <SectionInner>
          <SectionLabel $light {...slideUp}>THE JOURNEY</SectionLabel>
          <SectionTitle $light {...slideUp}>
            From research to reality
          </SectionTitle>

          <Timeline>
            <TimelineCard
              initial={{ opacity: 0, y: 20 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
            >
              <TimelineNum>PHASE 01</TimelineNum>
              <TimelineTitle>The Insight</TimelineTitle>
              <TimelineText>
                Traditional AI context is wasteful. JSON serialization,
                tokenization, re-embedding every request.
              </TimelineText>
            </TimelineCard>

            <TimelineCard
              initial={{ opacity: 0, y: 20 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ delay: 0.1 }}
            >
              <TimelineNum>PHASE 02</TimelineNum>
              <TimelineTitle>Zero-Copy Arena</TimelineTitle>
              <TimelineText>
                Inspired by Cap'n Proto. Binary memory structure
                with pre-computed CWF cache. No serialization.
              </TimelineText>
            </TimelineCard>

            <TimelineCard
              initial={{ opacity: 0, y: 20 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ delay: 0.2 }}
            >
              <TimelineNum>PHASE 03</TimelineNum>
              <TimelineTitle>CWF Format</TimelineTitle>
              <TimelineText>
                Pipe-delimited, type-prefixed, truncation-aware.
                50% token savings without losing semantics.
              </TimelineText>
            </TimelineCard>

            <TimelineCard
              initial={{ opacity: 0, y: 20 }}
              whileInView={{ opacity: 1, y: 0 }}
              viewport={{ once: true }}
              transition={{ delay: 0.3 }}
            >
              <TimelineNum>PHASE 04</TimelineNum>
              <TimelineTitle>Philosophy</TimelineTitle>
              <TimelineText>
                Cognitive growth, not task completion. Baseline capture,
                assumption tracking, Socratic challenges.
              </TimelineText>
            </TimelineCard>
          </Timeline>
        </SectionInner>
      </Section>

      {/* Footer */}
      <Footer>
        <FooterQuote>
          AI&I is not a productivity assistant. It is a cognitive gym - ensuring
          that the 'I' in the partnership never fades, but grows stronger.
        </FooterQuote>
        <FooterMeta>OVASABI STUDIOS / 2026</FooterMeta>
      </Footer>
    </Page>
  );
};

export default Landing;
