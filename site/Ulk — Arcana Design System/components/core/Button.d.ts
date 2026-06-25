import React from 'react';

/**
 * Bouton lapidaire ulk · Arcana — rempli améthyste, survol magenta.
 * @startingPoint section="Core" subtitle="Bouton primary & ghost" viewport="700x230"
 */
interface ButtonProps {
  /** Style de bouton. @default 'primary' */
  variant?: 'primary' | 'ghost';
  /** Taille. @default 'md' */
  size?: 'sm' | 'md';
  /** Élément rendu (button | a). @default 'button' */
  as?: 'button' | 'a';
  href?: string;
  onClick?: (e: React.MouseEvent) => void;
  children: React.ReactNode;
  style?: React.CSSProperties;
}

/**
 * Bouton lapidaire ulk · Arcana — rempli améthyste, survol magenta.
 */
export function Button(props: ButtonProps): JSX.Element;
