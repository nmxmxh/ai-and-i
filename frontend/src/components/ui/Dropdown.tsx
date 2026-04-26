/**
 * Custom Dropdown Component
 *
 * A styled dropdown with keyboard navigation, search, and animation.
 */

import { AnimatePresence, motion } from "framer-motion";
import React, { useCallback, useEffect, useRef, useState } from "react";
import styled from "styled-components";
import { theme } from "../../styles/theme";

// ═══════════════════════════════════════════════════════════════════════════════
// TYPES
// ═══════════════════════════════════════════════════════════════════════════════

export interface DropdownOption {
  value: string;
  label: string;
  description?: string;
  icon?: React.ReactNode;
  disabled?: boolean;
}

export interface DropdownProps {
  options: DropdownOption[];
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  label?: string;
  disabled?: boolean;
  error?: string;
  size?: "sm" | "md" | "lg";
  searchable?: boolean;
  className?: string;
}

// ═══════════════════════════════════════════════════════════════════════════════
// STYLED COMPONENTS
// ═══════════════════════════════════════════════════════════════════════════════

const Container = styled.div`
  position: relative;
  width: 100%;
`;

const Label = styled.label`
  display: block;
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.medium};
  color: ${theme.colors.ink.graphite};
  margin-bottom: ${theme.spacing[2]};
`;

const TriggerButton = styled.button<{
  $size: "sm" | "md" | "lg";
  $isOpen: boolean;
  $hasError: boolean;
  $disabled: boolean;
}>`
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: ${theme.spacing[2]};
  padding: ${(p) =>
    p.$size === "sm"
      ? `${theme.spacing[2]} ${theme.spacing[3]}`
      : p.$size === "lg"
      ? `${theme.spacing[4]} ${theme.spacing[5]}`
      : `${theme.spacing[3]} ${theme.spacing[4]}`};
  background: ${theme.colors.background.elevated};
  border: 1px solid ${(p) =>
    p.$hasError
      ? theme.colors.status.contradicted
      : p.$isOpen
      ? theme.colors.ink.graphite
      : theme.colors.border.medium};
  border-radius: ${theme.borderRadius.md};
  font-family: ${theme.fonts.body};
  font-size: ${(p) =>
    p.$size === "sm" ? theme.fontSizes.sm : theme.fontSizes.base};
  color: ${theme.colors.ink.deep};
  cursor: ${(p) => (p.$disabled ? "not-allowed" : "pointer")};
  opacity: ${(p) => (p.$disabled ? 0.5 : 1)};
  transition: all ${theme.transitions.fast};

  &:hover:not(:disabled) {
    border-color: ${theme.colors.ink.pencil};
  }

  &:focus {
    outline: none;
    border-color: ${theme.colors.ink.graphite};
    box-shadow: 0 0 0 3px rgba(0, 0, 0, 0.05);
  }
`;

const SelectedValue = styled.span<{ $isPlaceholder: boolean }>`
  flex: 1;
  text-align: left;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: ${(p) =>
    p.$isPlaceholder ? theme.colors.ink.light : theme.colors.ink.deep};
`;

const IconWrapper = styled.span`
  display: flex;
  align-items: center;
  margin-right: ${theme.spacing[2]};
`;

const ChevronIcon = styled(motion.svg)<{ $isOpen: boolean }>`
  width: 16px;
  height: 16px;
  color: ${theme.colors.ink.pencil};
  flex-shrink: 0;
`;

const DropdownMenu = styled(motion.div)`
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  right: 0;
  z-index: 100;
  background: ${theme.colors.background.elevated};
  border: 1px solid ${theme.colors.border.medium};
  border-radius: ${theme.borderRadius.lg};
  box-shadow: ${theme.shadows.lg};
  overflow: hidden;
  max-height: 280px;
  overflow-y: auto;
`;

const SearchInput = styled.input`
  width: 100%;
  padding: ${theme.spacing[3]} ${theme.spacing[4]};
  border: none;
  border-bottom: 1px solid ${theme.colors.border.light};
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  color: ${theme.colors.ink.deep};
  background: transparent;

  &:focus {
    outline: none;
  }

  &::placeholder {
    color: ${theme.colors.ink.light};
  }
`;

const OptionsList = styled.div`
  padding: ${theme.spacing[1]} 0;
`;

