/* @ds-bundle: {"format":3,"namespace":"UlkArcanaDesignSystem_d796c7","components":[{"name":"LogoMark","sourcePath":"components/brand/LogoMark.jsx"},{"name":"AgentCard","sourcePath":"components/cards/AgentCard.jsx"},{"name":"TarotCard","sourcePath":"components/cards/TarotCard.jsx"},{"name":"Badge","sourcePath":"components/core/Badge.jsx"},{"name":"Button","sourcePath":"components/core/Button.jsx"},{"name":"Icon","sourcePath":"components/core/Icon.jsx"},{"name":"Navbar","sourcePath":"components/navigation/Navbar.jsx"}],"sourceHashes":{"components/brand/LogoMark.jsx":"0ceaac20c0db","components/cards/AgentCard.jsx":"450c4bfd293e","components/cards/TarotCard.jsx":"b7b62db9e474","components/core/Badge.jsx":"850400ec4b2e","components/core/Button.jsx":"ede9ea284d5d","components/core/Icon.jsx":"5b6abcf7c187","components/navigation/Navbar.jsx":"5bcf50c4f5eb","ui_kits/site/data-site.jsx":"2f8ee64746c8","ui_kits/site/data.jsx":"0f6a90d5a3e4","ui_kits/site/pages-content.jsx":"f9227448aee1","ui_kits/site/pages-core.jsx":"41b40f35a26e","ui_kits/site/pages-tirage.jsx":"949a6dd4b5d3","ui_kits/site/site.jsx":"e1bc278dd4c7"},"inlinedExternals":[],"unexposedExports":[]} */

(() => {

const __ds_ns = (window.UlkArcanaDesignSystem_d796c7 = window.UlkArcanaDesignSystem_d796c7 || {});

const __ds_scope = {};

(__ds_ns.__errors = __ds_ns.__errors || []);

// components/brand/LogoMark.jsx
try { (() => {
function _extends() { return _extends = Object.assign ? Object.assign.bind() : function (n) { for (var e = 1; e < arguments.length; e++) { var t = arguments[e]; for (var r in t) ({}).hasOwnProperty.call(t, r) && (n[r] = t[r]); } return n; }, _extends.apply(null, arguments); }
/**
 * LogoMark — sceau ulk. Médaillon circulaire gravé (le Vallhund drapé de
 * dentelle), cerclé d'un double anneau encre + liseré magenta. La gravure
 * passe au filtre `--ar-engraving-filter` pour s'adapter au mode sombre.
 * PAS DE CHIFFRE ROMAIN, PAS DE RUNE — le sceau est nu.
 */
function LogoMark({
  size = 130,
  src,
  glow = false,
  style = {},
  ...props
}) {
  const img = src || 'assets/logo/ulk-seal.png';
  return /*#__PURE__*/React.createElement("span", _extends({
    style: {
      position: 'relative',
      display: 'inline-grid',
      placeItems: 'center',
      width: size,
      height: size,
      flexShrink: 0,
      borderRadius: '50%',
      background: 'var(--ar-ink)',
      border: '1px solid var(--ar-ink)',
      boxShadow: glow ? 'var(--ar-shadow-raised), 0 0 24px rgba(255,0,255,0.20)' : 'var(--ar-shadow-raised)',
      ...style
    }
  }, props), /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      inset: 4,
      borderRadius: '50%',
      overflow: 'hidden',
      background: 'var(--ar-ink)'
    }
  }, /*#__PURE__*/React.createElement("img", {
    src: img,
    alt: "Ulk",
    style: {
      width: '108%',
      height: '108%',
      marginLeft: '-4%',
      marginTop: '-4%',
      objectFit: 'cover',
      display: 'block',
      filter: 'var(--ar-engraving-filter)'
    }
  })), /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      inset: 4,
      borderRadius: '50%',
      border: '1px solid var(--ar-frame-line)',
      pointerEvents: 'none',
      zIndex: 2
    }
  }));
}
Object.assign(__ds_scope, { LogoMark });
})(); } catch (e) { __ds_ns.__errors.push({ path: "components/brand/LogoMark.jsx", error: String((e && e.message) || e) }); }

// components/core/Badge.jsx
try { (() => {
function _extends() { return _extends = Object.assign ? Object.assign.bind() : function (n) { for (var e = 1; e < arguments.length; e++) { var t = arguments[e]; for (var r in t) ({}).hasOwnProperty.call(t, r) && (n[r] = t[r]); } return n; }, _extends.apply(null, arguments); }
const MODEL_STYLES = {
  opus: {
    background: 'var(--ar-magenta-soft)',
    color: 'var(--ar-magenta-ink)',
    borderColor: 'var(--ar-magenta-ink)'
  },
  haiku: {
    background: 'var(--ar-aqua-soft)',
    color: 'var(--ar-aqua-ink)',
    borderColor: 'var(--ar-aqua-ink)'
  },
  sonnet: {
    background: 'var(--ar-surface-2)',
    color: 'var(--ar-ink-2)',
    borderColor: 'var(--ar-line-strong)'
  },
  neutral: {
    background: 'var(--ar-surface-2)',
    color: 'var(--ar-ink-2)',
    borderColor: 'var(--ar-line-strong)'
  }
};

/* Variante sur surface sombre (cartes à gravure, panneaux nuit) : texte pastel
   lumineux + bordure lueur, pour rester lisible sur le fond sombre. */
const MODEL_DARK = {
  opus: {
    background: 'rgba(255,0,255,0.20)',
    color: '#F7C5F0',
    borderColor: 'rgba(255,0,255,0.72)'
  },
  haiku: {
    background: 'rgba(0,229,255,0.16)',
    color: '#A6EEFF',
    borderColor: 'rgba(0,229,255,0.66)'
  },
  sonnet: {
    background: 'rgba(255,255,255,0.12)',
    color: '#ECE2FB',
    borderColor: 'rgba(255,255,255,0.34)'
  },
  neutral: {
    background: 'rgba(255,255,255,0.12)',
    color: '#ECE2FB',
    borderColor: 'rgba(255,255,255,0.34)'
  }
};

/**
 * Badge — étiquette UI lapidaire. Sert de badge modèle (Opus/Sonnet/Haiku)
 * ou de tag générique. Inter, uppercase, tracking large, rayon 2px.
 */
function Badge({
  model = 'neutral',
  onDark = false,
  children,
  style = {},
  ...props
}) {
  const tone = (onDark ? MODEL_DARK : MODEL_STYLES)[model] || (onDark ? MODEL_DARK : MODEL_STYLES).neutral;
  return /*#__PURE__*/React.createElement("span", _extends({
    style: {
      fontFamily: 'var(--ar-font-ui)',
      fontSize: '10px',
      fontWeight: 700,
      letterSpacing: '0.1em',
      textTransform: 'uppercase',
      padding: '3px 8px',
      border: '1px solid transparent',
      borderRadius: 'var(--ar-radius-xs)',
      lineHeight: 1.2,
      display: 'inline-block',
      ...tone,
      ...style
    }
  }, props), children ?? model);
}
Object.assign(__ds_scope, { Badge });
})(); } catch (e) { __ds_ns.__errors.push({ path: "components/core/Badge.jsx", error: String((e && e.message) || e) }); }

// components/core/Button.jsx
try { (() => {
function _extends() { return _extends = Object.assign ? Object.assign.bind() : function (n) { for (var e = 1; e < arguments.length; e++) { var t = arguments[e]; for (var r in t) ({}).hasOwnProperty.call(t, r) && (n[r] = t[r]); } return n; }, _extends.apply(null, arguments); }
/**
 * Button — bouton « retrotech / magic » ulk · Arcana. Monospace capitales,
 * marqueur ▸, lueur magenta (primary) ou aqua (ghost) au survol.
 */
function Button({
  variant = 'primary',
  size = 'md',
  as = 'button',
  marker = true,
  children,
  style = {},
  ...props
}) {
  const sizes = {
    sm: {
      padding: '8px 15px',
      fontSize: '11px'
    },
    md: {
      padding: '12px 22px',
      fontSize: '12.5px'
    }
  };
  const base = {
    fontFamily: 'ui-monospace, "SF Mono", Menlo, monospace',
    fontWeight: 600,
    letterSpacing: '0.12em',
    textTransform: 'uppercase',
    borderRadius: 'var(--ar-radius-sm)',
    cursor: 'pointer',
    transition: 'background var(--ar-motion-base), border-color var(--ar-motion-base), color var(--ar-motion-base), box-shadow var(--ar-motion-base)',
    display: 'inline-flex',
    alignItems: 'center',
    gap: '8px',
    textDecoration: 'none',
    lineHeight: 1,
    whiteSpace: 'nowrap',
    ...sizes[size]
  };
  const primary = {
    background: 'var(--ar-ink)',
    color: 'var(--ar-paper)',
    // suit le fond inversé en mode sombre — toujours lisible
    border: '1px solid var(--ar-magenta-ink)',
    boxShadow: '0 0 0 1px rgba(255,0,255,0.06) inset, 0 6px 18px rgba(26,0,51,0.16)'
  };
  const ghost = {
    background: 'transparent',
    color: 'var(--ar-ink-2)',
    border: '1px solid var(--ar-line-strong)',
    boxShadow: 'none'
  };
  const [hover, setHover] = React.useState(false);
  const hoverStyle = variant === 'ghost' ? hover ? {
    borderColor: 'var(--ar-aqua-ink)',
    color: 'var(--ar-aqua-ink)',
    boxShadow: '0 0 16px rgba(0,229,255,0.30)'
  } : null : hover ? {
    background: 'var(--ar-magenta-ink)',
    borderColor: 'var(--ar-magenta-ink)',
    color: '#fff',
    boxShadow: '0 0 22px rgba(255,0,255,0.50)'
  } : null;
  const Tag = as;
  return /*#__PURE__*/React.createElement(Tag, _extends({
    style: {
      ...base,
      ...(variant === 'ghost' ? ghost : primary),
      ...hoverStyle,
      ...style
    },
    onMouseEnter: () => setHover(true),
    onMouseLeave: () => setHover(false)
  }, props), marker && /*#__PURE__*/React.createElement("span", {
    "aria-hidden": "true",
    style: {
      color: variant === 'ghost' ? 'var(--ar-aqua-ink)' : 'var(--ar-magenta)',
      fontSize: '0.85em'
    }
  }, "\u25B8"), children);
}
Object.assign(__ds_scope, { Button });
})(); } catch (e) { __ds_ns.__errors.push({ path: "components/core/Button.jsx", error: String((e && e.message) || e) }); }

// components/core/Icon.jsx
try { (() => {
function _extends() { return _extends = Object.assign ? Object.assign.bind() : function (n) { for (var e = 1; e < arguments.length; e++) { var t = arguments[e]; for (var r in t) ({}).hasOwnProperty.call(t, r) && (n[r] = t[r]); } return n; }, _extends.apply(null, arguments); }
/* Sphère → icône Streamline Pixel (CC BY 4.0). 32px grid, esthétique pixel-art.
   PAS DE RUNES — on utilise le set d'icônes Streamline Pixel (streamlinehq.com). */
const SPHERE_ICONS = {
  souverains: "interface-essential-crown",
  oracles: "interface-essential-light-bulb",
  forgerons: "interface-essential-hammer-1",
  juges: "business-product-scale",
  scribes: "content-files-open-book",
  gardiens: "interface-essential-protect-guard",
  messagers: "interface-essential-send-mail",
  intendants: "coding-apps-websites-database",
  economes: "business-product-piggy-bank"
};

/* Tracés Streamline Pixel inlinés (fill currentColor, viewBox 32) — rendu fiable
   hors-ligne. Source : @iconify-json/streamline-pixel (icon-sets Iconify).
   Set « Pixel - Free » · CC BY 4.0 · https://streamlinehq.com/icons/pixel */
const ICON_BODIES = {
  "interface-essential-crown": "<path fill=\"currentColor\" d=\"M29.715 9.145h1.52v3.04h-1.52Zm-3.05-1.53h3.05v1.53h-3.05Zm0 10.67h1.53v-4.57h1.52v-1.53h-3.05v-3.04h-1.52v4.57h1.52zm-1.52 1.52h-1.53v1.53h1.53v1.52H6.855v-1.52h1.53v-1.53h-1.53v-1.52h-1.52v7.62h1.52v1.52h18.29v-1.52h1.52v-7.62h-1.52zm-1.53-6.09h1.53v1.52h-1.53Zm-1.52 1.52h1.52v1.53h-1.52Zm-1.52 1.53h1.52v1.52h-1.52Z\"/><path fill=\"currentColor\" d=\"M19.045 19.805h3.05v1.53h-3.05Zm0-6.09h1.53v3.05h-1.53Zm-1.52-3.05h1.52v3.05h-1.52Zm0-4.57h1.52v3.05h-1.52Zm-3.05 3.05h3.05v1.52h-3.05Zm0-4.57h3.05v1.52h-3.05Zm0 13.71h3.05v3.05h-3.05Zm-1.52-7.62h1.52v3.05h-1.52Zm0-4.57h1.52v3.05h-1.52Zm-1.53 7.62h1.53v3.05h-1.53Zm-1.52 6.09h3.05v1.53h-3.05Zm0-3.04h1.52v1.52h-1.52Zm-1.52-1.53h1.52v1.53h-1.52Zm-1.53-1.52h1.53v1.52h-1.53Zm-4.57-1.53v1.53h1.53v4.57h1.52v-4.57h1.52v-4.57h-1.52v3.04zm0-4.57h3.05v1.53h-3.05Zm-1.52 1.53h1.52v3.04H.765Z\"/>",
  "interface-essential-light-bulb": "<path fill=\"currentColor\" d=\"M27.43 6.1h1.52v12.19h-1.52ZM25.9 18.29h1.53v1.52H25.9Zm0-13.72h1.53V6.1H25.9Zm-1.52 15.24h1.52v1.52h-1.52Zm0-16.76h1.52v1.52h-1.52Zm-1.53 18.28h1.53v1.53h-1.53Zm0-19.81h1.53v1.53h-1.53Zm-4.57 21.34v-6.1h-1.52v6.1h-1.52v-6.1h-1.53v6.1H9.14v1.52h1.52v6.1h1.53v-1.53h7.62v1.53h1.52v-6.1h1.52v-1.52Zm1.53 3.04h-7.62v-1.52h7.62Zm0-15.23h1.52v3.04h-1.52Z\"/><path fill=\"currentColor\" d=\"M18.28 13.71h1.53v3.05h-1.53Zm-6.09 16.77h7.62V32h-7.62Zm0-16.77h1.52v3.05h-1.52Zm-1.53-3.04h1.53v3.04h-1.53ZM9.14 0h13.71v1.52H9.14ZM7.62 21.33h1.52v1.53H7.62Zm0-19.81h1.52v1.53H7.62ZM6.09 19.81h1.53v1.52H6.09Zm0-16.76h1.53v1.52H6.09ZM4.57 18.29h1.52v1.52H4.57Zm0-13.72h1.52V6.1H4.57ZM3.05 6.1h1.52v12.19H3.05Z\"/>",
  "interface-essential-hammer-1": "<path fill=\"currentColor\" d=\"M30.48 11.43H32v1.52h-1.52Zm-1.53 1.52h1.53v1.53h-1.53Zm0-3.04h1.53v1.52h-1.53Zm-1.52 4.57h1.52V16h-1.52Zm0-6.1h1.52v1.53h-1.52ZM25.91 16h1.52v1.52h-1.52Zm0-6.09h1.52v1.52h-1.52Zm0-3.05h1.52v1.52h-1.52Zm-1.53 10.66h1.53v1.53h-1.53Zm0-6.09h1.53v1.52h-1.53Zm0-6.1h1.53v1.53h-1.53ZM22.86 16h1.52v1.52h-1.52Zm0-3.05h1.52v1.53h-1.52Zm0-9.14h1.52v1.52h-1.52Zm-1.52 10.67h1.52V16h-1.52ZM19.81 2.29h3.05v1.52h-3.05Zm0 10.66v-1.52h-1.52V9.91h-1.53v1.52h-1.52v1.52h1.52v1.53h-1.52V16h-1.52v1.52h-1.53V16h-1.52v1.52H9.15v1.53H7.62v1.52H6.1v1.53H4.57v1.52H3.05v1.52H1.53v1.53H0v3.05h1.53v1.52h3.04v-1.52H6.1v-1.53h1.52v-1.52h1.53v-1.53h1.52v-1.52h1.52V22.1h1.53v-1.53h1.52v-1.52h1.52v-1.53h1.53V16h1.52v-1.52h1.53v-1.53zm-3.05-9.14h3.05v1.52h-3.05Zm-1.52 4.57h1.52v1.53h-1.52Zm0-6.09h1.52v1.52h-1.52Z\"/><path fill=\"currentColor\" d=\"M13.72 12.95h1.52v1.53h-1.52Zm0-6.09h1.52v1.52h-1.52Zm0-6.1h1.52v1.53h-1.52Zm-1.53 13.72h1.53V16h-1.53Zm0-9.15h1.53v1.53h-1.53Zm0-3.04h1.53v1.52h-1.53Zm-1.52 1.52h1.52v1.52h-1.52Z\"/>",
  "business-product-scale": "<path fill=\"currentColor\" d=\"M23.62 15.24v-3.05H22.1v3.05h-1.53v3.05h1.53v1.52h1.52v1.52h4.57v-1.52h1.52v-1.52h1.53v-3.05h-1.53v-3.05h-1.52v3.05zm3.05-6.1h1.52v3.05h-1.52Zm-1.53 0h1.53V4.57h1.52V3.05h-3.05v1.52H22.1V6.1h3.04zm-1.52 0h1.52v3.05h-1.52ZM12.95 30.48v-1.53h-1.52v1.53H9.9V32h13.72v-1.52H22.1v-1.53h-1.53v1.53zm6.1-24.38h3.05v1.52h-3.05Zm-1.53-4.58h1.53v1.53h-1.53Z\"/><path fill=\"currentColor\" d=\"M16 27.43h-3.05v1.52h7.62v-1.52h-3.05V9.14h1.53V7.62h-1.53V3.05H16v6.09h-3.05v1.53H16zM16 0h1.52v1.52H16Zm-1.52 1.52H16v1.53h-1.52ZM9.9 10.67h3.05v1.52H9.9ZM3.81 22.86v-3.05H2.29v3.05H.76v3.05h1.53v1.52h1.52v1.52h4.57v-1.52H9.9v-1.52h1.53v-3.05H9.9v-3.05H8.38v3.05z\"/><path fill=\"currentColor\" d=\"M6.86 16.76h1.52v3.05H6.86Zm0-4.57H9.9v1.53H6.86Zm-3.05 4.57h1.52v3.05H3.81Zm3.05 0v-3.04H3.81v1.52h1.52v1.52z\"/>",
  "content-files-open-book": "<path fill=\"currentColor\" d=\"M28.95 8.38h1.53v18.29h-1.53Zm-3.04 18.29h3.04v1.52h-3.04Zm-3.05-1.53h3.05v1.53h-3.05Zm-4.57-1.52h4.57v1.52h-4.57ZM19.81 16h4.57v1.52h-4.57Zm0-4.57h4.57v1.52h-4.57Zm0-4.57h4.57v1.52h-4.57Zm-1.52-3.05h7.62v1.52h-7.62Zm0 9.14h1.52v1.53h-1.52Zm0-4.57h1.52v1.53h-1.52Zm-1.53-3.05h1.53v1.53h-1.53Zm-3.04 19.81h4.57v1.53h-4.57Zm0-19.81h1.52v1.53h-1.52ZM9.14 23.62h4.58v1.52H9.14Zm3.05-10.67h1.53v1.53h-1.53Zm0-4.57h1.53v1.53h-1.53ZM7.62 16h4.57v1.52H7.62Zm0-4.57h4.57v1.52H7.62Zm0-4.57h4.57v1.52H7.62ZM6.1 3.81h7.62v1.52H6.1Zm0 21.33h3.04v1.53H6.1Z\"/><path fill=\"currentColor\" d=\"M13.72 20.57v-1.52H9.14v1.52H6.1V5.33H4.57v1.53H3.05v1.52h1.52v15.24h4.57V22.1h4.58v1.52h4.57V22.1h4.57v1.52h4.57V8.38h1.52V6.86h-1.52V5.33h-1.52v15.24h-3.05v-1.52h-4.57v1.52h-1.53V6.86h-1.52v13.71zm-10.67 6.1H6.1v1.52H3.05ZM1.52 8.38h1.53v18.29H1.52Z\"/>",
  "interface-essential-protect-guard": "<path fill=\"currentColor\" d=\"M27.43 4.57h1.52v16.76h-1.52ZM25.9 21.33h1.53v3.05H25.9Zm-1.52 3.05h1.52v1.52h-1.52Z\"/><path fill=\"currentColor\" d=\"M10.66 4.57H7.62V6.1H6.09v15.23h1.53v-6.09h7.62v12.19h-1.53v1.52h4.57v-1.52h3.05V25.9h1.52v-1.52h1.53v-3.05h1.52V6.1h-1.52v9.14h-7.62V4.57h4.57V3.05H10.66zm13.72-1.52h3.05v1.52h-3.05Z\"/><path fill=\"currentColor\" d=\"M22.85 25.9h1.53v1.53h-1.53Zm-1.52 1.53h1.52v1.52h-1.52Zm0-22.86h3.05V6.1h-3.05Zm0-3.05h3.05v1.53h-3.05Zm-3.05 27.43h3.05v1.53h-3.05Zm-4.57 1.53h4.57V32h-4.57Zm-3.05-1.53h3.05v1.53h-3.05Zm0-3.05h3.05v1.53h-3.05Zm0-25.9h10.67v1.52H10.66ZM9.14 27.43h1.52v1.52H9.14Zm0-3.05h1.52v1.52H9.14ZM7.62 1.52h3.04v1.53H7.62Zm0 24.38h1.52v1.53H7.62Zm0-4.57h1.52v3.05H7.62Zm-1.53 3.05h1.53v1.52H6.09ZM4.57 3.05h3.05v1.52H4.57Zm0 18.28h1.52v3.05H4.57ZM3.05 4.57h1.52v16.76H3.05Z\"/>",
  "interface-essential-send-mail": "<path fill=\"currentColor\" d=\"M25.9 11.43H32v1.52h-6.1Zm3.05 3.05H32V16h-3.05ZM9.14 22.1h7.62v1.52h7.62v-3.05h4.57v-3.04h-1.52v1.52H1.52v-1.52H0v3.04h9.14zM24.38 16h3.05v1.53h-3.05Zm-1.53-7.62h3.05v1.53h-3.05Zm-1.52 6.1h3.05V16h-3.05Zm-3.05-1.53h-1.52v1.53h4.57v-1.53h-1.52v-1.52h-1.53zm1.53-1.52h1.52V8.38h-4.57v1.53h3.05z\"/><path fill=\"currentColor\" d=\"M13.71 9.91h3.05v1.52h-3.05Zm-1.52 4.57h4.57V16h-4.57Zm-1.53-3.05h3.05v1.52h-3.05Zm-3.04 1.52h3.04v1.53H7.62Zm-3.05 1.53h3.05V16H4.57ZM1.52 16h3.05v1.53H1.52Z\"/>",
  "coding-apps-websites-database": "<path fill=\"currentColor\" d=\"M28.19 27.43h1.53v-1.52h1.52V6.1h-1.52v1.52h-1.53v1.52h-4.57v1.53H8.38v1.52H22.1v7.62h1.52v-1.52h4.57v-1.53h1.53v1.53h-1.53v1.52h-4.57v1.52H22.1v7.62H8.38v1.53h15.24v-1.53h4.57zM26.67 4.57h3.05V6.1h-3.05ZM22.1 3.05h4.57v1.52H22.1Z\"/><path fill=\"currentColor\" d=\"M8.38 19.81H22.1v1.52H8.38Zm1.53 4.57h4.57v1.53H9.91Zm0-9.14h4.57v1.52H9.91Zm0-13.72H22.1v1.53H9.91Zm-6.1 25.91h4.57v1.52H3.81Zm0-9.14h4.57v1.52H3.81Zm0-9.15h4.57v1.53H3.81Zm1.52-6.09h4.58v1.52H5.33ZM3.81 21.33h3.05v3.05H3.81Zm0-9.14h3.05v3.05H3.81ZM2.29 4.57h3.04V6.1H2.29Zm0 21.34h1.52v1.52H2.29Zm0-7.62h1.52v-1.53H2.29V9.14h1.52V7.62H2.29V6.1H.76v19.81h1.53z\"/>",
  "business-product-piggy-bank": "<path fill=\"currentColor\" d=\"M30.48 19.045h-1.53V16h-1.52v3.05h-4.57v1.52h-1.53v6.1h1.53v1.52h1.52v1.53h1.53v-1.53h3.04v-1.52h1.53v-1.52H32v-4.58h-1.52Zm-4.57 6.1h-1.53V22.1h1.53Zm3.04 0h-1.52V22.1h1.52Zm-3.04-10.67h1.52v1.52h-1.52Z\"/><path fill=\"currentColor\" d=\"M24.38 15.995h1.53v1.53h-1.53Zm0-4.57h1.53v3.05h-1.53Zm-3.05-1.52h3.05v1.52h-3.05Zm1.53-6.1h1.52v1.53h-1.52Zm-1.53 25.91h3.05v1.52h-3.05Zm-9.14-1.53h9.14v1.53h-9.14Zm7.62-12.19h1.52v1.53h-1.52Zm-1.52-7.62h1.52v1.53h-1.52Zm1.52-4.57h1.52v-1.52h-1.52V.765h-1.52v1.52h-1.53v1.52h1.53v1.53h1.52zm1.52 10.67v-3.05h-1.52v1.53h-1.52v-1.53h-1.53v3.05zm-7.62-4.57h3.05v1.52h-3.05Zm1.53-4.57h1.52v1.52h-1.52Zm-3.05-1.53h1.52v4.57h-1.52Zm1.52 10.67v-3.05h-1.52v1.53H9.14v1.52zm-3.04-6.1h1.52v1.53h-1.52Zm0-6.09h1.52v1.52h-1.52Zm-1.53 27.43h3.05v1.52H9.14Zm-1.52-3.05h1.52v3.05H7.62Zm0-12.19h1.52v1.52H7.62ZM6.1 9.905h4.57v1.52H6.1Zm0-6.1h4.57v4.57H6.1Zm0-3.04h4.57v1.52H6.1Zm0 24.38h1.52v1.52H6.1Zm0-9.15h1.52v1.53H6.1Zm-1.53 1.53H6.1v7.62H4.57Zm0-9.15H6.1v1.53H4.57Zm0-6.09H6.1v1.52H4.57Zm-1.52 10.67h1.52v1.52H3.05Zm0-9.15h1.52v4.57H3.05Zm-1.53 10.67h1.53v1.52H1.52Zm0-3.05h1.53v1.53H1.52Zm0-10.66h1.53v1.52H1.52ZM0 12.955h1.52v1.52H0Zm0-6.1h1.52v1.52H0Z\"/>",
  "coding-apps-websites-module": "<path fill=\"currentColor\" d=\"M28.185 10.665h1.53v10.67h-1.53Zm-1.52 10.67h1.52v1.52h-1.52Zm0-12.19h1.52v1.52h-1.52Zm-3.05 1.52h3.05v1.52h-3.05Zm0 12.19h3.05v1.53h-3.05Zm1.53-13.71v-1.53h-1.53v-1.52h-3.04v1.52h-1.53v1.53h1.53v1.52h3.04v-1.52zm-4.57 3.04h3.04v1.53h-3.04Zm0 12.2h3.04v1.52h-3.04Zm-3.05 4.57v-1.53h3.05v-1.52h-3.05v-10.67h-3.05v1.53h1.52v10.66h-1.52v1.53z\"/><path fill=\"currentColor\" d=\"M17.525 13.715h3.05v1.52h-3.05Zm0-1.53h1.52v-1.52h-1.52v-1.52h-3.05v1.52h-1.52v1.52h1.52v1.53h3.05zm-3.05-9.14v1.53h-1.52v1.52h1.52v1.52h3.05v-1.52h1.52v-1.52h-1.52v-1.53zm-3.05 22.86h3.05v1.52h-3.05Zm0-12.19h3.05v1.52h-3.05Zm-3.04 10.67h3.04v1.52h-3.04Zm3.04-15.24h1.53v-1.53h-1.53v-1.52h-3.04v1.52h-1.53v1.53h1.53v1.52h3.04zm-3.04 3.04h3.04v1.53h-3.04Zm-3.05 10.67h3.05v1.53h-3.05Zm0-12.19h3.05v1.52h-3.05Zm-1.53 10.67h1.53v1.52h-1.53Zm0-12.19h1.53v1.52h-1.53Zm-1.52 1.52h1.52v10.67h-1.52Z\"/>",
  "multiple-user": "<path fill=\"currentColor\" d=\"M30.48 18.285H32v1.53h-1.52Zm-3.05-1.52h3.05v1.52h-3.05Zm0-3.05h1.52v1.53h-1.52Z\"/><path fill=\"currentColor\" d=\"M22.86 15.245v-3.05h-1.52v-1.53h-1.53v-3.04h1.53v-1.53h6.09v1.53h1.52v6.09h1.53v-9.14h-1.53v-1.53h-1.52v-1.52h-6.09v1.52h-1.53v1.53h-1.52v4.57h-4.57v-4.57h-1.53v-1.53h-1.52v-1.52h-6.1v1.52H3.05v1.53H1.53v9.14h1.52v-6.09h1.52v-1.53h6.1v1.53h1.52v3.04h-1.52v1.53H9.15v3.05H4.57v1.52h4.58v6.09h1.52v-7.61h1.52v-1.53h7.62v1.53h1.53v7.61h1.52v-6.09h4.57v-1.52zm1.52 13.71h1.53v1.52h-1.53Zm-1.52-1.52h1.52v1.52h-1.52Zm-3.05-1.53h3.05v1.53h-3.05Zm0-3.05h1.53v1.53h-1.53Z\"/><path fill=\"currentColor\" d=\"M18.29 16.765h1.52v3.05h-1.52Zm-6.1 7.62h7.62v1.52h-7.62Zm1.53-3.05h4.57v1.52h-4.57Zm-1.53-4.57h1.53v3.05h-1.53Zm-1.52 6.09h1.52v1.53h-1.52Zm-1.52 3.05h3.04v1.53H9.15Zm-1.53 1.53h1.53v1.52H7.62Zm-1.52 1.52h1.52v1.52H6.1Zm-3.05-15.24h1.52v1.53H3.05Zm-1.52 3.05h3.04v1.52H1.53ZM0 18.285h1.53v1.53H0Z\"/>",
  "interface-essential-clound-download": "<path fill=\"currentColor\" d=\"M30.47 12.195H32v6.09h-1.53Zm-1.52 6.09h1.52v1.53h-1.52Zm0-7.62h1.52v1.53h-1.52Zm-1.52 9.15h1.52v1.52h-1.52Zm0-10.67h1.52v1.52h-1.52Zm-3.05-1.52v-1.53h-1.53v3.05h4.58v-1.52zm-3.05 13.71h6.1v1.52h-6.1Zm0-12.19h1.52v1.52h-1.52Zm0-4.57h1.52v1.52h-1.52Zm-1.52 6.09h1.52v1.53h-1.52Zm-1.53-7.62h3.05v1.53h-3.05Zm-4.57 16.77v4.57h-3.05v1.52h1.53v1.52h1.52v1.53h1.53v1.52h1.52v-1.52h1.52v-1.53h1.53v-1.52h1.52v-1.52h-3.05v-4.57zm0-18.29h4.57v1.52h-4.57Zm-3.05 10.67h1.53v1.52h-1.53Zm0-9.15h3.05v1.53h-3.05Zm-1.52 7.62h1.52v1.53H9.14Zm0-6.09h1.52v1.52H9.14Zm-1.52 4.57H3.05v1.52h6.09v-4.57H7.62zm-4.57 12.19h7.61v1.52H3.05Zm-1.53-1.52h1.53v1.52H1.52Zm0-9.15h1.53v1.53H1.52ZM0 12.195h1.52v7.62H0Z\"/>",
  "content-files-newspaper": "<path fill=\"currentColor\" d=\"M30.472 9.145h1.53v19.81h-1.53Zm-1.52 19.81h1.52v1.52h-1.52Zm-1.52-16.76h1.52v15.23h-1.52Zm0 16.76h-1.53v1.52H3.052v1.52h25.9v-1.52h-1.52z\"/><path fill=\"currentColor\" d=\"M24.382 28.955h1.52V9.145h4.57v-1.53h-4.57v-4.57h-1.52zm-18.29-1.53h16.77v1.53H6.092Zm12.19-12.19h4.58v4.57h-4.58Zm-6.09 0h4.57v1.53h-4.57Zm0 3.05h4.57v1.52h-4.57Zm-9.14 6.1h19.81v1.52H3.052Zm0-3.05h19.81v1.52H3.052Zm0-3.05h7.62v1.52h-7.62Zm0-3.05h7.62v1.53h-7.62Zm19.81-1.52V6.1H3.052v7.62Zm-18.29-6.1h6.1v1.53h-1.53v1.52h-1.52V12.2h-3.05Zm-3.05-6.09h22.86v1.52H1.522Zm0 27.43h1.53v1.52h-1.53ZM.002 3.045h1.52v25.91H.002Z\"/>",
  "interface-essential-setting-cog": "<path fill=\"currentColor\" d=\"M29.715 14.48v3.05h-1.52v1.52h3.04v-6.1h-3.04v1.53zm-3.05 9.14h1.53v1.52h-1.53Zm0-4.57h1.53v3.05h-1.53Zm0-9.14h1.53v3.04h-1.53Zm0-3.05h1.53v1.52h-1.53Zm-1.52 18.28h1.52v1.53h-1.52Zm0-3.04h1.52v1.52h-1.52Zm0-13.72h1.52v1.53h-1.52Zm0-3.04h1.52v1.52h-1.52Zm-1.53 21.33h1.53v1.52h-1.53Zm0-13.72h1.53v6.1h-1.53Zm0-9.14h1.53v1.53h-1.53Zm-1.52 21.33h1.52v1.53h-1.52Zm0-6.09h1.52v3.05h-1.52Zm0-9.14h1.52v3.04h-1.52Zm0-4.57h1.52v1.52h-1.52Zm-3.05 21.33h3.05v1.52h-3.05Zm0-4.57h3.05v1.52h-3.05Zm0-13.72h3.05v1.53h-3.05Zm0-4.57h3.05v1.53h-3.05Zm-1.52 25.91h-3.05v-1.53h-1.52v3.05h6.09v-3.05h-1.52zm-4.57-6.1h6.09v1.52h-6.09Zm1.52-4.57h3.05v-1.52h1.52v-3.05h-1.52v-1.53h-3.05v1.53h-1.52v3.05h1.52zm-1.52-12.19h6.09v1.52h-6.09Zm1.52-4.57h3.05v1.52h1.52V.76h-6.09v3.05h1.52zm-4.57 24.38h3.05v1.52h-3.05Zm0-4.57h3.05v1.52h-3.05Zm0-13.72h3.05v1.53h-3.05Zm0-4.57h3.05v1.53h-3.05Zm-1.52 21.33h1.52v1.53h-1.52Zm0-6.09h1.52v3.05h-1.52Zm0-9.14h1.52v3.04h-1.52Zm0-4.57h1.52v1.52h-1.52Zm-1.53 21.33h1.53v1.52h-1.53Zm0-13.72h1.53v6.1h-1.53Zm0-9.14h1.53v1.53h-1.53Zm-1.52 21.33h1.52v1.53h-1.52Zm0-3.04h1.52v1.52h-1.52Zm0-13.72h1.52v1.53h-1.52Zm0-3.04h1.52v1.52h-1.52Zm-1.52 18.28h1.52v1.52h-1.52Zm0-4.57h1.52v3.05h-1.52Zm0-9.14h1.52v3.04h-1.52Zm0-3.05h1.52v1.52h-1.52Zm0 10.67h-1.53v-3.05h1.53v-1.53H.765v6.1h3.05z\"/>"
};
const FALLBACK = "interface-essential-setting-cog";

/**
 * Icon — icône Streamline Pixel (pixel-art), inlinée en SVG (currentColor).
 * Passez `sphere` pour l'icône canonique d'une sphère, ou `name` pour un
 * nom Streamline Pixel embarqué. PAS DE RUNES — c'est le set d'icônes d'Ulk.
 */
function Icon({
  name,
  sphere,
  size = 16,
  color = 'var(--ar-aqua-ink)',
  style = {},
  ...props
}) {
  const key = name && ICON_BODIES[name] ? name : sphere ? SPHERE_ICONS[sphere] : null;
  const body = key && ICON_BODIES[key] || ICON_BODIES[FALLBACK];
  return /*#__PURE__*/React.createElement("svg", _extends({
    width: size,
    height: size,
    viewBox: "0 0 32 32",
    fill: "currentColor",
    role: "img",
    "aria-hidden": "true",
    style: {
      color,
      display: 'inline-block',
      verticalAlign: 'middle',
      flexShrink: 0,
      ...style
    },
    dangerouslySetInnerHTML: {
      __html: body
    }
  }, props));
}

/** Mappings exposés pour réutilisation. */
Icon.SPHERE_ICONS = SPHERE_ICONS;
Icon.BODIES = ICON_BODIES;
Object.assign(__ds_scope, { Icon });
})(); } catch (e) { __ds_ns.__errors.push({ path: "components/core/Icon.jsx", error: String((e && e.message) || e) }); }

