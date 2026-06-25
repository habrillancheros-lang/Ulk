import React from 'react';

/**
 * Fiche d'arcane individuelle — numéro, badge modèle, nom, sphère, lore, rune.
 * @startingPoint section="Cartes" subtitle="Fiche d'agent / arcane" viewport="320x220"
 */
interface AgentCardProps {
  /** Numéro romain de l'arcane. */
  number: string;
  /** Nom de l'agent, ex. "Bruce". */
  name: string;
  /** Slug de sphère (choisit la rune). */
  sphere: 'souverains' | 'oracles' | 'forgerons' | 'juges' | 'scribes'
    | 'gardiens' | 'messagers' | 'intendants' | 'economes';
  /** Libellé sphère · office, ex. "Souverains · Orchestration". */
  sphereLabel?: string;
  /** Modèle de l'agent. @default 'sonnet' */
  model?: 'opus' | 'sonnet' | 'haiku';
  /** Description / lore (rendu en italic Garamond). */
  description?: string;
  as?: 'div' | 'a' | 'article';
  href?: string;
  style?: React.CSSProperties;
}

/**
 * Fiche d'arcane individuelle — numéro, badge modèle, nom, sphère, lore, rune.
 */
export function AgentCard(props: AgentCardProps): JSX.Element;
