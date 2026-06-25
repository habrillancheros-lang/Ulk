import React from 'react';

/**
 * Carte tarot d'une sphère — gravure grayscale, numéro romain, rune, lift au survol.
 * @startingPoint section="Cartes" subtitle="Carte tarot de sphère" viewport="320x520"
 */
interface TarotCardProps {
  /** Numéro romain de la sphère (I … IX). */
  number: string;
  /** Nom de la sphère, ex. "Les Souverains". */
  name: string;
  /** Sous-titre / liste d'agents. */
  role?: string;
  /** Slug de sphère (choisit la rune). */
  sphere: 'souverains' | 'oracles' | 'forgerons' | 'juges' | 'scribes'
    | 'gardiens' | 'messagers' | 'intendants' | 'economes';
  /** URL de la gravure CC0. */
  img: string;
  /** Count d'agents, ex. "VI agents". */
  count?: string;
  as?: 'article' | 'a' | 'div';
  href?: string;
  style?: React.CSSProperties;
}

/**
 * Carte tarot d'une sphère — gravure grayscale, numéro romain, rune, lift au survol.
 */
export function TarotCard(props: TarotCardProps): JSX.Element;