// components/cards/AgentCard.jsx
try { (() => {
function _extends() { return _extends = Object.assign ? Object.assign.bind() : function (n) { for (var e = 1; e < arguments.length; e++) { var t = arguments[e]; for (var r in t) ({}).hasOwnProperty.call(t, r) && (n[r] = t[r]); } return n; }, _extends.apply(null, arguments); }
/**
 * AgentCard — fiche d'arcane individuelle. Si `img` est fourni, la carte
 * devient un objet sombre avec la gravure de la sphère en fond (scrim + texte
 * clair) ; sinon, carte claire classique. Survol : lift + bordure magenta.
 */
function AgentCard({
  number,
  name,
  sphere,
  sphereLabel,
  model = 'sonnet',
  description,
  img,
  as = 'div',
  style = {},
  ...props
}) {
  const [hover, setHover] = React.useState(false);
  const Tag = as;
  const dark = !!img;
  const shell = {
    position: 'relative',
    border: '1px solid var(--ar-line-strong)',
    borderColor: hover ? 'var(--ar-magenta-ink)' : dark ? 'var(--ar-ink)' : 'var(--ar-line-strong)',
    borderRadius: 'var(--ar-radius-lg)',
    overflow: 'hidden',
    background: dark ? 'var(--ar-ink)' : 'var(--ar-surface)',
    boxShadow: hover ? 'var(--ar-shadow-hover)' : 'var(--ar-shadow-soft)',
    transform: hover ? 'translateY(var(--ar-lift-agent))' : 'translateY(0)',
    transition: 'transform var(--ar-motion-base), box-shadow var(--ar-motion-base), border-color var(--ar-motion-base)',
    cursor: 'pointer',
    display: 'block',
    textDecoration: 'none',
    ...style
  };
  const c = dark ? {
    num: '#F4B8EE',
    name: '#F4ECFF',
    label: '#F4B8EE',
    desc: '#D6C8EE',
    icon: '#5BE7FA',
    line: 'rgba(255,255,255,.12)'
  } : {
    num: 'var(--ar-magenta-ink)',
    name: 'var(--ar-ink)',
    label: 'var(--ar-magenta-ink)',
    desc: 'var(--ar-ink-3)',
    icon: 'var(--ar-aqua-ink)',
    line: 'var(--ar-line)'
  };
  return /*#__PURE__*/React.createElement(Tag, _extends({
    "data-sphere": sphere,
    onMouseEnter: () => setHover(true),
    onMouseLeave: () => setHover(false),
    style: shell
  }, props), dark && /*#__PURE__*/React.createElement(React.Fragment, null, /*#__PURE__*/React.createElement("img", {
    src: img,
    alt: "",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%',
      objectFit: 'cover',
      objectPosition: 'center 16%',
      filter: 'var(--ar-engraving-filter)',
      opacity: hover ? 1 : 0.92,
      transition: 'opacity var(--ar-motion-base)'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      background: 'linear-gradient(180deg, rgba(13,0,25,.12) 0%, rgba(13,0,25,.28) 38%, rgba(13,0,25,.78) 66%, rgba(13,0,25,.95) 100%)'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 6,
      border: '1px solid rgba(255,0,255,.22)',
      borderRadius: 6,
      pointerEvents: 'none',
      zIndex: 3
    }
  })), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      zIndex: 4
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      padding: '14px 16px 10px',
      borderBottom: `1px solid ${c.line}`,
      display: 'flex',
      alignItems: 'flex-start',
      justifyContent: 'space-between'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 26,
      letterSpacing: '0.06em',
      color: c.num,
      lineHeight: 1,
      textShadow: dark ? '0 1px 5px rgba(0,0,0,.6)' : 'none'
    }
  }, number), /*#__PURE__*/React.createElement(__ds_scope.Badge, {
    model: model,
    onDark: dark
  }, model.charAt(0).toUpperCase() + model.slice(1))), /*#__PURE__*/React.createElement("div", {
    style: {
      padding: '11px 16px 15px'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 23,
      color: c.name,
      lineHeight: 1,
      textShadow: dark ? '0 1px 8px rgba(0,0,0,.8)' : 'none'
    }
  }, name), sphereLabel && /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '0.1em',
      textTransform: 'uppercase',
      color: c.label,
      marginTop: 7,
      textShadow: dark ? '0 1px 6px rgba(0,0,0,.75)' : 'none'
    }
  }, sphereLabel), description && /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 13.5,
      fontStyle: 'italic',
      color: c.desc,
      marginTop: 7,
      lineHeight: 1.5,
      textShadow: dark ? '0 1px 6px rgba(0,0,0,.7)' : 'none'
    }
  }, description), /*#__PURE__*/React.createElement("div", {
    style: {
      marginTop: 10
    }
  }, /*#__PURE__*/React.createElement(__ds_scope.Icon, {
    sphere: sphere,
    size: 15,
    color: c.icon
  })))), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      zIndex: 6,
      pointerEvents: 'none',
      borderRadius: 'inherit',
      mixBlendMode: 'screen',
      background: 'linear-gradient(118deg, transparent 34%, rgba(255,255,255,.10) 46%, rgba(255,0,255,.18) 50%, rgba(0,229,255,.13) 56%, transparent 68%)',
      backgroundSize: '250% 250%',
      backgroundPosition: hover ? '100% 100%' : '0% 0%',
      opacity: hover ? 1 : 0,
      transition: 'background-position .7s ease, opacity .3s ease'
    }
  }));
}
Object.assign(__ds_scope, { AgentCard });
})(); } catch (e) { __ds_ns.__errors.push({ path: "components/cards/AgentCard.jsx", error: String((e && e.message) || e) }); }

// components/cards/TarotCard.jsx
try { (() => {
function _extends() { return _extends = Object.assign ? Object.assign.bind() : function (n) { for (var e = 1; e < arguments.length; e++) { var t = arguments[e]; for (var r in t) ({}).hasOwnProperty.call(t, r) && (n[r] = t[r]); } return n; }, _extends.apply(null, arguments); }
/**
 * TarotCard — carte tarot d'une sphère (format portrait .62). Objet sombre :
 * gravure plein cadre sur fond encre, numéro romain (EB Garamond), nom de
 * sphère, icône Carbon, cadre inset magenta. Survol : lift + glow magenta +
 * reflet glacé qui balaie la carte (comme une vraie carte). PAS DE DÉGRADÉ CLAIR.
 */
function TarotCard({
  number,
  name,
  role,
  sphere,
  img,
  count,
  as = 'article',
  style = {},
  ...props
}) {
  const [hover, setHover] = React.useState(false);
  const Tag = as;
  return /*#__PURE__*/React.createElement(Tag, _extends({
    "data-sphere": sphere,
    onMouseEnter: () => setHover(true),
    onMouseLeave: () => setHover(false),
    style: {
      position: 'relative',
      aspectRatio: '0.62',
      borderRadius: 'var(--ar-radius-xl)',
      overflow: 'hidden',
      border: '1px solid var(--ar-ink)',
      background: 'var(--ar-ink)',
      boxShadow: hover ? 'var(--ar-shadow-hover), 0 0 26px rgba(255,0,255,0.22)' : 'var(--ar-shadow-card)',
      borderColor: hover ? 'var(--ar-magenta-ink)' : 'var(--ar-ink)',
      transform: hover ? 'translateY(var(--ar-lift-card))' : 'translateY(0)',
      transition: 'transform var(--ar-motion-card), box-shadow var(--ar-motion-card), border-color var(--ar-motion-card)',
      cursor: 'pointer',
      display: 'block',
      textDecoration: 'none',
      ...style
    }
  }, props), /*#__PURE__*/React.createElement("img", {
    src: img,
    alt: "",
    style: {
      position: 'absolute',
      inset: 0,
      height: '100%',
      width: '100%',
      objectFit: 'cover',
      objectPosition: 'center 16%',
      filter: 'var(--ar-engraving-filter)'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      zIndex: 2,
      pointerEvents: 'none',
      background: 'linear-gradient(180deg, rgba(10,0,20,0.62) 0%, rgba(10,0,20,0) 22%, rgba(10,0,20,0) 48%, rgba(10,0,20,0.78) 82%, rgba(10,0,20,0.94) 100%)'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      zIndex: 5,
      pointerEvents: 'none',
      borderRadius: 'inherit',
      background: 'linear-gradient(118deg, transparent 32%, rgba(255,255,255,0.10) 44%, rgba(255,0,255,0.16) 50%, rgba(0,229,255,0.12) 56%, transparent 68%)',
      backgroundSize: '250% 250%',
      backgroundPosition: hover ? '100% 100%' : '0% 0%',
      opacity: hover ? 1 : 0,
      transition: 'background-position 700ms ease, opacity 280ms ease',
      mixBlendMode: 'screen'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 7,
      borderRadius: 6,
      border: '1px solid rgba(255,0,255,0.30)',
      zIndex: 6,
      pointerEvents: 'none'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      top: 12,
      left: 0,
      right: 0,
      textAlign: 'center',
      zIndex: 7,
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 24,
      letterSpacing: '0.08em',
      color: '#F4B8EE',
      lineHeight: 1,
      textShadow: '0 1px 6px rgba(0,0,0,0.7)'
    }
  }, number), count && /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      bottom: 13,
      left: 12,
      zIndex: 7,
      fontFamily: 'var(--ar-font-ui)',
      fontSize: 8,
      fontWeight: 600,
      letterSpacing: '0.1em',
      color: '#F4B8EE'
    }
  }, count), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      bottom: 11,
      right: 11,
      zIndex: 7
    }
  }, /*#__PURE__*/React.createElement(__ds_scope.Icon, {
    sphere: sphere,
    size: 15,
    color: "#5BE7FA"
  })), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      bottom: 0,
      left: 0,
      right: 0,
      padding: '0 12px 16px',
      zIndex: 7,
      textAlign: 'center'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 21,
      color: '#F4ECFF',
      lineHeight: 1.05
    }
  }, name), role && /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-ui)',
      fontSize: 10,
      letterSpacing: '0.04em',
      color: '#C9B8E8',
      marginTop: 5,
      lineHeight: 1.4
    }
  }, role)));
}
Object.assign(__ds_scope, { TarotCard });
})(); } catch (e) { __ds_ns.__errors.push({ path: "components/cards/TarotCard.jsx", error: String((e && e.message) || e) }); }

// components/navigation/Navbar.jsx
try { (() => {
function _extends() { return _extends = Object.assign ? Object.assign.bind() : function (n) { for (var e = 1; e < arguments.length; e++) { var t = arguments[e]; for (var r in t) ({}).hasOwnProperty.call(t, r) && (n[r] = t[r]); } return n; }, _extends.apply(null, arguments); }
/**
 * Navbar — barre sticky en glassmorphism. Wordmark Jacquard, nav Inter,
 * CTA rempli. backdrop-blur 10px, fond translucide selon le mode.
 * `seal` (chemin gravure) affiche le médaillon avant le wordmark.
 */
function Navbar({
  brand = 'Ulk',
  seal,
  items = ['Les 9 sphères', 'Les arcanes', 'Tirage', 'Docs'],
  cta = 'Installer',
  sticky = true,
  style = {},
  ...props
}) {
  return /*#__PURE__*/React.createElement("nav", _extends({
    style: {
      position: sticky ? 'sticky' : 'relative',
      top: 0,
      zIndex: 50,
      padding: '0 32px',
      height: 58,
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      background: 'var(--ar-glass)',
      borderBottom: '1px solid var(--ar-line-strong)',
      backdropFilter: 'var(--ar-glass-blur)',
      WebkitBackdropFilter: 'var(--ar-glass-blur)',
      ...style
    }
  }, props), /*#__PURE__*/React.createElement("span", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 12
    }
  }, seal && /*#__PURE__*/React.createElement(__ds_scope.LogoMark, {
    size: 34,
    src: seal
  }), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 28,
      color: 'var(--ar-ink)',
      lineHeight: 1
    }
  }, brand)), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      gap: 28,
      fontFamily: 'var(--ar-font-ui)',
      fontSize: 12,
      fontWeight: 500,
      letterSpacing: '0.04em',
      color: 'var(--ar-ink-2)'
    }
  }, items.map(it => /*#__PURE__*/React.createElement(NavLink, {
    key: it
  }, it))), /*#__PURE__*/React.createElement(__ds_scope.Button, {
    as: "a",
    href: "#",
    size: "sm"
  }, cta));
}
function NavLink({
  children
}) {
  const [h, setH] = React.useState(false);
  return /*#__PURE__*/React.createElement("a", {
    href: "#",
    onMouseEnter: () => setH(true),
    onMouseLeave: () => setH(false),
    style: {
      color: h ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-2)',
      textDecoration: 'none',
      transition: 'color var(--ar-motion-base)'
    }
  }, children);
}
Object.assign(__ds_scope, { Navbar });
})(); } catch (e) { __ds_ns.__errors.push({ path: "components/navigation/Navbar.jsx", error: String((e && e.message) || e) }); }