const Option = styled(motion.button)<{
  $isSelected: boolean;
  $isHighlighted: boolean;
  $disabled: boolean;
}>`
  width: 100%;
  display: flex;
  align-items: flex-start;
  gap: ${theme.spacing[3]};
  padding: ${theme.spacing[3]} ${theme.spacing[4]};
  background: ${(p) =>
    p.$isSelected
      ? "rgba(0, 0, 0, 0.05)"
      : p.$isHighlighted
      ? "rgba(0, 0, 0, 0.02)"
      : "transparent"};
  border: none;
  text-align: left;
  cursor: ${(p) => (p.$disabled ? "not-allowed" : "pointer")};
  opacity: ${(p) => (p.$disabled ? 0.5 : 1)};
  transition: background ${theme.transitions.fast};

  &:hover:not(:disabled) {
    background: rgba(0, 0, 0, 0.03);
  }
`;

const OptionContent = styled.div`
  flex: 1;
  min-width: 0;
`;

const OptionLabel = styled.span`
  display: block;
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  font-weight: ${theme.fontWeights.medium};
  color: ${theme.colors.ink.deep};
`;

const OptionDescription = styled.span`
  display: block;
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.ink.pencil};
  margin-top: 2px;
`;

const CheckIcon = styled.svg`
  width: 16px;
  height: 16px;
  color: ${theme.colors.status.supported};
  flex-shrink: 0;
  margin-top: 2px;
`;

const ErrorText = styled.span`
  display: block;
  font-family: ${theme.fonts.mono};
  font-size: ${theme.fontSizes.xs};
  color: ${theme.colors.status.contradicted};
  margin-top: ${theme.spacing[1]};
`;

const NoResults = styled.div`
  padding: ${theme.spacing[4]};
  text-align: center;
  font-family: ${theme.fonts.body};
  font-size: ${theme.fontSizes.sm};
  color: ${theme.colors.ink.light};
`;

// ═══════════════════════════════════════════════════════════════════════════════
// ANIMATIONS
// ═══════════════════════════════════════════════════════════════════════════════

const menuVariants = {
  hidden: {
    opacity: 0,
    y: -8,
    scale: 0.98,
  },
  visible: {
    opacity: 1,
    y: 0,
    scale: 1,
    transition: {
      duration: 0.15,
      ease: [0.4, 0, 0.2, 1] as const,
    },
  },
  exit: {
    opacity: 0,
    y: -4,
    scale: 0.98,
    transition: {
      duration: 0.1,
    },
  },
};

// ═══════════════════════════════════════════════════════════════════════════════
// COMPONENT
// ═══════════════════════════════════════════════════════════════════════════════

