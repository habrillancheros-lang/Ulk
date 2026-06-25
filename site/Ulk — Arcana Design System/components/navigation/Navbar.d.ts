import React from 'react';

/**
 * Barre de navigation sticky glassmorphism — wordmark, liens, CTA rempli.
 * @startingPoint section="Navigation" subtitle="Navbar glassmorphism" viewport="900x90"
 */
interface NavbarProps {
  /** Wordmark affiché à gauche. @default 'Ulk' */
  brand?: string;
  /** Chemin d'une gravure circulaire — affiche le sceau avant le wordmark. */
  seal?: string;
  /** Liens de navigation. */
  items?: string[];
  /** Libellé du CTA. @default 'Installer' */
  cta?: string;
  /** Position sticky. @default true */
  sticky?: boolean;
  style?: React.CSSProperties;
}

/**
 * Barre de navigation sticky glassmorphism — wordmark, liens, CTA rempli.
 */
export function Navbar(props: NavbarProps): JSX.Element;