// ui_kits/site/data-site.jsx
try { (() => {
/* ulk · Arcana — données de contenu du site (réel, tiré du repo izo/Ulk).
   Charge après data.jsx (utilise window.SPHERES). */

/* Liste plate de tous les agents, avec leur sphère. */
const ALL_AGENTS = window.SPHERES.flatMap(s => s.agents.map(a => ({
  ...a,
  slug: a.name.toLowerCase().replace(/[^a-z0-9]+/g, '-'),
  sphere: s.slug,
  sphereName: s.name.replace('Les ', ''),
  sphereNo: s.no,
  subtitle: s.subtitle
})));

/* Détails enrichis (frontmatter réel des fichiers framework/agents/**). */
const AGENT_EXTRA = {
  bruce: {
    tools: ['Task', 'Read', 'Write', 'Bash', 'Glob', 'Grep', 'AskUserQuestion'],
    invocation: '/ulk:bruce · « bruce » · « ulk »',
    durability: 'amplifier',
    effort: 'xhigh',
    phase: 'orchestrator',
    type: 'custom-command',
    office: "Point d'entrée principal et Product Manager IA. Détecte l'état du projet via Godspeed, décompose la demande en sous-problèmes traçables, puis orchestre les 98 agents au bon moment, dans le bon ordre, avec le bon contexte. Vérifie chaque livrable sur 4 critères avant de continuer — jamais de validation aveugle.",
    handoffs: ['godspeed', 'tony', 'shuri', 'sargeras'],
    quote: "Décompose avant d'agir. Tient toute la complexité du projet en tête."
  },
  godspeed: {
    tools: ['Read', 'Glob', 'Grep', 'Bash'],
    invocation: '/ulk:godspeed · « status »',
    durability: 'sensor',
    effort: 'low',
    phase: 'define',
    type: 'diagnostic',
    office: "Diagnostic projet en quelques secondes : stack détectée, état (greenfield → production), CLIs disponibles, fichiers clés, prochaine action recommandée. Mis en cache 30 min, appelé par Bruce au démarrage.",
    handoffs: ['bruce'],
    quote: "Scanne, classe, recommande. Zéro jugement, juste le rapport."
  },
  sargeras: {
    tools: ['Read', 'Glob', 'Grep', 'Bash', 'Task'],
    invocation: '/ulk:sargeras · « audit omniscient »',
    durability: 'auditor',
    effort: 'xhigh',
    phase: 'review',
    type: 'audit',
    office: "Audit stratégique omniscient sur 10 axes (sécurité, perf, archi, tests, dette, a11y, SEO, coût…). Auto-détecte le stack, produit un score et un verdict. Rien ne lui échappe.",
    handoffs: ['robocop', 'ed209'],
    quote: "10 axes d'audit. Auto-détecte le stack. Rien ne lui échappe."
  },
  shuri: {
    tools: ['Read', 'Write', 'Bash', 'Glob'],
    invocation: '/ulk:shuri · « doc »',
    durability: 'builder',
    effort: 'high',
    phase: 'plan',
    type: 'docs',
    office: "Pipeline documentaire : spec narrative → todo Kanban Obsidian → sync CLAUDE.md/README. Modes spec · todo · sync · convert · full. La doc qui se tient à jour toute seule.",
    handoffs: ['2b3', 'task-runner'],
    quote: "Spec → todo → sync. La doc qui se tient à jour."
  },
  '2b3': {
    tools: ['Read', 'Write', 'Bash'],
    invocation: '/ulk:2b3 · « checkpoint »',
    durability: 'routine',
    effort: 'default',
    phase: 'ship',
    type: 'session',
    office: "Checkpoint de fin de session, non-interactif : lint → tests → simplification → docs → commit. Câblé sur les hooks SessionEnd. Ferme la session proprement.",
    handoffs: ['verify'],
    quote: "Lint → tests → docs → commit. La session se ferme proprement."
  },
  gandalf: {
    tools: ['Read', 'Bash'],
    invocation: '/ulk:gandalf · « gandalf »',
    durability: 'sensor',
    effort: 'low',
    phase: 'orchestrator',
    type: 'session',
    office: "Surveille la consommation de contexte et alerte au-delà de 40 %. Zone rouge → recommande /clear. La sentinelle silencieuse de la session.",
    handoffs: ['bruce'],
    quote: "Tu ne passeras pas les 80 %."
  }
};
function agentExtra(a) {
  const base = AGENT_EXTRA[a.slug] || {};
  return {
    tools: base.tools || ['Read', 'Write', 'Bash', 'Task'],
    invocation: base.invocation || `/ulk:${a.slug}`,
    durability: base.durability || 'specialist',
    effort: base.effort || (a.model === 'opus' ? 'xhigh' : a.model === 'haiku' ? 'low' : 'high'),
    phase: base.phase || 'build',
    type: base.type || a.subtitle,
    office: base.office || a.desc,
    handoffs: base.handoffs || ['bruce'],
    quote: base.quote || a.desc
  };
}

/* Pipeline doc (home). */
const PIPELINE = [{
  n: '01',
  icon: 'oracles',
  title: 'Diagnostic',
  agent: 'Godspeed',
  body: "Scanne le projet : stack, état, prochaine action. 30 secondes."
}, {
  n: '02',
  icon: 'scribes',
  title: 'Spécification',
  agent: 'Shuri',
  body: "Génère spec.md narrative + todo.md Kanban depuis un brief."
}, {
  n: '03',
  icon: 'forgerons',
  title: 'Implémentation',
  agent: 'Task Runner',
  body: "Exécute les tâches du backlog, une à une, sans faillir."
}, {
  n: '04',
  icon: 'juges',
  title: 'Audit',
  agent: 'Sargeras',
  body: "10 axes : sécurité, perf, archi, a11y, SEO. Score + verdict."
}, {
  n: '05',
  icon: 'gardiens',
  title: 'Checkpoint',
  agent: '2b3',
  body: "Lint → tests → docs → commit. La session se ferme propre."
}];

/* Quick start (home + install). */
const QUICKSTART = [{
  step: '1',
  title: 'Installer',
  code: 'brew install izo/tap/ulk\nulk install'
}, {
  step: '2',
  title: 'Invoquer Bruce',
  code: '/ulk:bruce go'
}, {
  step: '3',
  title: 'Vérifier',
  code: '/ulk:godspeed'
}];

/* Use cases (réels — getting-started workflows). */
const USE_CASES = [{
  icon: 'souverains',
  title: 'Nouveau projet',
  cmd: '/ulk:bruce go',
  body: "Bruce appelle Godspeed, Shuri génère spec + backlog Kanban, Task Runner démarre. Spec structurée + backlog priorisé en une commande."
}, {
  icon: 'juges',
  title: 'Auditer un projet existant',
  cmd: '/ulk:sargeras',
  body: "Audit 10 axes, audit sécurité (ED-209), audit coût (Killbill). Blackemperor lance les quatre en parallèle avec un rapport consolidé."
}, {
  icon: 'forgerons',
  title: 'Web → Mobile natif',
  cmd: '/ulk:happy',
  body: "Happy audite le web et conçoit l'API. Steve génère un starter SwiftUI, Fluke un starter Kotlin/Compose — tous deux compilables."
}, {
  icon: 'economes',
  title: 'Contrôle des coûts',
  cmd: '/ulk:killbill',
  body: "Cost killer + killswitch réel sur Vercel, GitHub, Neon. Coupe la dépense avant qu'elle s'emballe."
}];

/* CLI Go (réel — README § CLI Go v6). */
const CLI_COMMANDS = [['ulk install [--with-*]', 'TUI wizard au premier run — 72 modules typés'], ['ulk update [--check]', 'diff SHA256 checksums, rollback auto sur erreur'], ['ulk rollback', 'restaure le backup précédent (~/.ulk/backups/)'], ['ulk status [--json]', 'modules ✓/○ + version'], ['ulk verify', 'chemins + prérequis + LLM locaux'], ['ulk check [--impact]', 'CLIs + skills installés'], ['ulk doctor [--fix]', 'diagnostic + auto-fix (state, schema, prérequis)'], ['ulk clean [--dry-run]', 'supprimer les fichiers orphelins'], ['ulk dashboard [--serve]', 'TUI dashboard — CLIs, Skills, Agents, MAJ'], ['ulk export --target all', 'exporter le contexte pour Codex / Gemini / Mistral'], ['ulk ma <agent> "<prompt>"', 'Managed Agents Anthropic — session cloud SSE'], ['ulk completion bash|zsh', 'autocomplétion shell']];

/* Skills bundlés (réel — README § Community Skills). */
const SKILLS = [{
  family: 'Figma',
  count: 7,
  source: 'Figma Inc.',
  bundled: true,
  items: ['figma-use', 'figma-implement-design', 'figma-code-connect', 'figma-generate-library', 'figma-generate-design', 'figma-create-design-system-rules', 'figma-create-new-file']
}, {
  family: 'Swift',
  count: 7,
  source: 'twostraws + communauté',
  bundled: true,
  items: ['SwiftUI Pro', 'SwiftData Pro', 'Concurrency', 'Testing', 'A11y', 'Architecture', 'Security']
}, {
  family: 'Flutter',
  count: 2,
  source: 'Harishwarrior',
  bundled: true,
  items: ['Flutter Tester', 'OWASP Mobile Security']
}, {
  family: 'Obsidian / kepano',
  count: 5,
  source: 'Steph Ango (kepano), MIT',
  bundled: true,
  items: ['obsidian-markdown', 'obsidian-bases', 'obsidian-cli', 'json-canvas', 'defuddle']
}, {
  family: 'context-audit',
  count: 1,
  source: 'Vesely/skills',
  bundled: true,
  items: ['/context-audit — health score 0-100']
}, {
  family: 'symbols',
  count: 1,
  source: 'ulk, MIT',
  bundled: true,
  items: ['/symbols — navigation LSP, -40 à -74% tokens']
}, {
  family: 'architecture-diagram',
  count: 1,
  source: 'Cocoon-AI, MIT',
  bundled: true,
  items: ['diagrammes HTML+SVG self-contained']
}];
const SKILLS_OPTIN = [['--with-nothing-design', 'Nothing design system (dominikmartn)'], ['--with-hue-skill', 'Hue design language generator (MIT)'], ['--with-a11y-skills', 'accessibilité RAWeb/RAAM'], ['--with-caveman-skill', '/caveman-compress — CLAUDE.md -46%'], ['--with-token-efficient-skill', 'drop-in CLAUDE.md -63% tokens'], ['--with-claude-seo-skill', 'audit SEO + GEO universel'], ['--with-logo-generator-skill', 'logo generator SVG+PNG (Gemini API)'], ['--with-visual-explainer-skill', 'sortie terminal → HTML']];

/* Multi-LLM (réel — README § Multi-LLM v6). */
const MULTI_LLM = [{
  file: 'AGENTS.md',
  platform: 'OpenAI Codex CLI + Mistral Vibe',
  body: '98 agents groupés, 14 KB (limite 32 KiB Codex)'
}, {
  file: 'GEMINI.md',
  platform: 'Google Gemini CLI',
  body: 'Contexte + 6 sous-agents dans .gemini/agents/'
}, {
  file: '.vibe/agents/',
  platform: 'Mistral Vibe',
  body: '6 configs TOML (mistral-medium-3-5 / small-3-1 / nemo)'
}, {
  file: '.gemini/agents/',
  platform: 'Gemini CLI',
  body: '6 agents Markdown (bruce · godspeed · sargeras · 2b3 · task-runner · verify)'
}];

/* Docs (réel — docs/site-docs/*). */
const DOCS = [{
  slug: 'getting-started',
  title: 'Getting Started',
  desc: "Installer ulk et lancer votre premier agent en moins de 5 minutes.",
  icon: 'souverains',
  read: '5 min'
}, {
  slug: 'workflows',
  title: 'Workflows',
  desc: "Les 3 workflows essentiels : nouveau projet, session quotidienne, audit.",
  icon: 'forgerons',
  read: '8 min'
}, {
  slug: 'customization',
  title: 'Customization',
  desc: "Créer vos propres agents : frontmatter, catégories, exemple complet.",
  icon: 'scribes',
  read: '10 min'
}, {
  slug: 'reference',
  title: 'Reference',
  desc: "Référence du frontmatter, des flags install.sh et des commandes CLI.",
  icon: 'juges',
  read: '12 min'
}, {
  slug: 'token-economy',
  title: 'Token Economy',
  desc: "Réduire la consommation de tokens : context-mode, caveman, RTK.",
  icon: 'economes',
  read: '7 min'
}, {
  slug: 'agents',
  title: 'Agents',
  desc: "Le catalogue des 98 agents, leurs phases, modèles et invocations.",
  icon: 'oracles',
  read: '15 min'
}];

/* Contenu réel de getting-started (extrait pour /docs/[slug]). */
const DOC_GETTING_STARTED = `## Prerequisites
ulk is a monorepo of specialized AI agents for Claude Code. Each agent is a markdown file with a YAML frontmatter that defines its role, model, tools, and invocation protocol. The agents themselves have no runtime dependencies.

## Installation
\`\`\`bash
git clone https://github.com/izo/ulk
cd ulk
./install.sh
\`\`\`
\`install.sh\` is a wrapper around the \`ulk install\` Go CLI. It compiles the CLI, then installs agents and skills into \`~/.claude/\`. Nothing is written outside that directory.

## First Command
Open any project in Claude Code and type \`/ulk:bruce go\`. Bruce (agent 25) is the primary orchestrator. It detects the project state via Godspeed (agent 00), then routes to the appropriate agents. On an empty project it generates a spec and a Kanban backlog.

## The 3 Essential Workflows
**New project** — \`/ulk:bruce go\` : Godspeed diagnoses, Shuri generates spec + todo, Task Runner begins.
**Daily session** — \`/ulk:godspeed\` then \`/ulk:bruce next\`, close with \`/ulk:2b3\`.
**Audit** — \`/ulk:sargeras\` for the full 10-axis audit, \`/ulk:ed209\` for security, \`/ulk:killbill\` for cost.`;

/* Blog (réel — docs/presentation/blog/*). */
const BLOG = [{
  slug: 'intro-ulk',
  no: '01',
  titre: 'ulk : 98 agents IA spécialisés pour Claude Code',
  date: '2026-04-25',
  auteur: 'math.drouet',
  duree: '5 min',
  tags: ['claude-code', 'ai-agents', 'monorepo'],
  sphere: 'souverains',
  excerpt: "ulk est un monorepo qui ajoute à Claude Code 98 agents pré-configurés. Chaque agent a un rôle et un protocole d'invocation. Pour démarrer, il suffit de connaître un seul agent : Bruce."
}, {
  slug: 'claude-code-comprendre',
  no: '02',
  titre: 'Claude Code : comprendre la plateforme',
  date: '2026-04-28',
  auteur: 'math.drouet',
  duree: '6 min',
  tags: ['claude-code', 'cli', 'mcp'],
  sphere: 'oracles',
  excerpt: "CLI, sub-agents, plugins, skills, MCP : comment fonctionne la plateforme sur laquelle ulk se greffe, et pourquoi cette architecture rend les agents possibles."
}, {
  slug: 'structure-framework',
  no: '03',
  titre: 'La structure interne du monorepo ulk',
  date: '2026-05-02',
  auteur: 'math.drouet',
  duree: '9 min',
  tags: ['architecture', 'monorepo'],
  sphere: 'forgerons',
  excerpt: "framework/agents/ organisé par catégorie, _shared/ pour les protocoles, le registry auto-généré, et l'installeur. Anatomie d'un agent markdown."
}, {
  slug: 'agents-majeurs',
  no: '04',
  titre: 'Les agents majeurs en détail',
  date: '2026-05-08',
  auteur: 'math.drouet',
  duree: '14 min',
  tags: ['agents', 'orchestration'],
  sphere: 'juges',
  excerpt: "Bruce, Godspeed, Tony, Shuri, Sargeras, Killbill, Xavier : ce que fait chaque agent majeur, quand l'invoquer, et comment ils s'enchaînent."
}, {
  slug: 'use-cases',
  no: '05',
  titre: '3 use cases concrets',
  date: '2026-05-14',
  auteur: 'math.drouet',
  duree: '8 min',
  tags: ['use-cases', 'productivité'],
  sphere: 'gardiens',
  excerpt: "From-scratch, audit d'un legacy, pipeline web-vers-mobile : trois scénarios réels de bout en bout avec les commandes exactes."
}, {
  slug: 'avantages-inconvenients',
  no: '06',
  titre: 'Avantages et inconvénients',
  date: '2026-05-20',
  auteur: 'math.drouet',
  duree: '9 min',
  tags: ['analyse', 'retour-experience'],
  sphere: 'oracles',
  excerpt: "Un regard honnête : ce qu'ulk fait gagner, ce qu'il coûte en contexte, et les cas où une surcouche d'agents n'est pas la bonne réponse."
}];
const BLOG_INTRO_BODY = `## Le problème
Claude Code, livré seul, est puissant mais générique. Sur un projet réel, on répète les mêmes diagnostics, les mêmes prompts d'audit, les mêmes pipelines de doc, les mêmes vérifications avant un commit. Sans formalisation, ces tâches consomment du contexte et leurs résultats varient d'une session à l'autre.

## La proposition d'ulk
Un agent par tâche, chaque agent étant un fichier markdown dans \`framework/agents/\` avec un frontmatter (name, phase, model, tools), un protocole d'invocation (\`/ulk:nom\` ou langage naturel), une catégorie et une phase.

## Anatomie minimale
Pour démarrer, il suffit de connaître un seul agent : Bruce (numéro 25, orchestrateur).
\`\`\`
/ulk:bruce
\`\`\`
Bruce détecte l'état du projet via Godspeed, puis route vers les agents adaptés (Tony pour l'archi, Shuri pour la doc, Sargeras pour l'audit).

## Ce qu'ulk n'est pas
Pas un fork de Claude Code. C'est une surcouche : des fichiers markdown + scripts d'install qui ajoutent des slash-commands et des agents. Tout est dans \`~/.claude/\` après \`./install.sh\`. Les agents eux-mêmes sont du markdown sans dépendance.`;

/* Crédits (réel — credits.json). */
const CREDITS = {
  illustrations: [{
    sphere: 'Tous',
    source: 'The Metropolitan Museum of Art (CC0) + BnF Gallica',
    note: 'Gravures du domaine public, traitées en duotone.'
  }],
  fonts: [['Jacquard 24', 'Google Fonts · OFL', 'Titres & noms d\'arcanes'], ['EB Garamond', 'Google Fonts · OFL', 'Corps & numéraux'], ['Inter', 'Google Fonts · OFL', 'UI & labels']],
  icons: [['Streamline Pixel', 'CC BY 4.0', 'streamlinehq.com']],
  skills: [['Figma', 'Figma Inc.', 'Figma ToS'], ['Swift skills', 'Paul Hudson (twostraws)', 'MIT'], ['Obsidian skills', 'Steph Ango (kepano)', 'MIT'], ['Hue', 'Dominik Martin', 'MIT'], ['caveman', 'Julius Brussee', 'MIT'], ['context-audit', 'Vesely', 'MIT'], ['a11y (RAWeb/RAAM)', 'Luxembourg Accessibility', 'CC-BY-3.0-LU'], ['architecture-diagram', 'Cocoon AI', 'MIT']]
};
Object.assign(window, {
  ALL_AGENTS,
  AGENT_EXTRA,
  agentExtra,
  PIPELINE,
  QUICKSTART,
  USE_CASES,
  CLI_COMMANDS,
  SKILLS,
  SKILLS_OPTIN,
  MULTI_LLM,
  DOCS,
  DOC_GETTING_STARTED,
  BLOG,
  BLOG_INTRO_BODY,
  CREDITS
});
})(); } catch (e) { __ds_ns.__errors.push({ path: "ui_kits/site/data-site.jsx", error: String((e && e.message) || e) }); }

