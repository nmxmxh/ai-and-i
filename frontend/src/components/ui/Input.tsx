/**
 * Custom Input Component
 *
 * A styled input with label, validation, icons, and animation.
 */

import { motion } from "framer-motion";
import React, { forwardRef, useId, useState } from "react";
import styled, { css } from "styled-components";
import { theme } from "../../styles/theme";

// ═══════════════════════════════════════════════════════════════════════════════
// TYPES
// ═══════════════════════════════════════════════════════════════════════════════

export interface InputProps
  extends Omit<React.InputHTMLAttributes<HTMLInputElement>, "size"> {
  label?: string;
  error?: string;
  hint?: string;
  leftIcon?: React.ReactNode;
  rightIcon?: React.ReactNode;
  size?: "sm" | "md" | "lg";
  variant?: "default" | "filled" | "ghost";
  fullWidth?: boolean;
}

export interface TextAreaProps
  extends React.TextareaHTMLAttributes<HTMLTextAreaElement> {
  label?: string;
  error?: string;
  hint?: string;
  size?: "sm" | "md" | "lg";
  variant?: "default" | "filled" | "ghost";
  fullWidth?: boolean;
  autoResize?: boolean;
}

// ═══════════════════════════════════════════════════════════════════════════════
// STYLED COMPONENTS
// ═══════════════════════════════════════════════════════════════════════════════

const Container = styled.div<{ $fullWidth: boolean }>`
  display: flex;
  flex-direction: column;
  width: ${(p) => (p.$fullWidth ? "100%" : "auto")};
`;

const Label = styled.label`
  display: block;
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.medium};
  color: ${theme.colors.ink.graphite};
  margin-bottom: ${theme.spacing[2]};
`;

const InputWrapper = styled.div<{ $hasError: boolean; $isFocused: boolean }>`
  position: relative;
  display: flex;
  align-items: center;
  transition: all ${theme.transitions.fast};
`;

const sizeStyles = {
  sm: css`
    padding: ${theme.spacing[2]} ${theme.spacing[3]};
    font-size: ${theme.fontSizes.sm};
  `,
  md: css`
    padding: ${theme.spacing[3]} ${theme.spacing[4]};
    font-size: ${theme.fontSizes.base};
  `,
  lg: css`
    padding: ${theme.spacing[4]} ${theme.spacing[5]};
    font-size: ${theme.fontSizes.lg};
  `,
};

const variantStyles = {
  default: css<{ $hasError: boolean; $isFocused: boolean }>`
    background: ${theme.colors.background.elevated};
    border: 1px solid
      ${(p) =>
        p.$hasError
          ? theme.colors.status.contradicted
          : p.$isFocused
          ? theme.colors.ink.graphite
          : theme.colors.border.medium};

    &:hover:not(:disabled) {
      border-color: ${(p) =>
        p.$hasError ? theme.colors.status.contradicted : theme.colors.ink.pencil};
    }
  `,
  filled: css<{ $hasError: boolean; $isFocused: boolean }>`
    background: ${theme.colors.background.secondary};
    border: 1px solid transparent;

    &:hover:not(:disabled) {
      background: rgba(0, 0, 0, 0.03);
    }

    ${(p) =>
      p.$isFocused &&
      css`
        background: ${theme.colors.background.elevated};
        border-color: ${theme.colors.ink.graphite};
      `}
  `,
  ghost: css<{ $hasError: boolean; $isFocused: boolean }>`
    background: transparent;
    border: none;
    border-bottom: 1px solid
      ${(p) =>
        p.$hasError
          ? theme.colors.status.contradicted
          : p.$isFocused
          ? theme.colors.ink.graphite
          : theme.colors.border.medium};
    border-radius: 0;
  `,
};

