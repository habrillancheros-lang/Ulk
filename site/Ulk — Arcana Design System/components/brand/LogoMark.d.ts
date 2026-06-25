import React from 'react';

interface LogoMarkProps {
  /** Diamètre du sceau en px. @default 130 */
  size?: number;
  /** Halo magenta discret autour du sceau. @default false */
  glow?: boolean;
  /** Chemin de la gravure (par défaut le sceau du Vallhund). */
  src?: string;
  style?: React.CSSProperties;
}

/**
 * Sceau ulk — médaillon circulaire gravé (le Vallhund drapé de dentelle),
 * double anneau encre + liseré magenta. Nu : pas de chiffre, pas de rune.
 */
export function LogoMark(props: LogoMarkProps): JSX.Element;