// ui_kits/site/data.jsx
try { (() => {
/* ulk · Arcana — données du panthéon (UI kit).
   Source : framework/agents/registry + sphere-mapping.ts + brief Arcana.
   Modèle : opus / haiku selon le brief, sonnet par défaut. */

const toRoman = n => {
  const map = [[1000, 'M'], [900, 'CM'], [500, 'D'], [400, 'CD'], [100, 'C'], [90, 'XC'], [50, 'L'], [40, 'XL'], [10, 'X'], [9, 'IX'], [5, 'V'], [4, 'IV'], [1, 'I']];
  let r = '';
  for (const [v, s] of map) {
    while (n >= v) {
      r += s;
      n -= v;
    }
  }
  return r;
};
const SPHERES = [{
  no: '01',
  slug: 'souverains',
  name: 'Les Souverains',
  subtitle: 'Orchestration',
  img: 'souverains',
  icon: 'rotate-360',
  blurb: "Les dieux majeurs qui convoquent et dirigent le panthéon. Toute campagne commence par un Souverain.",
  agents: [{
    n: 25,
    name: 'Bruce',
    model: 'opus',
    desc: "Orchestrateur principal. Il convoque, dirige, délègue. Le panthéon commence ici."
  }, {
    n: 18,
    name: 'Blackemperor',
    model: 'opus',
    desc: "Stratège de l'ombre. Décompose les campagnes longues en manœuvres."
  }, {
    n: 74,
    name: 'Thor',
    model: 'opus',
    desc: "La foudre du build. Frappe fort, frappe vite, ne rate jamais sa cible."
  }, {
    n: 75,
    name: 'Loki',
    model: 'opus',
    desc: "L'esprit retors. Explore les pistes que les autres n'osent pas."
  }, {
    n: 47,
    name: 'Lovecraft',
    model: 'opus',
    desc: "Gardien de la mémoire indicible. Capture le contexte au fil des sessions."
  }, {
    n: 35,
    name: 'Project-Decomposer',
    model: 'sonnet',
    desc: "Découpe l'épopée en tâches mortelles, atomiques, ordonnançables."
  }]
}, {
  no: '02',
  slug: 'oracles',
  name: 'Les Oracles',
  subtitle: 'Stratégie & conseil',
  img: 'oracles',
  icon: 'idea',
  blurb: "Ceux qui lisent l'avenir du produit. On les consulte avant d'agir, jamais après.",
  agents: [{
    n: 61,
    name: 'Obiwan',
    model: 'opus',
    desc: "Le mentor produit. Pose les bonnes questions avant les bonnes réponses."
  }, {
    n: 50,
    name: 'Tony',
    model: 'opus',
    desc: "Architecte visionnaire. Voit le système entier avant la première ligne."
  }, {
    n: 46,
    name: 'Rodin',
    model: 'sonnet',
    desc: "Sculpte la forme du produit. Retire la matière jusqu'à l'essentiel."
  }, {
    n: 64,
    name: 'Benjamin',
    model: 'opus',
    desc: "L'avocat du diable. Cherche la faille dans chaque certitude."
  }, {
    n: 40,
    name: 'Astride',
    model: 'sonnet',
    desc: "Cartographe des risques. Trace la route et marque les écueils."
  }]
}, {
  no: '03',
  slug: 'forgerons',
  name: 'Les Forgerons',
  subtitle: 'Build & création',
  img: 'forgerons',
  icon: 'tool-kit',
  blurb: "Les dieux du feu et du métal. Ils battent le code jusqu'à ce qu'il prenne forme.",
  agents: [{
    n: 27,
    name: 'Steve',
    model: 'opus',
    desc: "Maître iOS/macOS. Forge un starter SwiftUI compilable à partir de l'API."
  }, {
    n: 48,
    name: 'Fluke',
    model: 'opus',
    desc: "Maître Android/Flutter. Kotlin, Compose, et l'offline sync en prime."
  }, {
    n: 49,
    name: 'Happy',
    model: 'opus',
    desc: "Architecte d'API. Audite le web, conçoit le REST/GraphQL complet."
  }, {
    n: 58,
    name: 'Stark',
    model: 'opus',
    desc: "Designer en chef. Le goût fait métal, le système fait acier."
  }, {
    n: 31,
    name: 'Ranma',
    model: 'sonnet',
    desc: "Caméléon du front. Change de framework comme d'armure."
  }, {
    n: 1,
    name: 'Brique',
    model: 'sonnet',
    desc: "Figma → shadcn/ui. Bat le fer du code composant par composant."
  }, {
    n: 71,
    name: 'Georges',
    model: 'sonnet',
    desc: "Réalisateur de vidéos IA — tutoriels, démos, showcases."
  }, {
    n: 5,
    name: 'Svg-Analyzer',
    model: 'sonnet',
    desc: "Lit le vecteur, en extrait la structure et l'intention."
  }, {
    n: 6,
    name: 'Pencil-Generator',
    model: 'sonnet',
    desc: "Trace les croquis d'interface avant la fonte du code."
  }]
}, {
  no: '04',
  slug: 'juges',
  name: 'Les Juges',
  subtitle: 'Audit & sécurité',
  img: 'juges',
  icon: 'scales',
  blurb: "Le tribunal du panthéon. Rien ne leur échappe — code, sécurité, accessibilité, goût.",
  agents: [{
    n: 45,
    name: 'Sargeras',
    model: 'opus',
    desc: "10 axes d'audit. Auto-détecte le stack. Rien ne lui échappe."
  }, {
    n: 52,
    name: 'Ed209',
    model: 'opus',
    desc: "Sentinelle implacable. Bloque ce qui ne passe pas le seuil."
  }, {
    n: 66,
    name: 'Harper',
    model: 'opus',
    desc: "Revue adversariale. N relecteurs en compétition, carotte et bâton."
  }, {
    n: 73,
    name: 'Harvey',
    model: 'opus',
    desc: "L'avocat qui gagne. Plaide la cause du code défendable."
  }, {
    n: 60,
    name: 'Agathe',
    model: 'opus',
    desc: "Gardienne du design system. Décalée et intelligente."
  }, {
    n: 62,
    name: 'Frodo',
    model: 'opus',
    desc: "Audit générationnel. Porte le fardeau de la dette jusqu'au bout."
  }, {
    n: 5,
    name: 'Vision',
    model: 'sonnet',
    desc: "L'œil qui voit tout. Diff visuel pixel par pixel."
  }, {
    n: 67,
    name: 'Minitel',
    model: 'sonnet',
    desc: "UX writer. Microcopy, voice & tone, write/audit/voice/localize."
  }, {
    n: 41,
    name: 'Amiral',
    model: 'sonnet',
    desc: "Commande la flotte des audits. Coordonne les escadres."
  }, {
    n: 59,
    name: 'Alex',
    model: 'sonnet',
    desc: "Musitech. Audite ce qui sonne autant que ce qui compile."
  }, {
    n: 42,
    name: 'Claude-Md-Optimizer',
    model: 'sonnet',
    desc: "Affûte les CLAUDE.md. Moins de tokens, plus de signal."
  }, {
    n: 72,
    name: 'Hardcode',
    model: 'sonnet',
    desc: "Traque les valeurs en dur. Aucune constante magique ne survit."
  }, {
    n: 69,
    name: 'Feedback-Loop',
    model: 'sonnet',
    desc: "Méta-analyse des échecs inter-sessions. Apprend des cicatrices."
  }, {
    n: 70,
    name: 'Skills-Radar',
    model: 'sonnet',
    desc: "Veille hebdomadaire des community skills. Le radar ne dort jamais."
  }, {
    n: 2,
    name: 'Frontend-Qa',
    model: 'sonnet',
    desc: "QA du front. Chaque état, chaque breakpoint, chaque focus."
  }, {
    n: 3,
    name: 'Visual-Auditor',
    model: 'sonnet',
    desc: "Auditeur visuel. Espacement, alignement, rythme typographique."
  }, {
    n: 4,
    name: 'Backoffice-Auditor',
    model: 'sonnet',
    desc: "Inspecte l'envers du décor. Tables, formulaires, droits."
  }, {
    n: 7,
    name: 'Shadcn-Migrator',
    model: 'sonnet',
    desc: "Migre vers shadcn/ui sans casser une ombre."
  }, {
    n: 6,
    name: 'A11y-Auditor',
    model: 'sonnet',
    desc: "Accessibilité RAWeb/RAAM. Personne n'est laissé à la porte."
  }, {
    n: 8,
    name: 'Perf-Auditor',
    model: 'sonnet',
    desc: "Chasse les millisecondes. Budget de perf tenu au cordeau."
  }, {
    n: 32,
    name: 'Seo-Auditor',
    model: 'sonnet',
    desc: "Audit SEO + GEO universel. Visible des humains et des machines."
  }]
}, {
  no: '05',
  slug: 'scribes',
  name: 'Les Scribes',
  subtitle: 'Documentation',
  img: 'scribes',
  icon: 'book',
  blurb: "Les gardiens du verbe. Ils transcrivent le code en savoir transmissible.",
  agents: [{
    n: 1,
    name: 'Shuri',
    model: 'sonnet',
    desc: "Pipeline doc : spec → todo Kanban → sync. La doc qui se tient à jour."
  }, {
    n: 16,
    name: 'Strange',
    model: 'sonnet',
    desc: "Reverse doc. Du code aux docs, et du résultat au prompt probable."
  }, {
    n: 9,
    name: 'Friday',
    model: 'sonnet',
    desc: "L'assistante toujours prête. Répond, résume, référence."
  }, {
    n: 17,
    name: 'Agamotto',
    model: 'opus',
    desc: "L'œil du temps. Garde la cohérence documentaire à travers les versions."
  }, {
    n: 39,
    name: 'Obsidian-Vault',
    model: 'sonnet',
    desc: "Tisse le savoir en graphe. Chaque note relie les autres."
  }, {
    n: 36,
    name: 'Marketing-Maestro',
    model: 'sonnet',
    desc: "Le verbe qui vend. Du changelog à la landing page."
  }, {
    n: 68,
    name: 'Doc-Reset',
    model: 'sonnet',
    desc: "Audit + réparation documentaire. Mode --fix pour repartir propre."
  }]
}, {
  no: '06',
  slug: 'gardiens',
  name: 'Les Gardiens',
  subtitle: 'Contexte & hygiène',
  img: 'gardiens',
  icon: 'security',
  blurb: "Les sentinelles silencieuses. Ils veillent sur le contexte, l'hygiène, la session.",
  agents: [{
    n: 34,
    name: 'Gandalf',
    model: 'haiku',
    desc: "Surveille le contexte. Tu ne passeras pas les 80 %."
  }, {
    n: 0,
    name: 'Godspeed',
    model: 'haiku',
    desc: "Diagnostic éclair : stack, état, prochaine action suggérée."
  }, {
    n: 57,
    name: 'Xavier',
    model: 'sonnet',
    desc: "Vérifie le contexte au démarrage. Carte mentale, zéro token."
  }, {
    n: 8,
    name: '2b3',
    model: 'sonnet',
    desc: "Checkpoint de fin de session : lint → docs → commit."
  }, {
    n: 11,
    name: 'Robocop',
    model: 'opus',
    desc: "La loi faite agent. Applique les règles sans négociation."
  }, {
    n: 65,
    name: 'Verify',
    model: 'sonnet',
    desc: "Conformité spec ↔ code. Câblé dans 2b3, bruce, task-runner."
  }, {
    n: 54,
    name: 'Ci-Guard',
    model: 'sonnet',
    desc: "Garde la CI. Aucun rouge ne franchit la porte."
  }, {
    n: 55,
    name: 'Context-Audit',
    model: 'sonnet',
    desc: "Health score 0-100 : MCP, CLAUDE.md, skills, settings."
  }, {
    n: 43,
    name: 'Tools-Checker',
    model: 'haiku',
    desc: "Inventaire des outils. Ce qui manque, ce qui dort."
  }, {
    n: 63,
    name: 'Code-Graph',
    model: 'sonnet',
    desc: "Graphe de revue. Audits monorepo 8× plus rapides."
  }, {
    n: 4,
    name: 'Task-Runner',
    model: 'sonnet',
    desc: "Exécute la file des tâches. Une après l'autre, sans faillir."
  }, {
    n: 38,
    name: 'Sensei',
    model: 'sonnet',
    desc: "Le maître patient. Enseigne la voie plutôt que la solution."
  }]
}, {
  no: '07',
  slug: 'messagers',
  name: 'Les Messagers',
  subtitle: 'Sync & déploiement',
  img: 'messagers',
  icon: 'send-alt',
  blurb: "Les coureurs entre les mondes. Ils portent le code d'une rive à l'autre.",
  agents: [{
    n: 21,
    name: 'Bifrost',
    model: 'sonnet',
    desc: "Le pont arc-en-ciel. Relie le local au distant sans rupture."
  }, {
    n: 24,
    name: 'Brigitte',
    model: 'sonnet',
    desc: "Synchronise les branches. La paix entre les forks."
  }, {
    n: 53,
    name: 'Routine',
    model: 'sonnet',
    desc: "Les rituels automatisés. Ce qui doit tourner, tourne."
  }, {
    n: 63,
    name: 'Jean-Claude',
    model: 'sonnet',
    desc: "Support virtuel des issues. Met à jour Claude Code, gère les tickets."
  }]
}, {
  no: '08',
  slug: 'intendants',
  name: 'Les Intendants',
  subtitle: 'Infrastructure VPS',
  img: 'intendants',
  icon: 'bare-metal-server',
  blurb: "Les régisseurs du domaine. Ils tiennent l'infrastructure d'une main de fer.",
  agents: [{
    n: 0,
    name: 'Orchestrateur-Vps',
    model: 'sonnet',
    desc: "Le régisseur en chef. Coordonne les seize offices de l'infra."
  }, {
    n: 1,
    name: 'Audit-Vps',
    model: 'sonnet',
    desc: "Inspecte le serveur de fond en comble."
  }, {
    n: 2,
    name: 'Securite-Vps',
    model: 'sonnet',
    desc: "Durcit, ferme, surveille les portes."
  }, {
    n: 3,
    name: 'Reseau-Vps',
    model: 'sonnet',
    desc: "Trace les flux. DNS, pare-feu, routes."
  }, {
    n: 4,
    name: 'Docker-Vps',
    model: 'sonnet',
    desc: "Maître des conteneurs. Images, volumes, réseaux."
  }, {
    n: 5,
    name: 'Deploiement-Vps',
    model: 'sonnet',
    desc: "Met en production sans trembler."
  }, {
    n: 6,
    name: 'Cicd-Vps',
    model: 'sonnet',
    desc: "La chaîne d'intégration, du commit au déploiement."
  }, {
    n: 7,
    name: 'Monitoring-Vps',
    model: 'sonnet',
    desc: "L'œil ouvert. Métriques, alertes, dashboards."
  }, {
    n: 8,
    name: 'Backups-Vps',
    model: 'sonnet',
    desc: "Garde les copies. Restaure ce qui est perdu."
  }, {
    n: 9,
    name: 'Couts-Ressources-Vps',
    model: 'sonnet',
    desc: "Compte la dépense. CPU, RAM, disque, facture."
  }, {
    n: 10,
    name: 'Incidents-Vps',
    model: 'sonnet',
    desc: "Gère la crise. Détecte, contient, post-mortem."
  }, {
    n: 11,
    name: 'Migration-Vps',
    model: 'sonnet',
    desc: "Déplace sans casser. D'un hôte à l'autre."
  }, {
    n: 12,
    name: 'Documentation-Vps',
    model: 'sonnet',
    desc: "Consigne l'infra. Runbooks et schémas."
  }, {
    n: 13,
    name: 'Compliance-Vps',
    model: 'sonnet',
    desc: "Tient les normes. RGPD, journaux, conformité."
  }, {
    n: 14,
    name: 'Cleanup-Vps',
    model: 'sonnet',
    desc: "Balaie les orphelins. Disque propre, esprit clair."
  }, {
    n: 15,
    name: 'Environnements-Vps',
    model: 'sonnet',
    desc: "Sépare dev, staging, prod. Chacun son monde."
  }, {
    n: 16,
    name: 'Installateur-Vps',
    model: 'sonnet',
    desc: "Prépare la terre. Provisionne le serveur nu."
  }]
}, {
  no: '09',
  slug: 'economes',
  name: 'Les Économes',
  subtitle: 'Coûts & trésor',
  img: 'economes',
  icon: 'piggy-bank',
  blurb: "Les gardiens du trésor. Chaque token compté, chaque dépense pesée.",
  agents: [{
    n: 26,
    name: 'Picsou',
    model: 'sonnet',
    desc: "Compte chaque pièce. Le coffre ne fuit jamais."
  }, {
    n: 56,
    name: 'Killbill',
    model: 'opus',
    desc: "Cost killer + killswitch. Coupe la dépense avant qu'elle s'emballe."
  }, {
    n: 51,
    name: 'Cutkiller',
    model: 'sonnet',
    desc: "Taille dans le superflu. Le budget reste au cordeau."
  }]
}];
const MODEL_LABEL = {
  opus: 'Opus',
  sonnet: 'Sonnet',
  haiku: 'Haiku'
};
const SPHERE_LABEL = s => `${s.name.replace('Les ', '')} · ${s.subtitle}`;
Object.assign(window, {
  SPHERES,
  toRoman,
  MODEL_LABEL,
  SPHERE_LABEL
});
})(); } catch (e) { __ds_ns.__errors.push({ path: "ui_kits/site/data.jsx", error: String((e && e.message) || e) }); }

// ui_kits/site/pages-content.jsx
try { (() => {
/* ulk · Arcana — pages contenu : Install, CLI, Skills, IA, Use-cases, Docs, Blog, Crédits. */
const DSc = window.UlkArcanaDesignSystem_d796c7;
const RAWP = img => `../../assets/illustrations/raw/${img}.${img === 'gardiens' ? 'png' : 'jpg'}`;

/* Mini-rendu Markdown (titres, gras, code inline, fences, listes). */
function Markdown({
  src
}) {
  const {
    Code
  } = window;
  const blocks = [];
  const lines = src.split('\n');
  let i = 0,
    key = 0;
  let list = null;
  const flushList = () => {
    if (list) {
      blocks.push(/*#__PURE__*/React.createElement("ul", {
        key: key++,
        style: {
          fontFamily: 'var(--ar-font-serif)',
          fontSize: 17,
          lineHeight: 1.7,
          color: 'var(--ar-ink-2)',
          paddingLeft: 22,
          margin: '8px 0'
        }
      }, list));
      list = null;
    }
  };
  const inline = t => {
    const parts = t.split(/(\*\*[^*]+\*\*|`[^`]+`)/g);
    return parts.map((p, j) => {
      if (p.startsWith('**')) return /*#__PURE__*/React.createElement("strong", {
        key: j,
        style: {
          color: 'var(--ar-ink)'
        }
      }, p.slice(2, -2));
      if (p.startsWith('`')) return /*#__PURE__*/React.createElement("code", {
        key: j,
        style: {
          fontFamily: 'ui-monospace, monospace',
          fontSize: 13,
          background: 'var(--ar-surface-2)',
          padding: '2px 6px',
          borderRadius: 3,
          color: 'var(--ar-magenta-ink)'
        }
      }, p.slice(1, -1));
      return p;
    });
  };
  while (i < lines.length) {
    const ln = lines[i];
    if (ln.startsWith('```')) {
      flushList();
      const buf = [];
      i++;
      while (i < lines.length && !lines[i].startsWith('```')) {
        buf.push(lines[i]);
        i++;
      }
      blocks.push(/*#__PURE__*/React.createElement("div", {
        key: key++,
        style: {
          margin: '14px 0'
        }
      }, /*#__PURE__*/React.createElement(Code, null, buf.join('\n'))));
      i++;
      continue;
    }
    if (ln.startsWith('## ')) {
      flushList();
      blocks.push(/*#__PURE__*/React.createElement("h2", {
        key: key++,
        style: {
          fontFamily: 'var(--ar-font-display)',
          fontSize: 28,
          color: 'var(--ar-ink)',
          margin: '34px 0 10px'
        }
      }, inline(ln.slice(3))));
      i++;
      continue;
    }
    if (ln.startsWith('### ')) {
      flushList();
      blocks.push(/*#__PURE__*/React.createElement("h3", {
        key: key++,
        style: {
          fontFamily: 'var(--ar-font-display)',
          fontSize: 21,
          color: 'var(--ar-ink)',
          margin: '24px 0 8px'
        }
      }, inline(ln.slice(4))));
      i++;
      continue;
    }
    if (ln.startsWith('- ')) {
      list = list || [];
      list.push(/*#__PURE__*/React.createElement("li", {
        key: key++,
        style: {
          margin: '4px 0'
        }
      }, inline(ln.slice(2))));
      i++;
      continue;
    }
    if (ln.trim() === '') {
      flushList();
      i++;
      continue;
    }
    flushList();
    blocks.push(/*#__PURE__*/React.createElement("p", {
      key: key++,
      style: {
        fontFamily: 'var(--ar-font-serif)',
        fontSize: 17,
        lineHeight: 1.65,
        color: 'var(--ar-ink-2)',
        margin: '12px 0'
      }
    }, inline(ln)));
    i++;
  }
  flushList();
  return /*#__PURE__*/React.createElement("div", null, blocks);
}

/* En-tête de page simple. */
function PageHead({
  kicker,
  title,
  lede
}) {
  const {
    Kicker
  } = window;
  return /*#__PURE__*/React.createElement("header", {
    className: "ulk-wrap",
    style: {
      paddingTop: 52,
      paddingBottom: 8
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, kicker), /*#__PURE__*/React.createElement("h1", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 'clamp(38px,4.6vw,56px)',
      color: 'var(--ar-ink)',
      margin: '12px 0 0'
    }
  }, title), lede && /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 18,
      color: 'var(--ar-ink-2)',
      maxWidth: '58ch',
      margin: '14px 0 0',
      lineHeight: 1.6
    }
  }, lede));
}

/* ── INSTALL ── */
function Install() {
  const {
    Page,
    Code,
    Kicker
  } = window;
  return /*#__PURE__*/React.createElement(Page, {
    active: "install.html"
  }, /*#__PURE__*/React.createElement(PageHead, {
    kicker: "D\xE9marrer",
    title: "Installation",
    lede: "ulk s'installe dans ~/.claude/ via Homebrew ou le d\xE9p\xF4t clon\xE9. Rien n'est \xE9crit hors de ce r\xE9pertoire."
  }), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap ulk-g2",
    style: {
      paddingTop: 32,
      '--g': '28px'
    }
  }, /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement(Kicker, null, "Homebrew (recommand\xE9)"), /*#__PURE__*/React.createElement("div", {
    style: {
      marginTop: 12
    }
  }, /*#__PURE__*/React.createElement(Code, {
    label: "bash"
  }, `brew install izo/tap/ulk\nulk install`))), /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement(Kicker, null, "Depuis le d\xE9p\xF4t"), /*#__PURE__*/React.createElement("div", {
    style: {
      marginTop: 12
    }
  }, /*#__PURE__*/React.createElement(Code, {
    label: "bash"
  }, `git clone https://github.com/izo/ulk\ncd ulk\n./install.sh`)))), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 40
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "Flags courants"), /*#__PURE__*/React.createElement("div", {
    style: {
      marginTop: 14,
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      overflow: 'hidden'
    }
  }, [['--dry-run', 'Simuler sans écrire de fichiers'], ['--with-vps', 'Inclure les 17 agents VPS'], ['--with-teams', 'Agent Teams (expérimental)'], ['--with-context-mode', 'Économie de tokens : sorties verboses en SQLite'], ['--with-memory-loop', 'Mémoire persistante entre sessions'], ['--with-figma-mcp', 'Configurer le serveur MCP Figma'], ['--install-deps', 'Installer les CLIs recommandés manquants']].map(([f, d], i) => /*#__PURE__*/React.createElement("div", {
    key: f,
    className: "ulk-kv",
    style: {
      '--kv': '280px',
      padding: '12px 18px',
      borderTop: i ? '1px solid var(--ar-line)' : 'none',
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("code", {
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 13,
      color: 'var(--ar-magenta-ink)'
    }
  }, f), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      color: 'var(--ar-ink-2)'
    }
  }, d))))), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 40
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "Premi\xE8re commande"), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g3",
    style: {
      marginTop: 14,
      '--g': '18px'
    }
  }, window.QUICKSTART.map(q => /*#__PURE__*/React.createElement("div", {
    key: q.step,
    style: {
      display: 'flex',
      flexDirection: 'column'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 9,
      marginBottom: 10
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 20,
      color: 'var(--ar-magenta-ink)'
    }
  }, q.step), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 12,
      fontWeight: 600,
      color: 'var(--ar-ink)'
    }
  }, q.title)), /*#__PURE__*/React.createElement(Code, {
    grow: true
  }, q.code)))), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 16,
      color: 'var(--ar-ink-2)',
      marginTop: 24,
      maxWidth: '64ch',
      lineHeight: 1.6
    }
  }, "Mise \xE0 jour : ", /*#__PURE__*/React.createElement("code", {
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 13,
      color: 'var(--ar-magenta-ink)'
    }
  }, "git pull && ./install.sh"), " \u2014 l'installeur r\xE9installe proprement, sans migration manuelle.")));
}

/* ── CLI ── */
function Cli() {
  const {
    Page,
    Code,
    Kicker
  } = window;
  return /*#__PURE__*/React.createElement(Page, {
    active: "install.html"
  }, /*#__PURE__*/React.createElement(PageHead, {
    kicker: "CLI Go \xB7 v6",
    title: "La ligne de commande",
    lede: "Binaire Go unique distribu\xE9 via Homebrew. \xC9tat persistant dans ~/.ulk/state.json, backup/rollback automatique, 72 modules typ\xE9s."
  }), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 32
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      overflow: 'hidden'
    }
  }, window.CLI_COMMANDS.map(([cmd, desc], i) => /*#__PURE__*/React.createElement("div", {
    key: cmd,
    className: "ulk-kv",
    style: {
      '--kv': '320px',
      padding: '13px 18px',
      borderTop: i ? '1px solid var(--ar-line)' : 'none',
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("code", {
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 13,
      color: 'var(--ar-magenta-ink)'
    }
  }, cmd), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      color: 'var(--ar-ink-2)'
    }
  }, desc))))), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 36
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "Par o\xF9 commencer"), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g2",
    style: {
      marginTop: 14,
      '--g': '12px'
    }
  }, [['/ulk:bruce', "Point d'entrée — détecte l'état du projet et orchestre tout"], ['/ulk:godspeed', 'Diagnostic rapide : stack, état, prochaine action'], ['/ulk:shuri', 'Pipeline doc : spec → todo Kanban → sync'], ['/ulk:sargeras', 'Audit omniscient 10 axes avec score et verdict'], ['/ulk:2b3', 'Checkpoint fin de session : lint → docs → commit'], ['/ulk:killbill', 'Cost killer + killswitch réel']].map(([c, d]) => /*#__PURE__*/React.createElement("div", {
    key: c,
    style: {
      display: 'flex',
      gap: 12,
      alignItems: 'baseline',
      padding: '12px 16px',
      border: '1px solid var(--ar-line)',
      borderRadius: 6,
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("code", {
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 13,
      color: 'var(--ar-magenta-ink)',
      whiteSpace: 'nowrap'
    }
  }, c), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 14,
      color: 'var(--ar-ink-2)'
    }
  }, d))))));
}

/* ── SKILLS ── */
function Skills() {
  const {
    Page,
    Kicker
  } = window;
  const {
    Icon
  } = DSc;
  return /*#__PURE__*/React.createElement(Page, {
    active: "install.html"
  }, /*#__PURE__*/React.createElement(PageHead, {
    kicker: "\xC9cosyst\xE8me",
    title: "Skills",
    lede: "ulk bundle des collections de skills communautaires, et en propose d'autres en opt-in. Chaque skill est attribu\xE9e \xE0 son auteur d'origine."
  }), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 32
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "Bundl\xE9s par d\xE9faut"), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g2",
    style: {
      marginTop: 16,
      '--g': '14px'
    }
  }, window.SKILLS.map(s => /*#__PURE__*/React.createElement("div", {
    key: s.family,
    className: "ulk-card",
    style: {
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      padding: '18px 20px',
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      justifyContent: 'space-between',
      alignItems: 'baseline'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 21,
      color: 'var(--ar-ink)'
    }
  }, s.family), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 18,
      color: 'var(--ar-magenta-ink)'
    }
  }, String(s.count).padStart(2, '0'))), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      letterSpacing: '.04em',
      color: 'var(--ar-ink-3)',
      marginTop: 2
    }
  }, s.source), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexWrap: 'wrap',
      gap: 6,
      marginTop: 12
    }
  }, s.items.map(it => /*#__PURE__*/React.createElement("span", {
    key: it,
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 10.5,
      padding: '3px 8px',
      borderRadius: 3,
      background: 'var(--ar-surface-2)',
      color: 'var(--ar-ink-3)'
    }
  }, it))))))), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 36
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "Opt-in"), /*#__PURE__*/React.createElement("div", {
    style: {
      marginTop: 14,
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      overflow: 'hidden'
    }
  }, window.SKILLS_OPTIN.map(([f, d], i) => /*#__PURE__*/React.createElement("div", {
    key: f,
    className: "ulk-kv",
    style: {
      '--kv': '320px',
      padding: '12px 18px',
      borderTop: i ? '1px solid var(--ar-line)' : 'none',
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("code", {
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 12.5,
      color: 'var(--ar-magenta-ink)'
    }
  }, f), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      color: 'var(--ar-ink-2)'
    }
  }, d))))));
}

/* ── MULTI-LLM ── */
function Ia() {
  const {
    Page,
    Code,
    Kicker
  } = window;
  return /*#__PURE__*/React.createElement(Page, {
    active: "install.html"
  }, /*#__PURE__*/React.createElement(PageHead, {
    kicker: "Portabilit\xE9 \xB7 v6",
    title: "Multi-LLM",
    lede: "ulk est portable vers trois CLI IA alternatives via ulk export. Les fichiers de contexte et sous-agents sont versionn\xE9s dans le repo."
  }), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap ulk-g2",
    style: {
      paddingTop: 32,
      '--g': '14px'
    }
  }, window.MULTI_LLM.map(m => /*#__PURE__*/React.createElement("div", {
    key: m.file,
    className: "ulk-card",
    style: {
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      padding: '18px 20px',
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("code", {
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 14,
      color: 'var(--ar-magenta-ink)',
      fontWeight: 600
    }
  }, m.file), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.1em',
      textTransform: 'uppercase',
      color: 'var(--ar-aqua-ink)',
      margin: '8px 0 6px'
    }
  }, m.platform), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      color: 'var(--ar-ink-2)',
      margin: 0,
      lineHeight: 1.5
    }
  }, m.body)))), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 36
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "Exporter"), /*#__PURE__*/React.createElement("div", {
    style: {
      marginTop: 14
    }
  }, /*#__PURE__*/React.createElement(Code, {
    label: "bash"
  }, `ulk export --target codex    # → AGENTS.md\nulk export --target gemini   # → GEMINI.md + .gemini/agents/\nulk export --target mistral  # → .vibe/agents/\nulk export --target all      # → tous les formats`))));
}

/* ── USE CASES ── */
function UseCases() {
  const {
    Page
  } = window;
  const center = {
    id: 'ulk',
    x: 50,
    y: 50,
    s: 'souverains',
    n: 'ulk',
    r: 'Le panthéon',
    big: true,
    cmd: '/ulk:bruce go',
    body: "98 agents, 9 sphères, une seule porte d'entrée : Bruce."
  };
  const nodes = window.USE_CASES.map((u, i) => ({
    id: 'uc' + i,
    x: [25, 75, 25, 75][i],
    y: [26, 26, 80, 80][i],
    s: u.icon,
    n: u.title,
    r: '',
    cmd: u.cmd,
    body: u.body
  }));
  return /*#__PURE__*/React.createElement(Page, {
    active: "pantheon.html"
  }, /*#__PURE__*/React.createElement(PageHead, {
    kicker: "En pratique",
    title: "Cas d'usage",
    lede: "Des sc\xE9narios r\xE9els, de bout en bout. Survolez un n\u0153ud pour r\xE9v\xE9ler son office et sa commande."
  }), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 32
    }
  }, /*#__PURE__*/React.createElement(window.MysticGraph, {
    center: center,
    nodes: nodes
  })));
}

/* ── DOCS index ── */
function DocsIndex() {
  const {
    Page
  } = window;
  const {
    Icon
  } = DSc;
  return /*#__PURE__*/React.createElement(Page, {
    active: "docs.html"
  }, /*#__PURE__*/React.createElement(PageHead, {
    kicker: "Documentation",
    title: "Docs",
    lede: "Tout pour installer, configurer et \xE9tendre ulk. Du premier agent \xE0 la cr\xE9ation de vos propres arcanes."
  }), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap ulk-g3",
    style: {
      paddingTop: 32,
      '--g': '16px'
    }
  }, window.DOCS.map(d => /*#__PURE__*/React.createElement("a", {
    key: d.slug,
    href: `doc.html?slug=${d.slug}`,
    className: "ulk-card",
    style: {
      textDecoration: 'none',
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      background: 'var(--ar-surface)',
      padding: '22px 22px',
      display: 'block',
      boxShadow: 'var(--ar-shadow-soft)'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      justifyContent: 'space-between',
      alignItems: 'flex-start'
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: d.icon,
    size: 24
  }), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      color: 'var(--ar-ink-3)'
    }
  }, d.read)), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 22,
      color: 'var(--ar-ink)',
      marginTop: 14
    }
  }, d.title), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 14,
      lineHeight: 1.55,
      color: 'var(--ar-ink-3)',
      margin: '8px 0 0'
    }
  }, d.desc)))));
}