export const Dropdown: React.FC<DropdownProps> = ({
  options,
  value,
  onChange,
  placeholder = "Select an option",
  label,
  disabled = false,
  error,
  size = "md",
  searchable = false,
  className,
}) => {
  const [isOpen, setIsOpen] = useState(false);
  const [searchQuery, setSearchQuery] = useState("");
  const [highlightedIndex, setHighlightedIndex] = useState(-1);
  const containerRef = useRef<HTMLDivElement>(null);
  const searchInputRef = useRef<HTMLInputElement>(null);
  const optionsRef = useRef<(HTMLButtonElement | null)[]>([]);

  const selectedOption = options.find((opt) => opt.value === value);

  const filteredOptions = searchable
    ? options.filter(
        (opt) =>
          opt.label.toLowerCase().includes(searchQuery.toLowerCase()) ||
          opt.description?.toLowerCase().includes(searchQuery.toLowerCase())
      )
    : options;

  const handleToggle = useCallback(() => {
    if (!disabled) {
      setIsOpen((prev) => !prev);
      setSearchQuery("");
      setHighlightedIndex(-1);
    }
  }, [disabled]);

  const handleSelect = useCallback(
    (optionValue: string) => {
      onChange(optionValue);
      setIsOpen(false);
      setSearchQuery("");
    },
    [onChange]
  );

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (!isOpen) {
        if (e.key === "Enter" || e.key === " " || e.key === "ArrowDown") {
          e.preventDefault();
          setIsOpen(true);
        }
        return;
      }

      switch (e.key) {
        case "Escape":
          setIsOpen(false);
          break;
        case "ArrowDown":
          e.preventDefault();
          setHighlightedIndex((prev) =>
            prev < filteredOptions.length - 1 ? prev + 1 : prev
          );
          break;
        case "ArrowUp":
          e.preventDefault();
          setHighlightedIndex((prev) => (prev > 0 ? prev - 1 : prev));
          break;
        case "Enter":
          e.preventDefault();
          if (highlightedIndex >= 0 && filteredOptions[highlightedIndex]) {
            const option = filteredOptions[highlightedIndex];
            if (!option.disabled) {
              handleSelect(option.value);
            }
          }
          break;
      }
    },
    [isOpen, highlightedIndex, filteredOptions, handleSelect]
  );

  // Close dropdown on outside click
  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (
        containerRef.current &&
        !containerRef.current.contains(event.target as Node)
      ) {
        setIsOpen(false);
      }
    };

    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  // Focus search input when opened
  useEffect(() => {
    if (isOpen && searchable && searchInputRef.current) {
      searchInputRef.current.focus();
    }
  }, [isOpen, searchable]);

  // Scroll highlighted option into view
  useEffect(() => {
    if (highlightedIndex >= 0 && optionsRef.current[highlightedIndex]) {
      optionsRef.current[highlightedIndex]?.scrollIntoView({
        block: "nearest",
      });
    }
  }, [highlightedIndex]);

  return (
    <Container ref={containerRef} className={className}>
      {label && <Label>{label}</Label>}

      <TriggerButton
        type="button"
        onClick={handleToggle}
        onKeyDown={handleKeyDown}
        $size={size}
        $isOpen={isOpen}
        $hasError={!!error}
        $disabled={disabled}
        disabled={disabled}
        aria-haspopup="listbox"
        aria-expanded={isOpen}
      >
        {selectedOption?.icon && <IconWrapper>{selectedOption.icon}</IconWrapper>}
        <SelectedValue $isPlaceholder={!selectedOption}>
          {selectedOption?.label || placeholder}
        </SelectedValue>
        <ChevronIcon
          viewBox="0 0 16 16"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          $isOpen={isOpen}
          animate={{ rotate: isOpen ? 180 : 0 }}
          transition={{ duration: 0.2 }}
        >
          <path d="M4 6l4 4 4-4" />
        </ChevronIcon>
      </TriggerButton>

      <AnimatePresence>
        {isOpen && (
          <DropdownMenu
            variants={menuVariants}
            initial="hidden"
            animate="visible"
            exit="exit"
            role="listbox"
          >
            {searchable && (
              <SearchInput
                ref={searchInputRef}
                type="text"
                placeholder="Search..."
                value={searchQuery}
                onChange={(e) => {
                  setSearchQuery(e.target.value);
                  setHighlightedIndex(0);
                }}
                onKeyDown={handleKeyDown}
              />
            )}

            <OptionsList>
              {filteredOptions.length === 0 ? (
                <NoResults>No options found</NoResults>
              ) : (
                filteredOptions.map((option, index) => (
                  <Option
                    key={option.value}
                    ref={(el) => (optionsRef.current[index] = el)}
                    onClick={() => !option.disabled && handleSelect(option.value)}
                    $isSelected={option.value === value}
                    $isHighlighted={index === highlightedIndex}
                    $disabled={option.disabled || false}
                    disabled={option.disabled}
                    role="option"
                    aria-selected={option.value === value}
                  >
                    {option.icon && <IconWrapper>{option.icon}</IconWrapper>}
                    <OptionContent>
                      <OptionLabel>{option.label}</OptionLabel>
                      {option.description && (
                        <OptionDescription>{option.description}</OptionDescription>
                      )}
                    </OptionContent>
                    {option.value === value && (
                      <CheckIcon viewBox="0 0 16 16" fill="currentColor">
                        <path d="M13.78 4.22a.75.75 0 010 1.06l-7.25 7.25a.75.75 0 01-1.06 0L2.22 9.28a.75.75 0 011.06-1.06L6 10.94l6.72-6.72a.75.75 0 011.06 0z" />
                      </CheckIcon>
                    )}
                  </Option>
                ))
              )}
            </OptionsList>
          </DropdownMenu>
        )}
      </AnimatePresence>

      {error && <ErrorText>{error}</ErrorText>}
    </Container>
  );
};

export default Dropdown;
