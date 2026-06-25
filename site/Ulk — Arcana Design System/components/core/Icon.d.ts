import React from 'react';

interface IconProps {
  /** Nom d'icône Streamline Pixel embarqué, ex. "interface-essential-crown". */
  name?: string;
  /** Sphère dont on affiche l'icône canonique (prioritaire si `name` absent). */
  sphere?: 'souverains' | 'oracles' | 'forgerons' | 'juges' | 'scribes'
    | 'gardiens' | 'messagers' | 'intendants' | 'economes';
  /** Taille en px. @default 16 */
  size?: number;
  /** Couleur (hérite currentColor). @default 'var(--ar-aqua-ink)' */
  color?: string;
  style?: React.CSSProperties;
}

/**
 * Icône Streamline Pixel (pixel-art, CC BY 4.0) — le set d'icônes d'Ulk. PAS DE RUNES.
 */
export function Icon(props: IconProps): JSX.Element;