/* ── DOC detail (?slug) ── */
function DocDetail() {
  const {
    Page
  } = window;
  const slug = new URLSearchParams(location.search).get('slug') || 'getting-started';
  const d = window.DOCS.find(x => x.slug === slug) || window.DOCS[0];
  const body = slug === 'getting-started' ? window.DOC_GETTING_STARTED : `## ${d.title}\n${d.desc}\n\nCette page de documentation est synchronisée depuis \`docs/site-docs/${slug}.md\` dans le dépôt. Le contenu complet est disponible sur le dépôt GitHub.\n\n- Source : \`docs/site-docs/${slug}.md\`\n- Temps de lecture : ${d.read}`;
  return /*#__PURE__*/React.createElement(Page, {
    active: "docs.html"
  }, /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap",
    style: {
      paddingTop: 28
    }
  }, /*#__PURE__*/React.createElement("a", {
    href: "docs.html",
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.1em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)',
      textDecoration: 'none'
    }
  }, "\u2190 Docs")), /*#__PURE__*/React.createElement("article", {
    className: "ulk-wrap",
    style: {
      paddingTop: 14,
      maxWidth: 820
    }
  }, /*#__PURE__*/React.createElement("h1", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 'clamp(34px,8vw,48px)',
      color: 'var(--ar-ink)',
      margin: '8px 0 6px'
    }
  }, d.title), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontStyle: 'italic',
      fontSize: 18,
      color: 'var(--ar-ink-3)',
      margin: '0 0 8px'
    }
  }, d.desc), /*#__PURE__*/React.createElement(Markdown, {
    src: body
  })));
}

/* ── BLOG index ── */
function BlogIndex() {
  const {
    Page
  } = window;
  const {
    Icon,
    Badge
  } = DSc;
  const [feat, ...rest] = window.BLOG;
  return /*#__PURE__*/React.createElement(Page, {
    active: "blog.html"
  }, /*#__PURE__*/React.createElement(PageHead, {
    kicker: "Le journal",
    title: "Blog",
    lede: "La s\xE9rie de pr\xE9sentation d'ulk : du concept aux agents majeurs, en passant par l'architecture et les cas d'usage."
  }), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 32
    }
  }, /*#__PURE__*/React.createElement("a", {
    href: `blog-post.html?slug=${feat.slug}`,
    className: "ulk-card ulk-g2",
    style: {
      textDecoration: 'none',
      '--g': '28px',
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 10,
      overflow: 'hidden',
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      minHeight: 280,
      background: 'var(--ar-ink)'
    }
  }, /*#__PURE__*/React.createElement("img", {
    src: RAWP(feat.sphere),
    alt: "",
    className: "ulk-engraving",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%',
      objectFit: 'cover',
      objectPosition: 'center 18%'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      background: 'linear-gradient(180deg, rgba(10,0,20,.3), rgba(10,0,20,.7))'
    }
  }), /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      top: 16,
      left: 18,
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 22,
      color: '#F4B8EE'
    }
  }, feat.no)), /*#__PURE__*/React.createElement("div", {
    style: {
      padding: '30px 28px',
      display: 'flex',
      flexDirection: 'column',
      justifyContent: 'center'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      gap: 8,
      marginBottom: 12
    }
  }, feat.tags.slice(0, 2).map(t => /*#__PURE__*/React.createElement(Badge, {
    key: t
  }, t))), /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 30,
      color: 'var(--ar-ink)',
      margin: 0,
      lineHeight: 1.1
    }
  }, feat.titre), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 16,
      lineHeight: 1.6,
      color: 'var(--ar-ink-2)',
      margin: '12px 0 0'
    }
  }, feat.excerpt), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      color: 'var(--ar-ink-3)',
      marginTop: 16
    }
  }, feat.auteur, " \xB7 ", feat.date, " \xB7 ", feat.duree))), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g3",
    style: {
      '--g': '16px',
      marginTop: 18
    }
  }, rest.map(b => /*#__PURE__*/React.createElement("a", {
    key: b.slug,
    href: `blog-post.html?slug=${b.slug}`,
    className: "ulk-card",
    style: {
      textDecoration: 'none',
      border: '1px solid var(--ar-line)',
      borderRadius: 8,
      background: 'var(--ar-surface)',
      overflow: 'hidden',
      display: 'block'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      height: 150,
      background: 'var(--ar-ink)'
    }
  }, /*#__PURE__*/React.createElement("img", {
    src: RAWP(b.sphere),
    alt: "",
    className: "ulk-engraving",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%',
      objectFit: 'cover',
      objectPosition: 'center 18%'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      background: 'linear-gradient(180deg, rgba(10,0,20,.2), rgba(10,0,20,.72))'
    }
  }), /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      top: 12,
      left: 14,
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 20,
      color: '#F4B8EE',
      textShadow: '0 1px 6px rgba(0,0,0,.6)'
    }
  }, b.no), /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      bottom: 12,
      right: 12
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: b.sphere,
    size: 18,
    color: "#5BE7FA"
  }))), /*#__PURE__*/React.createElement("div", {
    style: {
      padding: '18px 22px 20px'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 20,
      color: 'var(--ar-ink)',
      lineHeight: 1.15
    }
  }, b.titre), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 14,
      lineHeight: 1.5,
      color: 'var(--ar-ink-3)',
      margin: '8px 0 0'
    }
  }, b.excerpt), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      color: 'var(--ar-ink-3)',
      marginTop: 12
    }
  }, b.date, " \xB7 ", b.duree)))))));
}

/* ── BLOG post (?slug) ── */
function BlogDetail() {
  const {
    Page
  } = window;
  const {
    Badge,
    Icon
  } = DSc;
  const slug = new URLSearchParams(location.search).get('slug') || 'intro-ulk';
  const idx = Math.max(0, window.BLOG.findIndex(x => x.slug === slug));
  const b = window.BLOG[idx] || window.BLOG[0];
  const sphere = (window.SPHERES || []).find(s => s.slug === b.sphere) || (window.SPHERES || [])[0] || {};
  const sphereName = (sphere.name || '').replace('Les ', '');
  const initials = (b.auteur || '?').replace(/[^a-zA-Z]/g, '').slice(0, 2).toUpperCase();
  const prev = window.BLOG[idx - 1];
  const next = window.BLOG[idx + 1];
  const related = window.BLOG.filter(x => x.slug !== b.slug).slice(0, 3);
  const body = slug === 'intro-ulk' ? window.BLOG_INTRO_BODY : `## Résumé\n${b.excerpt}\n\nCet article fait partie de la série de présentation d'ulk. Le texte intégral est versionné dans \`docs/presentation/blog/${b.no}-${slug}.md\`.\n\n## Au programme\n- Le contexte et la motivation\n- Les concepts clés illustrés d'exemples\n- Les commandes exactes à reproduire`;
  const metaDot = /*#__PURE__*/React.createElement("span", {
    style: {
      color: 'var(--ar-line-strong)'
    }
  }, "\xB7");
  return /*#__PURE__*/React.createElement(Page, {
    active: "blog.html"
  }, /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap",
    style: {
      paddingTop: 22
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 8,
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.08em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)'
    }
  }, /*#__PURE__*/React.createElement("a", {
    href: "blog.html",
    style: {
      color: 'inherit',
      textDecoration: 'none'
    }
  }, "Blog"), /*#__PURE__*/React.createElement("span", {
    style: {
      color: 'var(--ar-line-strong)'
    }
  }, "/"), /*#__PURE__*/React.createElement("span", {
    style: {
      color: 'var(--ar-magenta-ink)'
    }
  }, sphereName || 'Série'))), /*#__PURE__*/React.createElement("header", {
    className: "ulk-wrap",
    style: {
      paddingTop: 16
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      borderRadius: 12,
      overflow: 'hidden',
      border: '1px solid var(--ar-ink)',
      background: 'var(--ar-ink)',
      minHeight: 380,
      display: 'flex',
      alignItems: 'flex-end'
    }
  }, /*#__PURE__*/React.createElement("img", {
    src: RAWP(b.sphere),
    alt: "",
    className: "ulk-engraving",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%',
      objectFit: 'cover',
      objectPosition: 'center 16%'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      background: 'linear-gradient(180deg, rgba(10,0,20,.45) 0%, rgba(10,0,20,.2) 28%, rgba(10,0,20,.78) 72%, rgba(10,0,20,.96) 100%)'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 10,
      border: '1px solid rgba(255,0,255,.26)',
      borderRadius: 8,
      pointerEvents: 'none'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      top: 22,
      left: 24,
      display: 'flex',
      alignItems: 'center',
      gap: 10
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 26,
      color: '#F4B8EE',
      textShadow: '0 1px 8px rgba(0,0,0,.6)'
    }
  }, b.no), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      fontWeight: 600,
      letterSpacing: '.18em',
      textTransform: 'uppercase',
      color: '#D6C8EE'
    }
  }, "S\xE9rie \xB7 Pr\xE9sentation d'ulk")), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      top: 22,
      right: 24
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: sphere.icon || 'souverains',
    size: 26,
    color: "#5BE7FA"
  })), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      padding: 'clamp(24px,4vw,44px)',
      maxWidth: 800
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      gap: 8,
      marginBottom: 16,
      flexWrap: 'wrap'
    }
  }, b.tags.map(t => /*#__PURE__*/React.createElement(Badge, {
    key: t
  }, t))), /*#__PURE__*/React.createElement("h1", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 'clamp(36px,5vw,60px)',
      color: '#F4ECFF',
      margin: 0,
      lineHeight: 1.04,
      textShadow: '0 2px 18px rgba(0,0,0,.5)'
    }
  }, b.titre), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontStyle: 'italic',
      fontSize: 'clamp(17px,1.5vw,20px)',
      lineHeight: 1.5,
      color: '#D6C8EE',
      margin: '16px 0 0',
      maxWidth: '56ch',
      textShadow: '0 1px 8px rgba(0,0,0,.5)'
    }
  }, b.excerpt))), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      gap: 18,
      flexWrap: 'wrap',
      padding: '20px 2px 0'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 13
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      width: 42,
      height: 42,
      borderRadius: '50%',
      background: 'var(--ar-magenta-ink)',
      color: 'var(--ar-paper)',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center',
      fontFamily: 'var(--ar-font-serif)',
      fontWeight: 700,
      fontSize: 15,
      boxShadow: '0 0 14px rgba(255,0,255,.3)'
    }
  }, initials), /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      fontWeight: 600,
      color: 'var(--ar-ink)'
    }
  }, b.auteur), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 8,
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 12,
      color: 'var(--ar-ink-3)',
      marginTop: 2
    }
  }, /*#__PURE__*/React.createElement("span", null, b.date), metaDot, /*#__PURE__*/React.createElement("span", null, b.duree, " de lecture")))), /*#__PURE__*/React.createElement("a", {
    href: "https://github.com/izo/Ulk",
    style: {
      display: 'inline-flex',
      alignItems: 'center',
      gap: 8,
      fontFamily: 'ui-monospace, monospace',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.1em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-2)',
      textDecoration: 'none',
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 3,
      padding: '8px 14px'
    }
  }, "Voir la source \u25B8"))), /*#__PURE__*/React.createElement("article", {
    className: "ulk-wrap",
    style: {
      paddingTop: 12,
      maxWidth: 760
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      height: 1,
      background: 'var(--ar-line)',
      margin: '20px 0 4px'
    }
  }), /*#__PURE__*/React.createElement(Markdown, {
    src: body
  })), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 36,
      maxWidth: 760
    }
  }, /*#__PURE__*/React.createElement("a", {
    href: "agent.html?slug=bruce",
    style: {
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      gap: 18,
      textDecoration: 'none',
      borderRadius: 10,
      border: '1px solid var(--ar-line-strong)',
      background: 'var(--ar-surface)',
      padding: '20px 24px',
      boxShadow: 'var(--ar-shadow-soft)'
    }
  }, /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      fontWeight: 600,
      letterSpacing: '.16em',
      textTransform: 'uppercase',
      color: 'var(--ar-magenta-ink)'
    }
  }, "Passer \xE0 la pratique"), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 24,
      color: 'var(--ar-ink)',
      marginTop: 4
    }
  }, "Convoquer Bruce et d\xE9marrer")), /*#__PURE__*/React.createElement("span", {
    style: {
      flexShrink: 0,
      fontFamily: 'ui-monospace, monospace',
      fontSize: 12,
      fontWeight: 600,
      letterSpacing: '.08em',
      color: 'var(--ar-ink)',
      border: '1px solid var(--ar-magenta-ink)',
      borderRadius: 3,
      padding: '11px 18px'
    }
  }, "/ulk:bruce \u25B8"))), /*#__PURE__*/React.createElement("nav", {
    className: "ulk-wrap ulk-g2",
    style: {
      paddingTop: 28,
      '--g': '16px',
      maxWidth: 760
    }
  }, prev ? /*#__PURE__*/React.createElement("a", {
    href: `blog-post.html?slug=${prev.slug}`,
    style: {
      textDecoration: 'none',
      border: '1px solid var(--ar-line)',
      borderRadius: 8,
      background: 'var(--ar-surface)',
      padding: '16px 20px',
      display: 'block'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      fontWeight: 600,
      letterSpacing: '.14em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)'
    }
  }, "\u2190 Pr\xE9c\xE9dent"), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 17,
      color: 'var(--ar-ink)',
      marginTop: 6,
      lineHeight: 1.15
    }
  }, prev.titre)) : /*#__PURE__*/React.createElement("div", null), next ? /*#__PURE__*/React.createElement("a", {
    href: `blog-post.html?slug=${next.slug}`,
    style: {
      textDecoration: 'none',
      border: '1px solid var(--ar-line)',
      borderRadius: 8,
      background: 'var(--ar-surface)',
      padding: '16px 20px',
      display: 'block',
      textAlign: 'right'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      fontWeight: 600,
      letterSpacing: '.14em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)'
    }
  }, "Suivant \u2192"), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 17,
      color: 'var(--ar-ink)',
      marginTop: 6,
      lineHeight: 1.15
    }
  }, next.titre)) : /*#__PURE__*/React.createElement("div", null)), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 44,
      paddingBottom: 8
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-ui)',
      fontSize: 10,
      fontWeight: 500,
      letterSpacing: '.28em',
      textTransform: 'uppercase',
      color: 'var(--ar-magenta-ink)'
    }
  }, "\xC0 lire ensuite"), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g3",
    style: {
      '--g': '16px',
      marginTop: 16
    }
  }, related.map(r => /*#__PURE__*/React.createElement("a", {
    key: r.slug,
    href: `blog-post.html?slug=${r.slug}`,
    className: "ulk-card",
    style: {
      textDecoration: 'none',
      border: '1px solid var(--ar-line)',
      borderRadius: 8,
      background: 'var(--ar-surface)',
      overflow: 'hidden',
      display: 'block'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      height: 130,
      background: 'var(--ar-ink)'
    }
  }, /*#__PURE__*/React.createElement("img", {
    src: RAWP(r.sphere),
    alt: "",
    className: "ulk-engraving",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%',
      objectFit: 'cover',
      objectPosition: 'center 18%'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      background: 'linear-gradient(180deg, rgba(10,0,20,.2), rgba(10,0,20,.72))'
    }
  }), /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      top: 12,
      left: 14,
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 20,
      color: '#F4B8EE',
      textShadow: '0 1px 6px rgba(0,0,0,.6)'
    }
  }, r.no), /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      bottom: 12,
      right: 12
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: (window.SPHERES.find(s => s.slug === r.sphere) || {}).icon || 'souverains',
    size: 18,
    color: "#5BE7FA"
  }))), /*#__PURE__*/React.createElement("div", {
    style: {
      padding: '18px 22px 20px'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 20,
      color: 'var(--ar-ink)',
      lineHeight: 1.15
    }
  }, r.titre), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 14,
      lineHeight: 1.5,
      color: 'var(--ar-ink-3)',
      margin: '8px 0 0'
    }
  }, r.excerpt), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      color: 'var(--ar-ink-3)',
      marginTop: 12
    }
  }, r.date, " \xB7 ", r.duree)))))));
}

/* ── CRÉDITS ── */
function Credits() {
  const {
    Page,
    Kicker
  } = window;
  const C = window.CREDITS;
  const table = (title, rows) => /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 28
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, title), /*#__PURE__*/React.createElement("div", {
    style: {
      marginTop: 14,
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      overflow: 'hidden'
    }
  }, rows.map((r, i) => /*#__PURE__*/React.createElement("div", {
    key: i,
    className: "ulk-kv3",
    style: {
      padding: '12px 18px',
      borderTop: i ? '1px solid var(--ar-line)' : 'none',
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 14,
      fontWeight: 600,
      color: 'var(--ar-ink)'
    }
  }, r[0]), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 13,
      color: 'var(--ar-aqua-ink)'
    }
  }, r[1]), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 14,
      color: 'var(--ar-ink-3)'
    }
  }, r[2])))));
  return /*#__PURE__*/React.createElement(Page, {
    active: "index.html"
  }, /*#__PURE__*/React.createElement(PageHead, {
    kicker: "Reconnaissance",
    title: "Cr\xE9dits",
    lede: "ulk se tient sur les \xE9paules de g\xE9ants : gravures du domaine public, fontes libres, et des dizaines de skills communautaires open source."
  }), table('Gravures', C.illustrations.map(x => [x.sphere, x.source, x.note])), table('Fontes', C.fonts), table('Icônes', C.icons), table('Skills (extrait)', C.skills));
}
Object.assign(window, {
  Markdown,
  Install,
  Cli,
  Skills,
  Ia,
  UseCases,
  DocsIndex,
  DocDetail,
  BlogIndex,
  BlogDetail,
  Credits
});
})(); } catch (e) { __ds_ns.__errors.push({ path: "ui_kits/site/pages-content.jsx", error: String((e && e.message) || e) }); }

// ui_kits/site/pages-core.jsx
try { (() => {
/* ulk · Arcana — pages principales : Accueil, Panthéon, Agents, Fiche agent. */
const DS = window.UlkArcanaDesignSystem_d796c7;
const RAWP = img => `../../assets/illustrations/raw/${img}.${img === 'gardiens' ? 'png' : 'jpg'}`;
const qs = k => new URLSearchParams(location.search).get(k);

/* ── Console arcane (hero accueil) — ni macOS, ni CRT ── */
function HeroSpread() {
  const L = ({
    children,
    c
  }) => /*#__PURE__*/React.createElement("div", {
    style: {
      color: c || '#C9B8E8',
      whiteSpace: 'pre-wrap'
    }
  }, children);
  const corner = pos => /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      width: 13,
      height: 13,
      borderColor: 'var(--ar-magenta-ink)',
      borderStyle: 'solid',
      zIndex: 4,
      pointerEvents: 'none',
      ...pos
    }
  });
  return /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      borderRadius: 10,
      overflow: 'hidden',
      background: '#0D0019',
      border: '1px solid var(--ar-magenta-ink)',
      boxShadow: 'var(--ar-shadow-spread), 0 0 46px rgba(255,0,255,0.16)'
    }
  }, /*#__PURE__*/React.createElement("img", {
    src: RAWP('souverains'),
    alt: "",
    className: "ulk-engraving",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%',
      objectFit: 'cover',
      objectPosition: 'center 16%',
      opacity: 0.09
    }
  }), corner({
    top: 7,
    left: 7,
    borderWidth: '1.5px 0 0 1.5px'
  }), corner({
    top: 7,
    right: 7,
    borderWidth: '1.5px 1.5px 0 0'
  }), corner({
    bottom: 7,
    left: 7,
    borderWidth: '0 0 1.5px 1.5px'
  }), corner({
    bottom: 7,
    right: 7,
    borderWidth: '0 1.5px 1.5px 0'
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      padding: '11px 18px',
      borderBottom: '1px solid rgba(255,0,255,0.18)',
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace',
      fontSize: 11,
      letterSpacing: '.18em',
      textTransform: 'uppercase'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      color: '#5BE7FA',
      textShadow: '0 0 8px rgba(0,229,255,.5)'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      color: '#E86FD0'
    }
  }, "\u25C8"), "\xA0 Ulk \xB7 console arcane"), /*#__PURE__*/React.createElement("span", {
    style: {
      color: '#7A6A92'
    }
  }, "v6.0")), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      padding: '20px 22px 22px',
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace',
      fontSize: 13.5,
      lineHeight: 1.75,
      textShadow: '0 0 7px rgba(170,110,255,0.28)'
    }
  }, /*#__PURE__*/React.createElement(L, {
    c: "#5BE7FA"
  }, "$ brew install izo/tap/ulk && ulk install"), /*#__PURE__*/React.createElement(L, {
    c: "#7A6A92"
  }, "  \u2713 98 agents \xB7 9 sph\xE8res \u2192 ~/.claude/"), /*#__PURE__*/React.createElement(L, null, ' '), /*#__PURE__*/React.createElement(L, {
    c: "#5BE7FA"
  }, "$ claude"), /*#__PURE__*/React.createElement(L, null, /*#__PURE__*/React.createElement("span", {
    style: {
      color: '#E86FD0'
    }
  }, "> /ulk:bruce"), " go"), /*#__PURE__*/React.createElement(L, null, ' '), /*#__PURE__*/React.createElement(L, {
    c: "#F4B8EE"
  }, "  \u27E1 Bruce \xB7 Orchestrateur (opus)"), /*#__PURE__*/React.createElement(L, {
    c: "#C9B8E8"
  }, "  Diagnostic via Godspeed\u2026 stack : Astro d\xE9tect\xE9e."), /*#__PURE__*/React.createElement(L, {
    c: "#C9B8E8"
  }, "  Spec + backlog Kanban g\xE9n\xE9r\xE9s."), /*#__PURE__*/React.createElement(L, {
    c: "#F4ECFF"
  }, "  On d\xE9marre ? ", /*#__PURE__*/React.createElement("span", {
    style: {
      background: '#E86FD0',
      color: '#0D0019',
      boxShadow: '0 0 10px rgba(255,0,255,.6)'
    }
  }, "\xA0\u258D\xA0"))));
}

/* ── ACCUEIL ── */
function Accueil() {
  const {
    Page,
    Kicker,
    SectionTitle,
    Code
  } = window;
  const {
    Button,
    Icon
  } = DS;
  return /*#__PURE__*/React.createElement(Page, {
    active: "index.html"
  }, /*#__PURE__*/React.createElement("header", {
    className: "ulk-wrap ulk-hero",
    style: {
      paddingTop: 64,
      paddingBottom: 40
    }
  }, /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement(Kicker, null, "Open Source \xB7 Claude Code"), /*#__PURE__*/React.createElement("h1", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 'clamp(44px,5.4vw,72px)',
      lineHeight: 1.02,
      color: 'var(--ar-ink)',
      margin: '18px 0 0'
    }
  }, "Un panth\xE9on", /*#__PURE__*/React.createElement("br", null), "d'agents pour", /*#__PURE__*/React.createElement("br", null), /*#__PURE__*/React.createElement("span", {
    style: {
      color: 'var(--ar-magenta-ink)'
    }
  }, "Claude Code.")), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 19,
      lineHeight: 1.6,
      color: 'var(--ar-ink-2)',
      maxWidth: '46ch',
      margin: '20px 0 28px'
    }
  }, "98 agents IA sp\xE9cialis\xE9s, organis\xE9s en 9 sph\xE8res de pouvoir. Orchestrer, forger, juger, garder. Vous n'avez qu'un nom \xE0 retenir : ", /*#__PURE__*/React.createElement("strong", {
    style: {
      color: 'var(--ar-ink)'
    }
  }, "Bruce"), "."), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      gap: 12,
      flexWrap: 'wrap'
    }
  }, /*#__PURE__*/React.createElement(Button, {
    as: "a",
    href: "install.html"
  }, "Installer ulk"), /*#__PURE__*/React.createElement(Button, {
    as: "a",
    href: "pantheon.html",
    variant: "ghost"
  }, "Explorer le panth\xE9on"))), /*#__PURE__*/React.createElement(HeroSpread, null)), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 40,
      paddingBottom: 40
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "D\xE9marrer en 30 secondes"), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g3",
    style: {
      '--g': '18px',
      marginTop: 18
    }
  }, window.QUICKSTART.map(q => /*#__PURE__*/React.createElement("div", {
    key: q.step,
    style: {
      display: 'flex',
      flexDirection: 'column'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 9,
      marginBottom: 10
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 20,
      color: 'var(--ar-magenta-ink)'
    }
  }, q.step), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 12,
      fontWeight: 600,
      letterSpacing: '.06em',
      color: 'var(--ar-ink)'
    }
  }, q.title)), /*#__PURE__*/React.createElement(Code, {
    grow: true
  }, q.code))))), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 40,
      paddingBottom: 40
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "Le pipeline"), /*#__PURE__*/React.createElement(SectionTitle, {
    style: {
      marginTop: 10,
      marginBottom: 28
    }
  }, "Un cycle de projet, cinq offices"), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g5",
    style: {
      '--g': '14px'
    }
  }, window.PIPELINE.map((p, i) => /*#__PURE__*/React.createElement("div", {
    key: p.n,
    className: "ulk-card",
    style: {
      position: 'relative',
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      background: 'var(--ar-surface)',
      padding: '18px 16px',
      boxShadow: 'var(--ar-shadow-soft)'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      justifyContent: 'space-between',
      alignItems: 'flex-start'
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: p.icon,
    size: 22
  }), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 16,
      color: 'var(--ar-ink-3)'
    }
  }, p.n)), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 19,
      color: 'var(--ar-ink)',
      marginTop: 12
    }
  }, p.title), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 9,
      fontWeight: 600,
      letterSpacing: '.12em',
      textTransform: 'uppercase',
      color: 'var(--ar-magenta-ink)',
      marginTop: 4
    }
  }, p.agent), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 13,
      lineHeight: 1.5,
      color: 'var(--ar-ink-3)',
      margin: '8px 0 0'
    }
  }, p.body))))), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 40,
      paddingBottom: 40
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      justifyContent: 'space-between',
      alignItems: 'flex-end',
      marginBottom: 24
    }
  }, /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement(Kicker, null, "Orchestration"), /*#__PURE__*/React.createElement(SectionTitle, {
    style: {
      marginTop: 10
    }
  }, "Bruce convoque le panth\xE9on")), /*#__PURE__*/React.createElement("a", {
    href: "use-cases.html",
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      fontWeight: 600,
      color: 'var(--ar-magenta-ink)',
      textDecoration: 'none'
    }
  }, "Les cas d'usage \u2192")), /*#__PURE__*/React.createElement(window.MysticGraph, null)), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap",
    style: {
      paddingTop: 40,
      paddingBottom: 20
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      justifyContent: 'space-between',
      alignItems: 'flex-end',
      marginBottom: 24
    }
  }, /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement(Kicker, null, "Les 9 sph\xE8res"), /*#__PURE__*/React.createElement(SectionTitle, {
    style: {
      marginTop: 10
    }
  }, "Le panth\xE9on")), /*#__PURE__*/React.createElement("a", {
    href: "pantheon.html",
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 12,
      fontWeight: 600,
      color: 'var(--ar-magenta-ink)',
      textDecoration: 'none'
    }
  }, "Tirer les cartes \u2192")), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g3",
    style: {
      '--g': '20px'
    }
  }, window.SPHERES.slice(0, 3).map(s => /*#__PURE__*/React.createElement(DS.TarotCard, {
    key: s.slug,
    number: s.no,
    name: s.name,
    role: `${s.subtitle} · ${s.agents.length} agents`,
    sphere: s.slug,
    img: RAWP(s.img),
    count: `${s.agents.length} agents`,
    as: "a",
    href: `pantheon.html?sphere=${s.slug}`
  })))));
}