const StyledInput = styled.input<{
  $size: "sm" | "md" | "lg";
  $variant: "default" | "filled" | "ghost";
  $hasError: boolean;
  $isFocused: boolean;
  $hasLeftIcon: boolean;
  $hasRightIcon: boolean;
}>`
  flex: 1;
  width: 100%;
  font-family: ${theme.fonts.body};
  color: ${theme.colors.ink.deep};
  border-radius: ${theme.borderRadius.md};
  transition: all ${theme.transitions.fast};

  ${(p) => sizeStyles[p.$size]}
  ${(p) => variantStyles[p.$variant]}

  padding-left: ${(p) =>
    p.$hasLeftIcon
      ? p.$size === "sm"
        ? theme.spacing[8]
        : p.$size === "lg"
        ? theme.spacing[12]
        : theme.spacing[10]
      : undefined};

  padding-right: ${(p) =>
    p.$hasRightIcon
      ? p.$size === "sm"
        ? theme.spacing[8]
        : p.$size === "lg"
        ? theme.spacing[12]
        : theme.spacing[10]
      : undefined};

  &:focus {
    outline: none;
    box-shadow: ${(p) =>
      p.$variant !== "ghost" ? "0 0 0 3px rgba(0, 0, 0, 0.05)" : "none"};
  }

  &::placeholder {
    color: ${theme.colors.ink.light};
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;

const StyledTextArea = styled.textarea<{
  $size: "sm" | "md" | "lg";
  $variant: "default" | "filled" | "ghost";
  $hasError: boolean;
  $isFocused: boolean;
  $autoResize: boolean;
}>`
  width: 100%;
  font-family: ${theme.fonts.journal};
  color: ${theme.colors.ink.deep};
  border-radius: ${theme.borderRadius.md};
  transition: all ${theme.transitions.fast};
  resize: ${(p) => (p.$autoResize ? "none" : "vertical")};
  min-height: ${(p) =>
    p.$size === "sm" ? "80px" : p.$size === "lg" ? "160px" : "120px"};

  ${(p) => sizeStyles[p.$size]}
  ${(p) => variantStyles[p.$variant]}

  &:focus {
    outline: none;
    box-shadow: ${(p) =>
      p.$variant !== "ghost" ? "0 0 0 3px rgba(0, 0, 0, 0.05)" : "none"};
  }

  &::placeholder {
    color: ${theme.colors.ink.light};
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;

const IconWrapper = styled.span<{
  $position: "left" | "right";
  $size: "sm" | "md" | "lg";
}>`
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  ${(p) =>
    p.$position === "left"
      ? `left: ${p.$size === "sm" ? theme.spacing[2] : theme.spacing[3]};`
      : `right: ${p.$size === "sm" ? theme.spacing[2] : theme.spacing[3]};`}
  display: flex;
  align-items: center;
  justify-content: center;
  color: ${theme.colors.ink.pencil};
  pointer-events: none;

  svg {
    width: ${(p) => (p.$size === "sm" ? "14px" : p.$size === "lg" ? "20px" : "16px")};
    height: ${(p) => (p.$size === "sm" ? "14px" : p.$size === "lg" ? "20px" : "16px")};
  }
`;

const HintText = styled.span`
  display: block;
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.ink.pencil};
  margin-top: ${theme.spacing[1]};
`;

const ErrorText = styled(motion.span)`
  display: block;
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.status.contradicted};
  margin-top: ${theme.spacing[1]};
`;

const CharacterCount = styled.span<{ $isNearLimit: boolean; $isOverLimit: boolean }>`
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${(p) =>
    p.$isOverLimit
      ? theme.colors.status.contradicted
      : p.$isNearLimit
      ? theme.colors.status.questioned
      : theme.colors.ink.light};
  margin-top: ${theme.spacing[1]};
  text-align: right;
`;

const FooterRow = styled.div`
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
`;

// ═══════════════════════════════════════════════════════════════════════════════
// INPUT COMPONENT
// ═══════════════════════════════════════════════════════════════════════════════

export const Input = forwardRef<HTMLInputElement, InputProps>(
  (
    {
      label,
      error,
      hint,
      leftIcon,
      rightIcon,
      size = "md",
      variant = "default",
      fullWidth = true,
      className,
      ...props
    },
    ref
  ) => {
    const [isFocused, setIsFocused] = useState(false);
    const id = useId();

    return (
      <Container $fullWidth={fullWidth} className={className}>
        {label && <Label htmlFor={id}>{label}</Label>}

        <InputWrapper $hasError={!!error} $isFocused={isFocused}>
          {leftIcon && (
            <IconWrapper $position="left" $size={size}>
              {leftIcon}
            </IconWrapper>
          )}

          <StyledInput
            ref={ref}
            id={id}
            $size={size}
            $variant={variant}
            $hasError={!!error}
            $isFocused={isFocused}
            $hasLeftIcon={!!leftIcon}
            $hasRightIcon={!!rightIcon}
            onFocus={(e) => {
              setIsFocused(true);
              props.onFocus?.(e);
            }}
            onBlur={(e) => {
              setIsFocused(false);
              props.onBlur?.(e);
            }}
            {...props}
          />

          {rightIcon && (
            <IconWrapper $position="right" $size={size}>
              {rightIcon}
            </IconWrapper>
          )}
        </InputWrapper>

        {(error || hint) && (
          <FooterRow>
            {error ? (
              <ErrorText
                initial={{ opacity: 0, y: -4 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0 }}
              >
                {error}
              </ErrorText>
            ) : hint ? (
              <HintText>{hint}</HintText>
            ) : null}
          </FooterRow>
        )}
      </Container>
    );
  }
);

Input.displayName = "Input";

// ═══════════════════════════════════════════════════════════════════════════════
// TEXTAREA COMPONENT
// ═══════════════════════════════════════════════════════════════════════════════

export const TextArea = forwardRef<HTMLTextAreaElement, TextAreaProps>(
  (
    {
      label,
      error,
      hint,
      size = "md",
      variant = "default",
      fullWidth = true,
      autoResize = false,
      maxLength,
      className,
      value,
      ...props
    },
    ref
  ) => {
    const [isFocused, setIsFocused] = useState(false);
    const id = useId();

    const charCount = typeof value === "string" ? value.length : 0;
    const isNearLimit = maxLength ? charCount > maxLength * 0.8 : false;
    const isOverLimit = maxLength ? charCount > maxLength : false;

    return (
      <Container $fullWidth={fullWidth} className={className}>
        {label && <Label htmlFor={id}>{label}</Label>}

        <StyledTextArea
          ref={ref}
          id={id}
          value={value}
          $size={size}
          $variant={variant}
          $hasError={!!error}
          $isFocused={isFocused}
          $autoResize={autoResize}
          maxLength={maxLength}
          onFocus={(e) => {
            setIsFocused(true);
            props.onFocus?.(e);
          }}
          onBlur={(e) => {
            setIsFocused(false);
            props.onBlur?.(e);
          }}
          {...props}
        />

        <FooterRow>
          <div>
            {error ? (
              <ErrorText
                initial={{ opacity: 0, y: -4 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0 }}
              >
                {error}
              </ErrorText>
            ) : hint ? (
              <HintText>{hint}</HintText>
            ) : null}
          </div>

          {maxLength && (
            <CharacterCount $isNearLimit={isNearLimit} $isOverLimit={isOverLimit}>
              {charCount}/{maxLength}
            </CharacterCount>
          )}
        </FooterRow>
      </Container>
    );
  }
);

TextArea.displayName = "TextArea";

export default Input;
