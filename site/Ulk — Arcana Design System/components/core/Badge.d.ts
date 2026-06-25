import React from 'react';

interface BadgeProps {
  /** Modèle / tonalité du badge. @default 'neutral' */
  model?: 'opus' | 'sonnet' | 'haiku' | 'neutral';
  /** Variante sur surface sombre : texte pastel lumineux + bordure lueur. @default false */
  onDark?: boolean;
  /** Texte (par défaut : le nom du modèle). */
  children?: React.ReactNode;
  style?: React.CSSProperties;
}

/**
 * Badge UI lapidaire — modèle d'agent (Opus/Sonnet/Haiku) ou tag générique.
 */
export function Badge(props: BadgeProps): JSX.Element;