/* ── PANTHÉON (index + détail sphère via ?sphere) ── */
function Pantheon() {
  const {
    Page,
    Kicker,
    SectionTitle
  } = window;
  const {
    TarotCard,
    AgentCard,
    Icon
  } = DS;
  const slug = qs('sphere');
  const sphere = slug && window.SPHERES.find(s => s.slug === slug);
  if (sphere) {
    return /*#__PURE__*/React.createElement(Page, {
      active: "pantheon.html"
    }, /*#__PURE__*/React.createElement("div", {
      className: "ulk-wrap",
      style: {
        paddingTop: 28
      }
    }, /*#__PURE__*/React.createElement("a", {
      href: "pantheon.html",
      style: {
        fontFamily: 'var(--ar-font-serif)',
        fontSize: 11,
        fontWeight: 600,
        letterSpacing: '.1em',
        textTransform: 'uppercase',
        color: 'var(--ar-ink-3)',
        textDecoration: 'none'
      }
    }, "\u2190 Les 9 sph\xE8res")), /*#__PURE__*/React.createElement("div", {
      className: "ulk-wrap"
    }, /*#__PURE__*/React.createElement("div", {
      "data-sphere": sphere.slug,
      style: {
        margin: '18px 0 0',
        position: 'relative',
        borderRadius: 8,
        overflow: 'hidden',
        border: '1px solid var(--ar-ink)',
        height: 300,
        background: 'var(--ar-ink)'
      }
    }, /*#__PURE__*/React.createElement("img", {
      src: RAWP(sphere.img),
      alt: "",
      className: "ulk-engraving",
      style: {
        position: 'absolute',
        inset: 0,
        width: '100%',
        height: '100%',
        objectFit: 'cover',
        objectPosition: 'center 25%'
      }
    }), /*#__PURE__*/React.createElement("div", {
      style: {
        position: 'absolute',
        inset: 0,
        background: 'linear-gradient(90deg, rgba(10,0,20,.95) 8%, rgba(10,0,20,.78) 42%, rgba(10,0,20,.15) 78%, rgba(10,0,20,0) 100%)'
      }
    }), /*#__PURE__*/React.createElement("div", {
      style: {
        position: 'absolute',
        inset: 9,
        border: '1px solid rgba(255,0,255,.26)',
        borderRadius: 6
      }
    }), /*#__PURE__*/React.createElement("div", {
      style: {
        position: 'relative',
        padding: 'clamp(22px,5vw,38px) clamp(20px,5vw,44px)',
        maxWidth: 560
      }
    }, /*#__PURE__*/React.createElement("div", {
      style: {
        fontFamily: 'var(--ar-font-numeral)',
        fontWeight: 500,
        fontSize: 26,
        letterSpacing: '.04em',
        color: '#F4B8EE'
      }
    }, sphere.no), /*#__PURE__*/React.createElement("h1", {
      style: {
        fontFamily: 'var(--ar-font-display)',
        fontSize: 'clamp(32px,8vw,46px)',
        color: '#F4ECFF',
        margin: '6px 0 0',
        lineHeight: 1
      }
    }, sphere.name), /*#__PURE__*/React.createElement("div", {
      style: {
        display: 'flex',
        alignItems: 'center',
        gap: 8,
        fontFamily: 'var(--ar-font-serif)',
        fontSize: 10,
        fontWeight: 600,
        letterSpacing: '.2em',
        textTransform: 'uppercase',
        color: '#F4B8EE',
        marginTop: 12
      }
    }, /*#__PURE__*/React.createElement(Icon, {
      sphere: sphere.slug,
      size: 15,
      color: "#5BE7FA"
    }), /*#__PURE__*/React.createElement("span", null, sphere.subtitle, " \xB7 ", sphere.agents.length, " agents")), /*#__PURE__*/React.createElement("p", {
      style: {
        fontFamily: 'var(--ar-font-serif)',
        fontStyle: 'italic',
        fontSize: 17,
        lineHeight: 1.55,
        color: '#D6C8EE',
        marginTop: 14,
        maxWidth: '40ch'
      }
    }, sphere.blurb)))), /*#__PURE__*/React.createElement("div", {
      className: "ulk-wrap",
      style: {
        paddingTop: 36
      }
    }, /*#__PURE__*/React.createElement(Kicker, null, "Les arcanes de la sph\xE8re"), /*#__PURE__*/React.createElement("div", {
      className: "ulk-g4",
      style: {
        '--g': '16px',
        marginTop: 18
      }
    }, sphere.agents.map(a => /*#__PURE__*/React.createElement(AgentCard, {
      key: a.name + a.n,
      number: String(a.n).padStart(2, '0'),
      name: a.name,
      sphere: sphere.slug,
      sphereLabel: `${sphere.name.replace('Les ', '')} · ${sphere.subtitle}`,
      model: a.model,
      description: a.desc,
      img: RAWP(sphere.img),
      as: "a",
      href: `agent.html?slug=${a.name.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`
    })))));
  }
  return /*#__PURE__*/React.createElement(Page, {
    active: "pantheon.html"
  }, /*#__PURE__*/React.createElement("header", {
    className: "ulk-wrap",
    style: {
      paddingTop: 56,
      paddingBottom: 8,
      textAlign: 'center'
    }
  }, /*#__PURE__*/React.createElement(Kicker, {
    style: {
      textAlign: 'center'
    }
  }, "98 arcanes \xB7 9 sph\xE8res"), /*#__PURE__*/React.createElement("h1", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 'clamp(40px,5vw,62px)',
      color: 'var(--ar-ink)',
      margin: '14px 0 0'
    }
  }, "Le Panth\xE9on"), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 18,
      color: 'var(--ar-ink-2)',
      maxWidth: '52ch',
      margin: '14px auto 0',
      lineHeight: 1.6
    }
  }, "Chaque sph\xE8re pr\xE9side \xE0 un office. Tirez une carte, convoquez la divinit\xE9, laissez-la \u0153uvrer.")), /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap ulk-g3",
    style: {
      paddingTop: 36,
      '--g': '22px'
    }
  }, window.SPHERES.map(s => /*#__PURE__*/React.createElement(TarotCard, {
    key: s.slug,
    number: s.no,
    name: s.name,
    role: `${s.subtitle} · ${s.agents.slice(0, 3).map(a => a.name).join(' · ')}`,
    sphere: s.slug,
    img: RAWP(s.img),
    count: `${s.agents.length} agents`,
    as: "a",
    href: `pantheon.html?sphere=${s.slug}`
  }))));
}

/* ── AGENTS (index, filtrable) ── */
function AgentsIndex() {
  const {
    Page,
    Kicker
  } = window;
  const {
    AgentCard,
    Icon
  } = DS;
  const [sphereF, setSphereF] = React.useState('all');
  const [modelF, setModelF] = React.useState('all');
  const agents = window.ALL_AGENTS.filter(a => (sphereF === 'all' || a.sphere === sphereF) && (modelF === 'all' || a.model === modelF));
  const chip = (active, label, on, icon, ckey) => /*#__PURE__*/React.createElement("button", {
    key: ckey,
    onClick: on,
    style: {
      display: 'inline-flex',
      alignItems: 'center',
      gap: 6,
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.04em',
      padding: '7px 13px',
      borderRadius: 3,
      cursor: 'pointer',
      border: `1px solid ${active ? 'var(--ar-magenta-ink)' : 'var(--ar-line-strong)'}`,
      background: active ? 'var(--ar-magenta-soft)' : 'var(--ar-surface)',
      color: active ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-2)'
    }
  }, icon && /*#__PURE__*/React.createElement(Icon, {
    sphere: icon,
    size: 14,
    color: active ? 'var(--ar-magenta-ink)' : 'var(--ar-aqua-ink)'
  }), label);
  return /*#__PURE__*/React.createElement(Page, {
    active: "agents.html"
  }, /*#__PURE__*/React.createElement("header", {
    className: "ulk-wrap",
    style: {
      paddingTop: 52,
      paddingBottom: 8
    }
  }, /*#__PURE__*/React.createElement(Kicker, null, "Le catalogue"), /*#__PURE__*/React.createElement("h1", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 'clamp(38px,4.6vw,56px)',
      color: 'var(--ar-ink)',
      margin: '12px 0 0'
    }
  }, "Les 98 arcanes"), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 17,
      color: 'var(--ar-ink-2)',
      maxWidth: '56ch',
      margin: '12px 0 0',
      lineHeight: 1.6
    }
  }, "Un agent par t\xE2che. Chacun est un fichier markdown avec un frontmatter \u2014 r\xF4le, mod\xE8le, outils, invocation.")), /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap",
    style: {
      paddingTop: 24
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexWrap: 'wrap',
      gap: 8,
      marginBottom: 10
    }
  }, chip(sphereF === 'all', 'Toutes les sphères', () => setSphereF('all'), null, 'all'), window.SPHERES.map(s => chip(sphereF === s.slug, s.name.replace('Les ', ''), () => setSphereF(s.slug), s.slug, s.slug))), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      gap: 8
    }
  }, chip(modelF === 'all', 'Tous modèles', () => setModelF('all'), null, 'm-all'), chip(modelF === 'opus', 'Opus', () => setModelF('opus'), null, 'm-opus'), chip(modelF === 'sonnet', 'Sonnet', () => setModelF('sonnet'), null, 'm-sonnet'), chip(modelF === 'haiku', 'Haiku', () => setModelF('haiku'), null, 'm-haiku')), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      color: 'var(--ar-ink-3)',
      margin: '16px 0 0'
    }
  }, agents.length, " arcanes"), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g4",
    style: {
      '--g': '16px',
      marginTop: 12
    }
  }, agents.map(a => /*#__PURE__*/React.createElement(AgentCard, {
    key: a.slug + a.sphere + a.n,
    number: String(a.n).padStart(2, '0'),
    name: a.name,
    sphere: a.sphere,
    sphereLabel: `${a.sphereName} · ${a.subtitle}`,
    model: a.model,
    description: a.desc,
    img: RAWP(a.sphere),
    as: "a",
    href: `agent.html?slug=${a.slug}`
  })))));
}

/* ── FICHE AGENT (?slug) ── */
function AgentDetail() {
  const {
    Page,
    Code
  } = window;
  const {
    Badge,
    Icon,
    Button
  } = DS;
  const slug = qs('slug') || 'bruce';
  const a = window.ALL_AGENTS.find(x => x.slug === slug) || window.ALL_AGENTS.find(x => x.slug === 'bruce');
  const x = window.agentExtra(a);
  const sphere = window.SPHERES.find(s => s.slug === a.sphere);
  const siblings = sphere.agents.filter(s => s.name !== a.name).slice(0, 5);
  const meta = [['Modèle', a.model.charAt(0).toUpperCase() + a.model.slice(1)], ['Effort', x.effort], ['Phase', x.phase], ['Durabilité', x.durability], ['Type', x.type]];
  return /*#__PURE__*/React.createElement(Page, {
    active: "agents.html"
  }, /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap",
    style: {
      paddingTop: 28
    }
  }, /*#__PURE__*/React.createElement("a", {
    href: "agents.html",
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.1em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)',
      textDecoration: 'none'
    }
  }, "\u2190 Les 98 arcanes")), /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap ulk-split",
    style: {
      paddingTop: 20
    }
  }, /*#__PURE__*/React.createElement("div", {
    className: "ulk-split-card",
    style: {
      position: 'sticky',
      top: 80
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      aspectRatio: 0.66,
      borderRadius: 10,
      overflow: 'hidden',
      border: '1px solid var(--ar-magenta-ink)',
      background: 'var(--ar-ink)',
      boxShadow: 'var(--ar-shadow-card)'
    }
  }, /*#__PURE__*/React.createElement("img", {
    src: RAWP(a.sphere),
    alt: "",
    className: "ulk-engraving",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%',
      objectFit: 'cover',
      objectPosition: 'center 16%'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      background: 'linear-gradient(180deg, rgba(10,0,20,.62) 0%, rgba(10,0,20,0) 24%, rgba(10,0,20,0) 46%, rgba(10,0,20,.8) 82%, rgba(10,0,20,.94) 100%)'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 7,
      border: '1px solid rgba(255,0,255,.3)',
      borderRadius: 6
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      top: 12,
      left: 0,
      right: 0,
      textAlign: 'center',
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 26,
      letterSpacing: '.04em',
      color: '#F4B8EE',
      textShadow: '0 1px 6px rgba(0,0,0,.7)'
    }
  }, String(a.n).padStart(2, '0')), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      bottom: 12,
      right: 12
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: a.sphere,
    size: 17,
    color: "#5BE7FA"
  })), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      bottom: 0,
      left: 0,
      right: 0,
      padding: '0 14px 18px',
      textAlign: 'center'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 28,
      color: '#F4ECFF'
    }
  }, a.name), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      letterSpacing: '.04em',
      color: '#C9B8E8',
      marginTop: 4
    }
  }, a.sphereName, " \xB7 ", a.subtitle))), /*#__PURE__*/React.createElement("a", {
    href: `pantheon.html?sphere=${a.sphere}`,
    style: {
      display: 'block',
      textAlign: 'center',
      marginTop: 14,
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.08em',
      color: 'var(--ar-magenta-ink)',
      textDecoration: 'none'
    }
  }, "Sph\xE8re ", sphere.no, " \xB7 ", sphere.name, " \u2192")), /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 12
    }
  }, /*#__PURE__*/React.createElement(Badge, {
    model: a.model
  }, a.model.charAt(0).toUpperCase() + a.model.slice(1)), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      fontWeight: 600,
      letterSpacing: '.14em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)'
    }
  }, "Arcane ", String(a.n).padStart(2, '0'))), /*#__PURE__*/React.createElement("h1", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 'clamp(40px,9vw,56px)',
      color: 'var(--ar-ink)',
      margin: '10px 0 0',
      lineHeight: 1
    }
  }, a.name), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontStyle: 'italic',
      fontSize: 19,
      lineHeight: 1.5,
      color: 'var(--ar-magenta-ink)',
      margin: '14px 0 0',
      maxWidth: '46ch'
    }
  }, "\xAB ", x.quote, " \xBB"), /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 22,
      color: 'var(--ar-ink)',
      margin: '32px 0 8px'
    }
  }, "Office"), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 17,
      lineHeight: 1.65,
      color: 'var(--ar-ink-2)',
      margin: 0,
      maxWidth: '62ch'
    }
  }, x.office), /*#__PURE__*/React.createElement("div", {
    className: "ulk-meta",
    style: {
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 8,
      overflow: 'hidden',
      margin: '28px 0 0',
      background: 'var(--ar-surface)'
    }
  }, meta.map(([k, v], i) => /*#__PURE__*/React.createElement("div", {
    key: k,
    style: {
      padding: '14px 16px',
      borderLeft: i ? '1px solid var(--ar-line)' : 'none'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 8.5,
      fontWeight: 600,
      letterSpacing: '.16em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)'
    }
  }, k), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 13,
      fontWeight: 600,
      color: 'var(--ar-ink)',
      marginTop: 5
    }
  }, v)))), /*#__PURE__*/React.createElement("div", {
    className: "ulk-g2",
    style: {
      '--g': '22px',
      marginTop: 28
    }
  }, /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 22,
      color: 'var(--ar-ink)',
      margin: '0 0 12px'
    }
  }, "Outils"), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexWrap: 'wrap',
      gap: 7
    }
  }, x.tools.map(t => /*#__PURE__*/React.createElement("span", {
    key: t,
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 12,
      padding: '5px 10px',
      borderRadius: 3,
      background: 'var(--ar-surface-2)',
      color: 'var(--ar-ink-2)',
      border: '1px solid var(--ar-line)'
    }
  }, t)))), /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 22,
      color: 'var(--ar-ink)',
      margin: '0 0 12px'
    }
  }, "Invocation"), /*#__PURE__*/React.createElement(Code, {
    label: "Claude Code"
  }, x.invocation.split(' · ').join('\n')))), /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 22,
      color: 'var(--ar-ink)',
      margin: '32px 0 12px'
    }
  }, "Passe la main \xE0"), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexWrap: 'wrap',
      gap: 8
    }
  }, x.handoffs.map(h => {
    const ha = window.ALL_AGENTS.find(y => y.slug === h);
    return /*#__PURE__*/React.createElement("a", {
      key: h,
      href: `agent.html?slug=${h}`,
      style: {
        display: 'inline-flex',
        alignItems: 'center',
        gap: 7,
        fontFamily: 'var(--ar-font-serif)',
        fontSize: 12,
        fontWeight: 600,
        padding: '7px 13px',
        borderRadius: 3,
        border: '1px solid var(--ar-line-strong)',
        background: 'var(--ar-surface)',
        color: 'var(--ar-ink-2)',
        textDecoration: 'none'
      }
    }, ha && /*#__PURE__*/React.createElement(Icon, {
      sphere: ha.sphere,
      size: 13
    }), h);
  })), /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 22,
      color: 'var(--ar-ink)',
      margin: '36px 0 12px'
    }
  }, "M\xEAme sph\xE8re"), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexWrap: 'wrap',
      gap: 8
    }
  }, siblings.map(s => /*#__PURE__*/React.createElement("a", {
    key: s.name,
    href: `agent.html?slug=${s.name.toLowerCase().replace(/[^a-z0-9]+/g, '-')}`,
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 12,
      fontWeight: 500,
      padding: '7px 13px',
      borderRadius: 3,
      border: '1px solid var(--ar-line)',
      background: 'var(--ar-surface)',
      color: 'var(--ar-ink-2)',
      textDecoration: 'none'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      color: 'var(--ar-magenta-ink)',
      fontFamily: 'var(--ar-font-numeral)'
    }
  }, String(s.n).padStart(2, '0')), " ", s.name))))));
}
Object.assign(window, {
  Accueil,
  Pantheon,
  AgentsIndex,
  AgentDetail
});
})(); } catch (e) { __ds_ns.__errors.push({ path: "ui_kits/site/pages-core.jsx", error: String((e && e.message) || e) }); }

