package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Texte didactique : troncature et retour à la ligne ──────────────────────
//
// Helpers partagés par la Bande 3 (RÉVÉLATION) du wizard. La largeur cible est
// dérivée de m.width au moment du rendu — jamais codée en dur.

// truncateRunes coupe s à au plus max runes (et non octets, pour ne pas
// trancher un caractère accentué en deux). Si la coupe a lieu, un caractère
// d'ellipse remplace la dernière rune visible.
func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}

// wrapText découpe s en lignes d'au plus width colonnes en coupant sur les
// espaces (word wrap). Un mot plus long que width est laissé tel quel sur sa
// propre ligne. Renvoie au moins une ligne (éventuellement vide).
func wrapText(s string, width int) []string {
	if width <= 0 {
		return []string{s}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}
	var lines []string
	var cur strings.Builder
	curW := 0
	for _, w := range words {
		ww := len([]rune(w))
		switch {
		case curW == 0:
			cur.WriteString(w)
			curW = ww
		case curW+1+ww <= width:
			cur.WriteString(" ")
			cur.WriteString(w)
			curW += 1 + ww
		default:
			lines = append(lines, cur.String())
			cur.Reset()
			cur.WriteString(w)
			curW = ww
		}
	}
	lines = append(lines, cur.String())
	return lines
}

// wrapToLines applique wrapText puis borne le résultat à maxLines lignes ;
// si le contenu déborde, la dernière ligne conservée est tronquée avec une
// ellipse. Renvoie toujours exactement maxLines lignes (complétées vides) pour
// garantir une Bande 3 de hauteur stable.
func wrapToLines(s string, width, maxLines int) []string {
	if maxLines <= 0 {
		return nil
	}
	wrapped := wrapText(s, width)
	if len(wrapped) > maxLines {
		wrapped = wrapped[:maxLines]
		wrapped[maxLines-1] = truncateRunes(wrapped[maxLines-1], width)
	}
	for len(wrapped) < maxLines {
		wrapped = append(wrapped, "")
	}
	return wrapped
}

// highlightAgents recolore en cMauve les noms d'agents cités dans un texte de
// la rubrique « Débloque ». Heuristique : les mots collés à « Agent »/« Agents »
// ou « agent »/« agents » sont mis en valeur. Le reste garde la couleur de base.
// Renvoie une string déjà stylée (séquences ANSI incluses).
func highlightAgents(s string, base, accent lipgloss.Style) string {
	tokens := tokenizeKeepSep(s)
	var out strings.Builder
	prevWasAgentKw := false
	for _, tok := range tokens {
		if tok.sep {
			out.WriteString(base.Render(tok.text))
			continue
		}
		lower := strings.ToLower(strings.Trim(tok.text, ".,;:()«»"))
		if prevWasAgentKw {
			out.WriteString(accent.Render(tok.text))
			prevWasAgentKw = false
			continue
		}
		if lower == "agent" || lower == "agents" {
			prevWasAgentKw = true
		}
		out.WriteString(base.Render(tok.text))
	}
	return out.String()
}

type token struct {
	text string
	sep  bool // true si le token est une suite de séparateurs (espaces, etc.)
}

// tokenizeKeepSep découpe s en alternant tokens « mot » et tokens
// « séparateur », sans rien perdre — la concaténation des textes reconstitue s.
func tokenizeKeepSep(s string) []token {
	var tokens []token
	var cur strings.Builder
	curSep := false
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, token{text: cur.String(), sep: curSep})
			cur.Reset()
		}
	}
	for i, r := range s {
		isSep := r == ' ' || r == '\t'
		if i > 0 && isSep != curSep {
			flush()
		}
		curSep = isSep
		cur.WriteRune(r)
	}
	flush()
	return tokens
}