// ui_kits/site/pages-tirage.jsx
try { (() => {
/* ulk · Arcana — page Tirage : deck d'agents façon Hearthstone/Tinder + workflows. */
const DSt = window.UlkArcanaDesignSystem_d796c7;
const RAWt = img => `../../assets/illustrations/raw/${img}.${img === 'gardiens' ? 'png' : 'jpg'}`;
const WORKFLOWS = [{
  title: 'Nouveau projet',
  chain: ['godspeed', 'shuri', 'task-runner', '2b3'],
  body: 'Du brief au premier commit : diagnostic, spec, build, checkpoint.'
}, {
  title: 'Audit complet',
  chain: ['sargeras', 'ed209', 'killbill'],
  body: 'Code, sécurité et coût audités en parallèle, rapport consolidé.'
}, {
  title: 'Web → Mobile natif',
  chain: ['happy', 'steve', 'fluke'],
  body: "Happy conçoit l'API, Steve et Fluke génèrent les starters iOS & Android."
}, {
  title: 'Session quotidienne',
  chain: ['godspeed', 'bruce', '2b3'],
  body: 'Reprendre le contexte, avancer la tâche, clôturer proprement.'
}];

/* ── Grande carte Hearthstone — tilt holographique (desktop) + swipe Tinder (mobile) ── */
function HearthCard({
  a,
  swipe,
  onSwipe,
  w
}) {
  const {
    Badge,
    Icon
  } = DSt;
  const [t, setT] = React.useState({
    rx: 0,
    ry: 0,
    mx: 50,
    my: 50,
    on: false
  });
  const [drag, setDrag] = React.useState({
    x: 0,
    active: false,
    fly: 0
  });
  const start = React.useRef(null);
  const fired = React.useRef(false);
  const fire = dir => {
    if (!fired.current) {
      fired.current = true;
      if (onSwipe) onSwipe(dir);
    }
  };
  const move = e => {
    if (swipe) return;
    const r = e.currentTarget.getBoundingClientRect();
    const px = (e.clientX - r.left) / r.width,
      py = (e.clientY - r.top) / r.height;
    setT({
      rx: -(py - 0.5) * 13,
      ry: (px - 0.5) * 15,
      mx: px * 100,
      my: py * 100,
      on: true
    });
  };
  const leave = () => {
    if (!swipe) setT({
      rx: 0,
      ry: 0,
      mx: 50,
      my: 50,
      on: false
    });
  };
  /* ── gestes tactiles ── */
  const down = e => {
    if (!swipe || drag.fly) return;
    start.current = e.clientX;
    setDrag(d => ({
      ...d,
      active: true
    }));
    try {
      e.currentTarget.setPointerCapture(e.pointerId);
    } catch (_) {}
  };
  const drg = e => {
    if (swipe && start.current != null) setDrag(d => ({
      ...d,
      x: e.clientX - start.current
    }));
  };
  const up = e => {
    if (!swipe || start.current == null) return;
    const dx = e.clientX - start.current;
    start.current = null;
    const TH = 78;
    const dir = dx > TH ? 1 : dx < -TH ? -1 : 0;
    setDrag({
      x: 0,
      active: false,
      fly: dir
    });
    if (dir) setTimeout(() => fire(dir), 430); // repli : onTransitionEnd peut ne pas se déclencher
  };
  const ended = e => {
    if (drag.fly && e.propertyName === 'transform') fire(drag.fly);
  };
  const x = window.agentExtra(a);
  let transform, transition;
  if (swipe) {
    if (drag.fly) {
      transform = `translateX(${drag.fly * 130}vw) rotate(${drag.fly * 20}deg)`;
      transition = 'transform .4s cubic-bezier(.4,0,.7,1), opacity .4s';
    } else {
      transform = `translateX(${drag.x}px) rotate(${drag.x * 0.045}deg)`;
      transition = drag.active ? 'transform .05s linear' : 'transform .35s cubic-bezier(.2,.8,.2,1)';
    }
  } else {
    transform = `rotateX(${t.rx}deg) rotateY(${t.ry}deg) scale(${t.on ? 1.02 : 1})`;
    transition = t.on ? 'none' : 'transform .4s cubic-bezier(.2,0,.2,1)';
  }
  const fwd = swipe ? Math.max(0, Math.min(1, drag.x / 78)) : 0;
  const bwd = swipe ? Math.max(0, Math.min(1, -drag.x / 78)) : 0;
  const stamp = (op, side, color, label) => /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      top: 30,
      [side]: 22,
      zIndex: 9,
      pointerEvents: 'none',
      opacity: op,
      transform: `rotate(${side === 'left' ? -14 : 14}deg) scale(${0.7 + op * 0.3})`,
      transition: drag.active ? 'none' : 'opacity .2s',
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace',
      fontSize: 17,
      fontWeight: 700,
      letterSpacing: '.14em',
      color,
      border: `3px solid ${color}`,
      borderRadius: 7,
      padding: '5px 12px',
      background: 'rgba(8,0,18,.45)',
      textShadow: `0 0 12px ${color}`
    }
  }, label);
  return /*#__PURE__*/React.createElement("div", {
    style: {
      perspective: 1100,
      animation: swipe ? 'ulkDeal .34s cubic-bezier(.2,.8,.2,1) both' : 'none'
    }
  }, /*#__PURE__*/React.createElement("div", {
    onMouseMove: move,
    onMouseLeave: leave,
    onPointerDown: down,
    onPointerMove: drg,
    onPointerUp: up,
    onPointerCancel: up,
    onTransitionEnd: ended,
    style: {
      position: 'relative',
      width: w || 'min(330px, 86vw)',
      aspectRatio: 0.69,
      borderRadius: 16,
      overflow: 'hidden',
      border: '1px solid var(--ar-magenta-ink)',
      background: 'var(--ar-ink)',
      transform,
      transition,
      opacity: swipe && drag.fly ? 0.12 : 1,
      touchAction: swipe ? 'pan-y' : 'auto',
      cursor: swipe ? drag.active ? 'grabbing' : 'grab' : 'default',
      boxShadow: `0 30px 60px rgba(13,0,25,.5), 0 0 ${t.on ? 44 : 26}px rgba(255,0,255,${t.on ? 0.5 : 0.28})`,
      transformStyle: 'preserve-3d'
    }
  }, swipe && stamp(fwd, 'left', 'var(--ar-magenta)', 'SUIVANT ›'), swipe && stamp(bwd, 'right', '#5BE7FA', '‹ RETOUR'), /*#__PURE__*/React.createElement("img", {
    src: RAWt(a.sphere),
    alt: "",
    draggable: "false",
    className: "ulk-engraving",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%',
      objectFit: 'cover',
      objectPosition: 'center 14%',
      pointerEvents: 'none'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      background: 'linear-gradient(180deg, rgba(10,0,20,.5) 0%, rgba(10,0,20,0) 26%, rgba(10,0,20,0) 44%, rgba(10,0,20,.82) 74%, rgba(10,0,20,.96) 100%)'
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 9,
      border: '1.5px solid rgba(255,0,255,.4)',
      borderRadius: 10,
      pointerEvents: 'none',
      zIndex: 4
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 13,
      border: '1px solid rgba(0,229,255,.18)',
      borderRadius: 8,
      pointerEvents: 'none',
      zIndex: 4
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      inset: 0,
      zIndex: 6,
      pointerEvents: 'none',
      mixBlendMode: 'screen',
      opacity: t.on ? 1 : 0,
      transition: 'opacity .25s',
      background: `radial-gradient(circle at ${t.mx}% ${t.my}%, rgba(255,255,255,.4), rgba(255,0,255,.16) 28%, transparent 52%), linear-gradient(${t.ry * 4 + 110}deg, transparent 38%, rgba(0,229,255,.18) 48%, rgba(255,0,255,.2) 53%, transparent 62%)`
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      top: 16,
      left: 18,
      right: 18,
      display: 'flex',
      justifyContent: 'space-between',
      alignItems: 'flex-start',
      zIndex: 7
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 30,
      color: '#F4B8EE',
      textShadow: '0 1px 8px rgba(0,0,0,.8)'
    }
  }, String(a.n).padStart(2, '0')), /*#__PURE__*/React.createElement(Badge, {
    model: a.model,
    onDark: true
  }, a.model.charAt(0).toUpperCase() + a.model.slice(1))), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      bottom: 0,
      left: 0,
      right: 0,
      padding: '0 22px 24px',
      zIndex: 7,
      textAlign: 'center'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'inline-flex',
      alignItems: 'center',
      gap: 7,
      marginBottom: 6
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: a.sphere,
    size: 16,
    color: "#5BE7FA"
  }), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.12em',
      textTransform: 'uppercase',
      color: '#F4B8EE'
    }
  }, a.sphereName)), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 38,
      color: '#F4ECFF',
      lineHeight: 1,
      textShadow: '0 2px 10px rgba(0,0,0,.6)'
    }
  }, a.name), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontStyle: 'italic',
      fontSize: 14,
      lineHeight: 1.45,
      color: '#D6C8EE',
      margin: '10px 0 0'
    }
  }, "\xAB ", x.quote, " \xBB"))));
}
function TiragePage() {
  const {
    Page,
    Kicker,
    Button
  } = window;
  const {
    Icon
  } = DSt;
  const [sphereF, setSphereF] = React.useState('all');
  const list = window.ALL_AGENTS.filter(a => sphereF === 'all' || a.sphere === sphereF);
  const [i, setI] = React.useState(0);
  const [invoked, setInvoked] = React.useState(false);
  const [isMobile, setIsMobile] = React.useState(() => typeof window !== 'undefined' && window.matchMedia('(max-width: 680px)').matches);
  React.useEffect(() => {
    const mq = window.matchMedia('(max-width: 680px)');
    const h = () => setIsMobile(mq.matches);
    mq.addEventListener('change', h);
    return () => mq.removeEventListener('change', h);
  }, []);
  const idx = (i % list.length + list.length) % list.length;
  const a = list[idx];
  const cardW = isMobile ? 'min(360px, 90vw)' : 'min(330px, 86vw)';
  const go = d => {
    setInvoked(false);
    setI(v => v + d);
  };
  React.useEffect(() => {
    setI(0);
  }, [sphereF]);
  React.useEffect(() => {
    const h = e => {
      if (e.key === 'ArrowRight') go(1);
      if (e.key === 'ArrowLeft') go(-1);
    };
    window.addEventListener('keydown', h);
    return () => window.removeEventListener('keydown', h);
  }, [list.length]);
  const chip = (active, label, on, icon, k) => /*#__PURE__*/React.createElement("button", {
    key: k,
    onClick: on,
    style: {
      flexShrink: 0,
      display: 'inline-flex',
      alignItems: 'center',
      gap: 6,
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 14,
      fontWeight: 600,
      padding: '6px 13px',
      borderRadius: 3,
      cursor: 'pointer',
      border: `1px solid ${active ? 'var(--ar-magenta-ink)' : 'var(--ar-line-strong)'}`,
      background: active ? 'var(--ar-magenta-soft)' : 'var(--ar-surface)',
      color: active ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-2)'
    }
  }, icon && /*#__PURE__*/React.createElement(Icon, {
    sphere: icon,
    size: 14,
    color: active ? 'var(--ar-magenta-ink)' : 'var(--ar-aqua-ink)'
  }), label);
  const ctrl = (label, on, primary) => /*#__PURE__*/React.createElement("button", {
    onClick: on,
    style: {
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace',
      fontSize: 13,
      fontWeight: 600,
      letterSpacing: '.08em',
      width: 54,
      height: 54,
      borderRadius: '50%',
      cursor: 'pointer',
      border: `1px solid ${primary ? 'var(--ar-magenta-ink)' : 'var(--ar-line-strong)'}`,
      background: primary ? 'var(--ar-ink)' : 'var(--ar-surface)',
      color: primary ? '#F4ECFF' : 'var(--ar-ink-2)',
      boxShadow: primary ? '0 0 18px rgba(255,0,255,.3)' : 'none'
    }
  }, label);

  /* boutons d'action ronds — mode Tinder mobile */
  const action = (node, label, on, size, primary) => /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexDirection: 'column',
      alignItems: 'center',
      gap: 7
    }
  }, /*#__PURE__*/React.createElement("button", {
    onClick: on,
    style: {
      display: 'grid',
      placeItems: 'center',
      width: size,
      height: size,
      borderRadius: '50%',
      cursor: 'pointer',
      border: `1px solid ${primary ? 'var(--ar-magenta-ink)' : 'var(--ar-line-strong)'}`,
      background: primary ? 'var(--ar-ink)' : 'var(--ar-surface)',
      color: primary ? '#F4ECFF' : 'var(--ar-ink-2)',
      boxShadow: primary ? '0 0 24px rgba(255,0,255,.4)' : 'var(--ar-shadow-soft)',
      fontFamily: 'ui-monospace, monospace',
      fontSize: Math.round(size * 0.42),
      fontWeight: 600,
      lineHeight: 1
    }
  }, node), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      fontWeight: 600,
      letterSpacing: '.12em',
      textTransform: 'uppercase',
      color: primary ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-3)'
    }
  }, label));
  return /*#__PURE__*/React.createElement(Page, {
    active: "tirage.html"
  }, /*#__PURE__*/React.createElement("header", {
    className: "ulk-wrap ulk-tirage-head",
    style: {
      textAlign: 'center'
    }
  }, /*#__PURE__*/React.createElement(Kicker, {
    style: {
      textAlign: 'center'
    }
  }, "Le tirage"), /*#__PURE__*/React.createElement("h1", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: isMobile ? 27 : 'clamp(38px,4.6vw,58px)',
      color: 'var(--ar-ink)',
      margin: isMobile ? '6px 0 0' : '12px 0 0'
    }
  }, isMobile ? 'Tirez une carte' : 'Feuilletez le panthéon'), !isMobile && /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 17,
      color: 'var(--ar-ink-2)',
      maxWidth: '52ch',
      margin: '12px auto 0',
      lineHeight: 1.6
    }
  }, "98 arcanes, une \xE0 la fois. Inclinez la carte, parcourez les sph\xE8res, invoquez l'agent.")), /*#__PURE__*/React.createElement("div", {
    className: isMobile ? 'ulk-chips-scroll' : 'ulk-wrap',
    style: isMobile ? {
      padding: '14px 16px 2px',
      display: 'flex',
      flexWrap: 'nowrap',
      gap: 8,
      overflowX: 'auto',
      WebkitOverflowScrolling: 'touch'
    } : {
      padding: '20px 16px 0',
      display: 'flex',
      flexWrap: 'wrap',
      gap: 8,
      justifyContent: 'center'
    }
  }, chip(sphereF === 'all', 'Toutes', () => setSphereF('all'), null, 'all'), window.SPHERES.map(s => chip(sphereF === s.slug, s.name.replace('Les ', ''), () => setSphereF(s.slug), s.slug, s.slug))), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      display: 'grid',
      placeItems: 'center',
      padding: isMobile ? '18px 0 4px' : '36px 0 8px',
      minHeight: isMobile ? 'min(74vh, 560px)' : 540
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      width: cardW,
      aspectRatio: 0.69,
      borderRadius: 16,
      background: 'var(--ar-surface-2)',
      border: '1px solid var(--ar-line)',
      transform: 'translateY(14px) rotate(-5deg) scale(.93)',
      opacity: .5
    }
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'absolute',
      width: cardW,
      aspectRatio: 0.69,
      borderRadius: 16,
      background: 'var(--ar-surface)',
      border: '1px solid var(--ar-line-strong)',
      transform: 'translateY(8px) rotate(4deg) scale(.96)',
      opacity: .7
    }
  }), /*#__PURE__*/React.createElement(HearthCard, {
    key: a.slug + idx,
    a: a,
    swipe: isMobile,
    w: cardW,
    onSwipe: dir => go(dir)
  })), isMobile && /*#__PURE__*/React.createElement("div", {
    style: {
      textAlign: 'center',
      padding: '4px 16px 0',
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace',
      fontSize: 11,
      letterSpacing: '.12em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)'
    }
  }, "\u2039 Glissez la carte \u2192 \xA0\xB7\xA0 touchez Invoquer"), isMobile ? /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexDirection: 'column',
      alignItems: 'center',
      gap: 10,
      padding: '6px 16px 0'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 19,
      color: 'var(--ar-magenta-ink)'
    }
  }, idx + 1, " / ", list.length), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'flex-end',
      gap: 20
    }
  }, action('‹', 'Retour', () => go(-1), 56), action(/*#__PURE__*/React.createElement(Icon, {
    name: "interface-essential-crown",
    size: 28,
    color: "#F4ECFF"
  }), 'Invoquer', () => setInvoked(true), 72, true), action('›', 'Suivant', () => go(1), 56))) : /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap",
    style: {
      padding: '8px 32px 0',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center',
      gap: 22
    }
  }, ctrl('←', () => go(-1)), /*#__PURE__*/React.createElement("div", {
    style: {
      textAlign: 'center',
      minWidth: 120
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 22,
      color: 'var(--ar-magenta-ink)'
    }
  }, idx + 1, " / ", list.length), /*#__PURE__*/React.createElement(Button, {
    as: "button",
    onClick: () => setInvoked(true),
    size: "sm",
    style: {
      marginTop: 8
    }
  }, "Invoquer")), ctrl('→', () => go(1), true)), /*#__PURE__*/React.createElement("section", {
    className: "ulk-wrap ulk-tirage-sec"
  }, /*#__PURE__*/React.createElement(Kicker, null, "Les workflows"), /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 36,
      color: 'var(--ar-ink)',
      margin: '10px 0 24px'
    }
  }, "Encha\xEEnements possibles"), /*#__PURE__*/React.createElement("div", {
    className: "ulk-wf-grid"
  }, WORKFLOWS.map(w => /*#__PURE__*/React.createElement("div", {
    key: w.title,
    className: "ulk-card",
    style: {
      border: '1px solid var(--ar-line-strong)',
      borderRadius: 10,
      background: 'var(--ar-surface)',
      padding: '22px 24px',
      boxShadow: 'var(--ar-shadow-soft)'
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 24,
      color: 'var(--ar-ink)'
    }
  }, w.title), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      lineHeight: 1.5,
      color: 'var(--ar-ink-2)',
      margin: '6px 0 16px'
    }
  }, w.body), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 4,
      flexWrap: 'wrap'
    }
  }, w.chain.map((id, k) => {
    const ag = window.ALL_AGENTS.find(y => y.slug === id);
    return /*#__PURE__*/React.createElement(React.Fragment, {
      key: id
    }, k > 0 && /*#__PURE__*/React.createElement("span", {
      style: {
        color: 'var(--ar-magenta-ink)',
        fontFamily: 'ui-monospace, monospace',
        fontSize: 13
      }
    }, "\u2192"), /*#__PURE__*/React.createElement("a", {
      href: `agent.html?slug=${id}`,
      style: {
        display: 'inline-flex',
        alignItems: 'center',
        gap: 6,
        textDecoration: 'none',
        padding: '6px 11px',
        borderRadius: 3,
        border: '1px solid var(--ar-line)',
        background: 'var(--ar-surface-2)'
      }
    }, ag && /*#__PURE__*/React.createElement(Icon, {
      sphere: ag.sphere,
      size: 14
    }), /*#__PURE__*/React.createElement("span", {
      style: {
        fontFamily: 'var(--ar-font-serif)',
        fontSize: 13,
        fontWeight: 600,
        color: 'var(--ar-ink)'
      }
    }, ag ? ag.name : id)));
  })))))), invoked && /*#__PURE__*/React.createElement(InvokePanel, {
    a: a,
    onClose: () => setInvoked(false)
  }));
}

/* ── Rituel d'invocation (overlay magique, reste sur la page) ── */
function InvokePanel({
  a,
  onClose
}) {
  const {
    Code
  } = window;
  const {
    Badge,
    Icon
  } = DSt;
  const x = window.agentExtra(a);
  React.useEffect(() => {
    const h = e => {
      if (e.key === 'Escape') onClose();
    };
    window.addEventListener('keydown', h);
    return () => window.removeEventListener('keydown', h);
  }, []);
  const corner = pos => /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      width: 14,
      height: 14,
      borderColor: 'var(--ar-magenta)',
      borderStyle: 'solid',
      zIndex: 3,
      ...pos
    }
  });
  return /*#__PURE__*/React.createElement("div", {
    className: "ulk-invoke-bd",
    onClick: onClose,
    style: {
      position: 'fixed',
      inset: 0,
      zIndex: 100,
      display: 'grid',
      placeItems: 'center',
      padding: 24,
      background: 'rgba(8,0,18,.74)',
      backdropFilter: 'blur(8px)',
      WebkitBackdropFilter: 'blur(8px)'
    }
  }, /*#__PURE__*/React.createElement("span", {
    className: "ulk-burst",
    style: {
      position: 'absolute',
      top: '50%',
      left: '50%',
      width: 420,
      height: 420,
      borderRadius: '50%',
      pointerEvents: 'none',
      background: 'radial-gradient(circle, rgba(255,0,255,.5), rgba(0,229,255,.22) 40%, transparent 66%)'
    }
  }), /*#__PURE__*/React.createElement("div", {
    className: "ulk-invoke-panel",
    onClick: e => e.stopPropagation(),
    style: {
      position: 'relative',
      width: 'min(560px, 94vw)',
      maxHeight: '88vh',
      overflowY: 'auto',
      background: 'radial-gradient(130% 90% at 50% 0%, #25004A 0%, #15002A 55%, #0D0019 100%)',
      border: '1px solid var(--ar-magenta)',
      borderRadius: 14,
      padding: '30px 32px'
    }
  }, corner({
    top: 9,
    left: 9,
    borderWidth: '2px 0 0 2px'
  }), corner({
    top: 9,
    right: 9,
    borderWidth: '2px 2px 0 0'
  }), corner({
    bottom: 9,
    left: 9,
    borderWidth: '0 0 2px 2px'
  }), corner({
    bottom: 9,
    right: 9,
    borderWidth: '0 2px 2px 0'
  }), /*#__PURE__*/React.createElement("button", {
    onClick: onClose,
    "aria-label": "Fermer",
    style: {
      position: 'absolute',
      top: 14,
      right: 16,
      zIndex: 4,
      background: 'none',
      border: 'none',
      cursor: 'pointer',
      fontFamily: 'ui-monospace, monospace',
      fontSize: 18,
      color: '#C9B8E8'
    }
  }, "\u2715"), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 12
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      display: 'grid',
      placeItems: 'center',
      width: 52,
      height: 52,
      borderRadius: '50%',
      background: 'radial-gradient(circle at 50% 32%, #2A0050, #140026)',
      border: '1px solid var(--ar-magenta)',
      boxShadow: '0 0 22px rgba(255,0,255,.45)'
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: a.sphere,
    size: 26,
    color: "#7DF0FF"
  })), /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 9
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-numeral)',
      fontWeight: 500,
      fontSize: 18,
      color: '#F4B8EE'
    }
  }, String(a.n).padStart(2, '0')), /*#__PURE__*/React.createElement(Badge, {
    model: a.model,
    onDark: true
  }, a.model.charAt(0).toUpperCase() + a.model.slice(1))), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-ui)',
      fontSize: 9,
      fontWeight: 600,
      letterSpacing: '.16em',
      textTransform: 'uppercase',
      color: '#5BE7FA',
      marginTop: 4
    }
  }, a.sphereName, " \xB7 ", a.subtitle))), /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 48,
      color: '#F4ECFF',
      margin: '14px 0 0',
      lineHeight: 1
    }
  }, a.name), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontStyle: 'italic',
      fontSize: 17,
      lineHeight: 1.45,
      color: '#E8B8E0',
      margin: '12px 0 0'
    }
  }, "\xAB ", x.quote, " \xBB"), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15.5,
      lineHeight: 1.6,
      color: '#C9B8E8',
      margin: '16px 0 0'
    }
  }, x.office), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexWrap: 'wrap',
      gap: 7,
      margin: '18px 0 0'
    }
  }, x.tools.map(t => /*#__PURE__*/React.createElement("span", {
    key: t,
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 11.5,
      padding: '4px 9px',
      borderRadius: 3,
      background: 'rgba(255,0,255,.1)',
      color: '#F4B8EE',
      border: '1px solid rgba(255,0,255,.25)'
    }
  }, t))), /*#__PURE__*/React.createElement("div", {
    style: {
      margin: '18px 0 0'
    }
  }, /*#__PURE__*/React.createElement(Code, {
    label: "invocation"
  }, x.invocation.split(' · ').join('\n'))), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      gap: 10,
      margin: '20px 0 0',
      alignItems: 'center',
      flexWrap: 'wrap'
    }
  }, /*#__PURE__*/React.createElement("a", {
    href: `agent.html?slug=${a.slug}`,
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      fontWeight: 600,
      color: '#F4B8EE',
      textDecoration: 'none'
    }
  }, "Fiche compl\xE8te \u2192"), /*#__PURE__*/React.createElement("span", {
    style: {
      flex: 1
    }
  }), /*#__PURE__*/React.createElement("button", {
    onClick: onClose,
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.1em',
      textTransform: 'uppercase',
      padding: '9px 16px',
      borderRadius: 3,
      cursor: 'pointer',
      background: 'transparent',
      border: '1px solid rgba(255,255,255,.2)',
      color: '#C9B8E8'
    }
  }, "Cong\xE9dier"))));
}
Object.assign(window, {
  TiragePage
});
})(); } catch (e) { __ds_ns.__errors.push({ path: "ui_kits/site/pages-tirage.jsx", error: String((e && e.message) || e) }); }

// ui_kits/site/site.jsx
try { (() => {
/* ulk · Arcana — coquille partagée du site (nav, footer, dark toggle, helpers).
   Chargé sur chaque page. Injecte aussi le CSS de base du site. */
(function injectBase() {
  const prev = document.getElementById('ulk-site-base');
  if (prev) prev.remove();
  const s = document.createElement('style');
  s.id = 'ulk-site-base';
  s.textContent = `
    * { box-sizing: border-box; }
    html, body { margin: 0; padding: 0; }
    body {
      font-family: var(--ar-font-serif);
      background: var(--ar-page-bg); background-color: var(--ar-paper);
      color: var(--ar-ink); min-height: 100vh;
      border-top: 5px solid var(--ar-magenta-ink);
      transition: background-color .3s, color .3s;
    }
    html.dark body { border-top-color: var(--ar-magenta); }
    a { color: inherit; }
    .ulk-wrap { max-width: 1200px; margin: 0 auto; padding: 0 32px; }
    .ulk-prose p { font-family: var(--ar-font-serif); font-size: 17px; line-height: 1.65; color: var(--ar-ink-2); }
    .ulk-prose h2 { font-family: var(--ar-font-display); font-size: 30px; color: var(--ar-ink); margin: 40px 0 14px; }
    .ulk-prose h3 { font-family: var(--ar-font-display); font-size: 22px; color: var(--ar-ink); margin: 28px 0 10px; }
    .ulk-prose ul { font-family: var(--ar-font-serif); font-size: 17px; line-height: 1.7; color: var(--ar-ink-2); padding-left: 22px; }
    .ulk-prose li { margin: 4px 0; }
    .ulk-prose strong { color: var(--ar-ink); font-weight: 600; }
    .ulk-prose code { font-family: ui-monospace, 'SF Mono', Menlo, monospace; font-size: 13px; background: var(--ar-surface-2); padding: 2px 6px; border-radius: 3px; color: var(--ar-magenta-ink); }
    .ulk-card { position: relative; transition: transform .25s cubic-bezier(.2,0,.2,1), box-shadow .25s, border-color .25s; }
    .ulk-card::after { content:''; position:absolute; inset:0; border-radius:inherit; pointer-events:none; z-index:6; mix-blend-mode:screen; background:linear-gradient(118deg, transparent 34%, rgba(255,255,255,.10) 46%, rgba(255,0,255,.18) 50%, rgba(0,229,255,.13) 56%, transparent 68%); background-size:250% 250%; background-position:0% 0%; opacity:0; transition:background-position .7s ease, opacity .3s ease; }
    .ulk-card:hover { transform: translateY(-6px); box-shadow: var(--ar-shadow-hover); border-color: var(--ar-magenta-ink); }
    .ulk-card:hover::after { background-position:100% 100%; opacity:1; }
    /* Gravures CC0 — duotone améthyste léger (scan brut, teinté vers l'encre violette du DS) */
    .ulk-engraving { filter: var(--ar-engraving-filter); }
    @keyframes ulkInvoke { 0%{ transform:scale(.9); opacity:0 } 60%{ opacity:1 } 100%{ transform:scale(1); opacity:1 } }
    @keyframes ulkGlow { 0%{ box-shadow:0 0 0 rgba(255,0,255,0) } 45%{ box-shadow:0 0 64px rgba(255,0,255,.6) } 100%{ box-shadow:0 0 32px rgba(255,0,255,.32) } }
    @keyframes ulkBurst { 0%{ transform:translate(-50%,-50%) scale(.3); opacity:.85 } 100%{ transform:translate(-50%,-50%) scale(2.6); opacity:0 } }
    @keyframes ulkFade { from{ opacity:0 } to{ opacity:1 } }
    @keyframes ulkDeal { from{ transform:translateY(12px) scale(.93); opacity:0 } to{ transform:none; opacity:1 } }
    .ulk-invoke-bd { animation: ulkFade .3s ease both; }
    .ulk-invoke-panel { animation: ulkInvoke .45s cubic-bezier(.2,.8,.2,1) both, ulkGlow 1.3s ease-out both; }
    .ulk-burst { animation: ulkBurst .85s ease-out forwards; }

    /* ── Responsive ── */
    .ulk-nav-links { display: flex; align-items: center; gap: 26px; }
    .ulk-nav-burger { display: none; align-items: center; justify-content: center; gap: 5px; flex-direction: column;
      width: 44px; height: 44px; border-radius: 5px; border: 1px solid var(--ar-line-strong); background: var(--ar-surface); cursor: pointer; }
    .ulk-nav-burger span { display: block; width: 19px; height: 1.5px; background: var(--ar-ink); transition: transform .25s, opacity .2s; }
    .ulk-nav-burger.open span:nth-child(1) { transform: translateY(6.5px) rotate(45deg); }
    .ulk-nav-burger.open span:nth-child(2) { opacity: 0; }
    .ulk-nav-burger.open span:nth-child(3) { transform: translateY(-6.5px) rotate(-45deg); }
    .ulk-nav-drawer { display: none; }
    .ulk-footer-grid { display: grid; grid-template-columns: 1.4fr 1fr 1fr 1fr; gap: 40px; }
    .ulk-footer-bottom { display: flex; justify-content: space-between; gap: 12px; }
    .ulk-wf-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 24px; }
    .ulk-tirage-head { padding: 48px 32px 6px; }
    .ulk-tirage-sec { padding: 64px 32px 0; }

    /* grilles utilitaires — colonnes en classe (les media queries priment) ; gouttière via --g */
    .ulk-g2 { display: grid; grid-template-columns: repeat(2, 1fr); gap: var(--g, 20px); }
    .ulk-g3 { display: grid; grid-template-columns: repeat(3, 1fr); gap: var(--g, 20px); }
    .ulk-g4 { display: grid; grid-template-columns: repeat(4, 1fr); gap: var(--g, 16px); }
    .ulk-g5 { display: grid; grid-template-columns: repeat(5, 1fr); gap: var(--g, 14px); }
    .ulk-hero { display: grid; grid-template-columns: 1.1fr 1fr; gap: 48px; align-items: center; }
    .ulk-split { display: grid; grid-template-columns: 300px 1fr; gap: 40px; align-items: start; }
    .ulk-meta { display: grid; grid-template-columns: repeat(5, 1fr); }
    .ulk-kv { display: grid; grid-template-columns: var(--kv, 300px) 1fr; gap: 16px; }
    .ulk-kv3 { display: grid; grid-template-columns: 1fr 1fr 1.4fr; gap: 16px; }
    .ulk-chips-scroll { scrollbar-width: none; -ms-overflow-style: none; }
    .ulk-chips-scroll::-webkit-scrollbar { display: none; }

    @media (max-width: 1024px) {
      .ulk-wrap { padding: 0 22px; }
      .ulk-nav-links { display: none; }
      .ulk-nav-burger { display: inline-flex; }
      .ulk-footer-grid { grid-template-columns: 1fr 1fr; gap: 30px 32px; }
      .ulk-footer-brand { grid-column: 1 / -1; }
      .ulk-g5 { grid-template-columns: repeat(3, 1fr); }
      .ulk-hero { grid-template-columns: 1fr; gap: 30px; }
      .ulk-split { grid-template-columns: 260px 1fr; gap: 28px; }
    }
    @media (max-width: 860px) {
      .ulk-g3 { grid-template-columns: repeat(2, 1fr); }
      .ulk-g4 { grid-template-columns: repeat(2, 1fr); }
      .ulk-split { grid-template-columns: 1fr; gap: 24px; }
      .ulk-split-card { position: static !important; max-width: 340px; }
    }
    @media (max-width: 680px) {
      .ulk-wrap { padding: 0 16px; }
      .ulk-wf-grid { grid-template-columns: 1fr; gap: 18px; }
      .ulk-tirage-head { padding: 20px 16px 2px; }
      .ulk-tirage-sec { padding: 48px 16px 0; }
      .ulk-footer-bottom { flex-direction: column; align-items: flex-start; gap: 6px; }
      .ulk-g2 { grid-template-columns: 1fr; }
      .ulk-g5 { grid-template-columns: repeat(2, 1fr); }
      .ulk-meta { grid-template-columns: repeat(2, 1fr); }
      .ulk-kv { grid-template-columns: 1fr; gap: 3px; }
      .ulk-kv3 { grid-template-columns: 1fr; gap: 2px; }
      .ulk-graph-box { height: 380px !important; }
      .ulk-graph-panel { flex-wrap: wrap; gap: 12px !important; }
      .ulk-graph-name { min-width: 0 !important; }
      .ulk-graph-hint { display: none !important; }
    }
    @media (max-width: 480px) {
      .ulk-g3 { grid-template-columns: 1fr; }
      .ulk-g4 { grid-template-columns: 1fr; }
      .ulk-g5 { grid-template-columns: 1fr; }
      .ulk-meta { grid-template-columns: 1fr; }
    }
  `;
  document.head.appendChild(s);
})();

/* Thème — applique le mode sauvegardé immédiatement */
(function initTheme() {
  try {
    const saved = localStorage.getItem('ulk-theme');
    if (saved === 'dark') document.documentElement.classList.add('dark');
  } catch (e) {}
})();
const {
  Button,
  LogoMark,
  Icon
} = window.UlkArcanaDesignSystem_d796c7;
const NAV = [{
  label: 'Panthéon',
  href: 'pantheon.html',
  icon: 'coding-apps-websites-module'
}, {
  label: 'Agents',
  href: 'agents.html',
  icon: 'multiple-user'
}, {
  label: 'Tirage',
  href: 'tirage.html',
  icon: 'interface-essential-crown'
}, {
  label: 'Install',
  href: 'install.html',
  icon: 'interface-essential-clound-download'
}, {
  label: 'Docs',
  href: 'docs.html',
  icon: 'content-files-open-book'
}, {
  label: 'Blog',
  href: 'blog.html',
  icon: 'content-files-newspaper'
}];
const FOOTER_LINKS = [{
  group: 'Produit',
  links: [['Panthéon', 'pantheon.html'], ['Agents', 'agents.html'], ['Use cases', 'use-cases.html'], ['Multi-LLM', 'ia.html']]
}, {
  group: 'Démarrer',
  links: [['Installation', 'install.html'], ['CLI Go', 'cli.html'], ['Skills', 'skills.html'], ['Docs', 'docs.html']]
}, {
  group: 'Ressources',
  links: [['Blog', 'blog.html'], ['Crédits', 'credits.html'], ['GitHub ↗', 'https://github.com/izo/ulk']]
}];
function LangSelect() {
  const [lang, setLang] = React.useState(() => {
    try {
      return localStorage.getItem('ulk-lang') || 'fr';
    } catch (e) {
      return 'fr';
    }
  });
  const pick = l => {
    setLang(l);
    try {
      localStorage.setItem('ulk-lang', l);
    } catch (e) {}
    document.documentElement.lang = l;
  };
  const opt = l => /*#__PURE__*/React.createElement("button", {
    onClick: () => pick(l),
    style: {
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace',
      fontSize: 10.5,
      fontWeight: 600,
      letterSpacing: '.1em',
      padding: '6px 9px',
      border: 'none',
      cursor: 'pointer',
      background: lang === l ? 'var(--ar-magenta-ink)' : 'transparent',
      color: lang === l ? '#fff' : 'var(--ar-ink-3)',
      transition: 'background .15s, color .15s'
    }
  }, l.toUpperCase());
  return /*#__PURE__*/React.createElement("span", {
    style: {
      display: 'inline-flex',
      borderRadius: 3,
      overflow: 'hidden',
      border: '1px solid var(--ar-line-strong)'
    }
  }, opt('fr'), opt('en'));
}
function DarkToggle() {
  const [dark, setDark] = React.useState(typeof document !== 'undefined' && document.documentElement.classList.contains('dark'));
  const toggle = () => {
    const next = !dark;
    setDark(next);
    document.documentElement.classList.toggle('dark', next);
    try {
      localStorage.setItem('ulk-theme', next ? 'dark' : 'light');
    } catch (e) {}
  };
  return /*#__PURE__*/React.createElement("button", {
    onClick: toggle,
    "aria-label": "Basculer le th\xE8me",
    style: {
      display: 'inline-flex',
      alignItems: 'center',
      gap: 7,
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      fontWeight: 600,
      letterSpacing: '.08em',
      padding: '7px 13px',
      borderRadius: 3,
      cursor: 'pointer',
      border: '1px solid var(--ar-line-strong)',
      background: 'var(--ar-surface)',
      color: 'var(--ar-ink-2)'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      width: 9,
      height: 9,
      borderRadius: '50%',
      background: dark ? 'var(--ar-aqua-ink)' : 'var(--ar-magenta-ink)',
      boxShadow: dark ? '0 0 6px var(--ar-aqua)' : 'none'
    }
  }), dark ? 'Nuit' : 'Jour');
}
function Nav({
  active
}) {
  const [open, setOpen] = React.useState(false);
  React.useEffect(() => {
    const close = () => setOpen(false);
    window.addEventListener('resize', close);
    return () => window.removeEventListener('resize', close);
  }, []);
  return /*#__PURE__*/React.createElement("nav", {
    style: {
      position: 'sticky',
      top: 0,
      zIndex: 50,
      background: 'var(--ar-glass)',
      borderBottom: '1px solid var(--ar-line-strong)',
      backdropFilter: 'var(--ar-glass-blur)',
      WebkitBackdropFilter: 'var(--ar-glass-blur)'
    }
  }, /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap",
    style: {
      height: 60,
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between'
    }
  }, /*#__PURE__*/React.createElement("a", {
    href: "index.html",
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 11,
      textDecoration: 'none'
    }
  }, /*#__PURE__*/React.createElement(LogoMark, {
    size: 34,
    src: "../../assets/logo/ulk-seal.png"
  }), /*#__PURE__*/React.createElement("span", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 27,
      color: 'var(--ar-ink)',
      lineHeight: 1
    }
  }, "Ulk")), /*#__PURE__*/React.createElement("div", {
    className: "ulk-nav-links"
  }, NAV.map(n => {
    const on = active === n.href;
    return /*#__PURE__*/React.createElement("a", {
      key: n.href,
      href: n.href,
      style: {
        display: 'inline-flex',
        alignItems: 'center',
        gap: 7,
        fontFamily: 'var(--ar-font-serif)',
        fontSize: 16,
        fontWeight: 500,
        letterSpacing: '.01em',
        textDecoration: 'none',
        color: on ? 'var(--ar-magenta-ink)' : 'var(--ar-ink-2)'
      }
    }, /*#__PURE__*/React.createElement(Icon, {
      name: n.icon,
      size: 15,
      color: on ? 'var(--ar-magenta-ink)' : 'var(--ar-aqua-ink)'
    }), n.label);
  }), /*#__PURE__*/React.createElement(DarkToggle, null), /*#__PURE__*/React.createElement(LangSelect, null), /*#__PURE__*/React.createElement(Button, {
    as: "a",
    href: "https://github.com/izo/ulk",
    size: "sm"
  }, "GitHub")), /*#__PURE__*/React.createElement("button", {
    className: `ulk-nav-burger${open ? ' open' : ''}`,
    "aria-label": "Menu",
    "aria-expanded": open,
    onClick: () => setOpen(v => !v)
  }, /*#__PURE__*/React.createElement("span", null), /*#__PURE__*/React.createElement("span", null), /*#__PURE__*/React.createElement("span", null))), open && /*#__PURE__*/React.createElement("div", {
    style: {
      borderTop: '1px solid var(--ar-line)',
      background: 'var(--ar-surface)',
      boxShadow: 'var(--ar-shadow-card)'
    }
  }, /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap",
    style: {
      padding: '14px 22px 20px',
      display: 'flex',
      flexDirection: 'column',
      gap: 2
    }
  }, NAV.map(n => {
    const on = active === n.href;
    return /*#__PURE__*/React.createElement("a", {
      key: n.href,
      href: n.href,
      style: {
        display: 'flex',
        alignItems: 'center',
        gap: 12,
        padding: '12px 8px',
        borderRadius: 5,
        fontFamily: 'var(--ar-font-serif)',
        fontSize: 18,
        fontWeight: 500,
        textDecoration: 'none',
        color: on ? 'var(--ar-magenta-ink)' : 'var(--ar-ink)',
        background: on ? 'var(--ar-magenta-soft)' : 'transparent'
      }
    }, /*#__PURE__*/React.createElement(Icon, {
      name: n.icon,
      size: 18,
      color: on ? 'var(--ar-magenta-ink)' : 'var(--ar-aqua-ink)'
    }), n.label);
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 12,
      marginTop: 12,
      paddingTop: 16,
      borderTop: '1px solid var(--ar-line)',
      flexWrap: 'wrap'
    }
  }, /*#__PURE__*/React.createElement(DarkToggle, null), /*#__PURE__*/React.createElement(LangSelect, null), /*#__PURE__*/React.createElement("span", {
    style: {
      flex: 1
    }
  }), /*#__PURE__*/React.createElement(Button, {
    as: "a",
    href: "https://github.com/izo/ulk",
    size: "sm"
  }, "GitHub")))));
}
function Footer() {
  return /*#__PURE__*/React.createElement("footer", {
    style: {
      marginTop: 90,
      borderTop: '1px solid var(--ar-line-strong)',
      background: 'var(--ar-surface)'
    }
  }, /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap ulk-footer-grid",
    style: {
      padding: '48px 32px'
    }
  }, /*#__PURE__*/React.createElement("div", {
    className: "ulk-footer-brand"
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      alignItems: 'center',
      gap: 12
    }
  }, /*#__PURE__*/React.createElement(LogoMark, {
    size: 48,
    src: "../../assets/logo/ulk-seal.png"
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 32,
      color: 'var(--ar-ink)'
    }
  }, "Ulk")), /*#__PURE__*/React.createElement("p", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 14,
      color: 'var(--ar-ink-3)',
      lineHeight: 1.6,
      marginTop: 14,
      maxWidth: '34ch'
    }
  }, "98 agents IA pour Claude Code, organis\xE9s en 9 sph\xE8res de pouvoir. Open source."), /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      color: 'var(--ar-ink-3)',
      marginTop: 16
    }
  }, "Ic\xF4nes : ", /*#__PURE__*/React.createElement("a", {
    href: "https://streamlinehq.com/icons/pixel",
    style: {
      color: 'var(--ar-aqua-ink)',
      textDecoration: 'none'
    }
  }, "Streamline Pixel"), " \xB7 CC BY 4.0")), FOOTER_LINKS.map(col => /*#__PURE__*/React.createElement("div", {
    key: col.group
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 9,
      fontWeight: 600,
      letterSpacing: '.25em',
      textTransform: 'uppercase',
      color: 'var(--ar-ink-3)',
      marginBottom: 14
    }
  }, col.group), /*#__PURE__*/React.createElement("div", {
    style: {
      display: 'flex',
      flexDirection: 'column',
      gap: 9
    }
  }, col.links.map(([label, href]) => /*#__PURE__*/React.createElement("a", {
    key: label,
    href: href,
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 13,
      color: 'var(--ar-ink-2)',
      textDecoration: 'none'
    }
  }, label)))))), /*#__PURE__*/React.createElement("div", {
    className: "ulk-wrap ulk-footer-bottom",
    style: {
      padding: '18px 32px',
      borderTop: '1px solid var(--ar-line)',
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 11,
      color: 'var(--ar-ink-3)'
    }
  }, /*#__PURE__*/React.createElement("span", null, "\xA9 2026 Ulk \xB7 MIT"), /*#__PURE__*/React.createElement("span", null, "ulk.regrets.app")));
}

/* ── Helpers de mise en page ── */
function Page({
  active,
  children
}) {
  return /*#__PURE__*/React.createElement(React.Fragment, null, /*#__PURE__*/React.createElement(Nav, {
    active: active
  }), children, /*#__PURE__*/React.createElement(Footer, null));
}
function Kicker({
  children,
  style
}) {
  return /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 10,
      fontWeight: 600,
      letterSpacing: '.28em',
      textTransform: 'uppercase',
      color: 'var(--ar-magenta-ink)',
      ...style
    }
  }, children);
}
function SectionTitle({
  children,
  style
}) {
  return /*#__PURE__*/React.createElement("h2", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 38,
      color: 'var(--ar-ink)',
      lineHeight: 1.05,
      margin: 0,
      ...style
    }
  }, children);
}
function Rule() {
  return /*#__PURE__*/React.createElement("hr", {
    style: {
      border: 'none',
      borderTop: '1px solid var(--ar-line)',
      margin: '0'
    }
  });
}

/* Bloc de code — console arcane (identique au hero : équerres, sigil, lueur magenta). */
function Code({
  children,
  label,
  grow
}) {
  const corner = pos => /*#__PURE__*/React.createElement("span", {
    style: {
      position: 'absolute',
      width: 11,
      height: 11,
      borderColor: 'var(--ar-magenta-ink)',
      borderStyle: 'solid',
      zIndex: 4,
      pointerEvents: 'none',
      ...pos
    }
  });
  return /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      border: '1px solid var(--ar-magenta-ink)',
      borderRadius: 8,
      overflow: 'hidden',
      background: '#0D0019',
      boxShadow: 'var(--ar-shadow-soft), 0 0 30px rgba(255,0,255,0.13)',
      ...(grow ? {
        height: '100%',
        display: 'flex',
        flexDirection: 'column'
      } : {})
    }
  }, corner({
    top: 6,
    left: 6,
    borderWidth: '1.5px 0 0 1.5px'
  }), corner({
    top: 6,
    right: 6,
    borderWidth: '1.5px 1.5px 0 0'
  }), corner({
    bottom: 6,
    left: 6,
    borderWidth: '0 0 1.5px 1.5px'
  }), corner({
    bottom: 6,
    right: 6,
    borderWidth: '0 1.5px 1.5px 0'
  }), /*#__PURE__*/React.createElement("div", {
    style: {
      position: 'relative',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      padding: '9px 16px',
      borderBottom: '1px solid rgba(255,0,255,0.18)',
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace',
      fontSize: 10,
      letterSpacing: '.18em',
      textTransform: 'uppercase'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      color: '#5BE7FA',
      textShadow: '0 0 8px rgba(0,229,255,.5)'
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      color: '#E86FD0'
    }
  }, "\u25C8"), "\xA0 ", label || 'console'), /*#__PURE__*/React.createElement("span", {
    style: {
      color: '#7A6A92'
    }
  }, "ulk")), /*#__PURE__*/React.createElement("pre", {
    style: {
      position: 'relative',
      margin: 0,
      padding: '16px 18px',
      overflowX: 'auto',
      fontFamily: 'ui-monospace, SF Mono, Menlo, monospace',
      fontSize: 13,
      lineHeight: 1.7,
      color: '#E8DCFA',
      textShadow: '0 0 7px rgba(170,110,255,0.26)',
      ...(grow ? {
        flex: 1
      } : {})
    }
  }, children));
}

/* ── Graphe mystique interactif (partagé — accueil + cas d'usage) ── */
const GRAPH_CENTER = {
  id: 'bruce',
  x: 50,
  y: 44,
  s: 'souverains',
  n: 'Bruce',
  r: 'Orchestre',
  big: true,
  href: 'agent.html?slug=bruce',
  cmd: '/ulk:bruce go',
  body: "Détecte l'état du projet et orchestre les 98 agents au bon moment."
};
const GRAPH_NODES = [{
  id: 'godspeed',
  x: 15,
  y: 21,
  s: 'oracles',
  n: 'Godspeed',
  r: 'Diagnostic',
  href: 'agent.html?slug=godspeed',
  cmd: '/ulk:godspeed',
  body: 'Diagnostic projet en quelques secondes : stack, état, prochaine action.'
}, {
  id: 'shuri',
  x: 85,
  y: 21,
  s: 'scribes',
  n: 'Shuri',
  r: 'Documentation',
  href: 'agent.html?slug=shuri',
  cmd: '/ulk:shuri',
  body: 'Pipeline doc : spec → todo Kanban → sync CLAUDE.md.'
}, {
  id: 'sargeras',
  x: 92,
  y: 60,
  s: 'juges',
  n: 'Sargeras',
  r: 'Audit',
  href: 'agent.html?slug=sargeras',
  cmd: '/ulk:sargeras',
  body: 'Audit omniscient 10 axes avec score et verdict.'
}, {
  id: '2b3',
  x: 68,
  y: 87,
  s: 'gardiens',
  n: '2b3',
  r: 'Checkpoint',
  href: 'agent.html?slug=2b3',
  cmd: '/ulk:2b3',
  body: 'Checkpoint de fin de session : lint → docs → commit.'
}, {
  id: 'task-runner',
  x: 32,
  y: 87,
  s: 'forgerons',
  n: 'Task Runner',
  r: 'Build',
  href: 'agent.html?slug=task-runner',
  cmd: '/ulk:bruce next',
  body: 'Exécute les tâches du backlog, une après l\'autre.'
}, {
  id: 'killbill',
  x: 8,
  y: 60,
  s: 'economes',
  n: 'Killbill',
  r: 'Coûts',
  href: 'agent.html?slug=killbill',
  cmd: '/ulk:killbill',
  body: 'Cost killer + killswitch réel sur Vercel, GitHub, Neon.'
}];
function MysticGraph({
  center,
  nodes
}) {
  const C = center || GRAPH_CENTER;
  const NS = nodes || GRAPH_NODES;
  const [hover, setHover] = React.useState(null);
  const all = [C, ...NS];
  const active = all.find(n => n.id === hover) || C;
  const anyH = hover != null;
  const Node = m => {
    const isOn = active.id === m.id;
    const sz = m.big ? 80 : 56;
    const Tag = m.href ? 'a' : 'div';
    return /*#__PURE__*/React.createElement(Tag, {
      key: m.id,
      href: m.href,
      onMouseEnter: () => setHover(m.id),
      onMouseLeave: () => setHover(null),
      style: {
        position: 'absolute',
        left: `${m.x}%`,
        top: `${m.y}%`,
        transform: `translate(-50%,-50%) scale(${isOn ? 1.08 : 1})`,
        transition: 'transform .2s cubic-bezier(.2,0,.2,1)',
        textDecoration: 'none',
        textAlign: 'center',
        zIndex: isOn ? 5 : 3,
        width: 124,
        cursor: m.href ? 'pointer' : 'default'
      }
    }, /*#__PURE__*/React.createElement("span", {
      style: {
        display: 'grid',
        placeItems: 'center',
        width: sz,
        height: sz,
        margin: '0 auto',
        borderRadius: '50%',
        background: 'radial-gradient(circle at 50% 32%, #2A0050, #140026)',
        border: `1px solid ${isOn ? 'var(--ar-magenta)' : 'var(--ar-magenta-ink)'}`,
        boxShadow: isOn ? '0 0 30px rgba(255,0,255,.55)' : m.big ? '0 0 24px rgba(255,0,255,.4)' : '0 0 14px rgba(255,0,255,.2)',
        transition: 'box-shadow .2s, border-color .2s'
      }
    }, /*#__PURE__*/React.createElement(Icon, {
      sphere: m.s,
      size: m.big ? 34 : 24,
      color: isOn ? '#7DF0FF' : '#5BE7FA'
    })), /*#__PURE__*/React.createElement("span", {
      style: {
        display: 'block',
        fontFamily: 'var(--ar-font-display)',
        fontSize: m.big ? 21 : 16,
        color: '#F4ECFF',
        marginTop: 9,
        lineHeight: 1,
        textShadow: '0 1px 6px rgba(0,0,0,.6)'
      }
    }, m.n), m.r && /*#__PURE__*/React.createElement("span", {
      style: {
        display: 'block',
        fontFamily: 'var(--ar-font-serif)',
        fontSize: 11.5,
        fontStyle: 'italic',
        color: '#C9B8E8',
        marginTop: 3
      }
    }, m.r));
  };
  return /*#__PURE__*/React.createElement("div", null, /*#__PURE__*/React.createElement("div", {
    className: "ulk-graph-box",
    style: {
      position: 'relative',
      height: 480,
      borderRadius: 10,
      overflow: 'hidden',
      border: '1px solid var(--ar-ink)',
      background: 'radial-gradient(120% 95% at 50% 42%, #2A0050 0%, #18002E 52%, #0D0019 100%)',
      boxShadow: 'var(--ar-shadow-card), 0 0 46px rgba(255,0,255,.1)'
    }
  }, /*#__PURE__*/React.createElement("svg", {
    viewBox: "0 0 100 100",
    preserveAspectRatio: "none",
    style: {
      position: 'absolute',
      inset: 0,
      width: '100%',
      height: '100%'
    }
  }, /*#__PURE__*/React.createElement("defs", null, /*#__PURE__*/React.createElement("linearGradient", {
    id: "edge",
    x1: "0",
    y1: "0",
    x2: "1",
    y2: "1"
  }, /*#__PURE__*/React.createElement("stop", {
    offset: "0%",
    stopColor: "#E040CA"
  }), /*#__PURE__*/React.createElement("stop", {
    offset: "100%",
    stopColor: "#22D3EE"
  })), /*#__PURE__*/React.createElement("filter", {
    id: "eglow"
  }, /*#__PURE__*/React.createElement("feGaussianBlur", {
    stdDeviation: "0.7"
  }))), NS.map(m => {
    const lit = !anyH || active.id === m.id;
    return /*#__PURE__*/React.createElement("g", {
      key: m.id,
      style: {
        transition: 'opacity .2s'
      },
      opacity: lit ? 1 : 0.16
    }, /*#__PURE__*/React.createElement("line", {
      x1: C.x,
      y1: C.y,
      x2: m.x,
      y2: m.y,
      stroke: "url(#edge)",
      strokeWidth: active.id === m.id ? '5' : '3',
      vectorEffect: "non-scaling-stroke",
      opacity: "0.3",
      filter: "url(#eglow)"
    }), /*#__PURE__*/React.createElement("line", {
      x1: C.x,
      y1: C.y,
      x2: m.x,
      y2: m.y,
      stroke: "url(#edge)",
      strokeWidth: "1",
      vectorEffect: "non-scaling-stroke",
      opacity: "0.9"
    }));
  })), all.map(Node)), /*#__PURE__*/React.createElement("div", {
    className: "ulk-graph-panel",
    style: {
      position: 'relative',
      marginTop: 14,
      border: '1px solid var(--ar-magenta-ink)',
      borderRadius: 8,
      background: '#0D0019',
      boxShadow: '0 0 26px rgba(255,0,255,.12)',
      padding: '16px 22px',
      display: 'flex',
      alignItems: 'center',
      gap: 20,
      minHeight: 76
    }
  }, /*#__PURE__*/React.createElement("span", {
    style: {
      flexShrink: 0,
      display: 'grid',
      placeItems: 'center',
      width: 46,
      height: 46,
      borderRadius: '50%',
      background: 'radial-gradient(circle at 50% 32%, #2A0050, #140026)',
      border: '1px solid var(--ar-magenta-ink)'
    }
  }, /*#__PURE__*/React.createElement(Icon, {
    sphere: active.s,
    size: 22,
    color: "#5BE7FA"
  })), /*#__PURE__*/React.createElement("div", {
    className: "ulk-graph-name",
    style: {
      minWidth: 150
    }
  }, /*#__PURE__*/React.createElement("div", {
    style: {
      fontFamily: 'var(--ar-font-display)',
      fontSize: 22,
      color: '#F4ECFF',
      lineHeight: 1
    }
  }, active.n), /*#__PURE__*/React.createElement("code", {
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 12.5,
      color: '#F4B8EE'
    }
  }, active.cmd)), /*#__PURE__*/React.createElement("p", {
    style: {
      flex: 1,
      fontFamily: 'var(--ar-font-serif)',
      fontSize: 15,
      lineHeight: 1.5,
      color: '#C9B8E8',
      margin: 0
    }
  }, active.body), /*#__PURE__*/React.createElement("span", {
    className: "ulk-graph-hint",
    style: {
      fontFamily: 'ui-monospace, monospace',
      fontSize: 9,
      letterSpacing: '.18em',
      textTransform: 'uppercase',
      color: '#5A4A78',
      whiteSpace: 'nowrap'
    }
  }, "survolez un n\u0153ud")));
}
Object.assign(window, {
  Page,
  Nav,
  Footer,
  Kicker,
  SectionTitle,
  Rule,
  Code,
  DarkToggle,
  MysticGraph
});
})(); } catch (e) { __ds_ns.__errors.push({ path: "ui_kits/site/site.jsx", error: String((e && e.message) || e) }); }

__ds_ns.LogoMark = __ds_scope.LogoMark;

__ds_ns.AgentCard = __ds_scope.AgentCard;

__ds_ns.TarotCard = __ds_scope.TarotCard;

__ds_ns.Badge = __ds_scope.Badge;

__ds_ns.Button = __ds_scope.Button;

__ds_ns.Icon = __ds_scope.Icon;

__ds_ns.Navbar = __ds_scope.Navbar;

})();
