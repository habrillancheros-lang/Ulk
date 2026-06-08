# Illustrations antiques — 9 Sphères

> Sources CC0 sourçées. Met Museum Open Access · BnF Gallica.  
> Agathe (60) · 2026-06-08

---

## Principe

Une gravure domaine public par sphère, traitée en duotone Violet Tempest.
Jamais en couleurs sépia d'origine. Toujours intégrée dans le système chromatique.

---

## Traitement duotone — protocole

| Paramètre | Valeur |
|-----------|--------|
| **Ombres** | `#1A0033` amethyste cosmique |
| **Hautes lumières** | `#00E5FF` cyan électrique (défaut) |
| **HL alt sphères chaudes** | `#A78BFA` lavande (Souverains · Forgerons · Juges) |
| **Opacité filigrane** | 8–12 % sur fond cosmique (`mix-blend-mode: screen`) |
| **Opacité vignette** | 100 % — illustration cadrée de sphère |
| **Glow** | `0 0 60px rgba(0,229,255,.18)` — halo seul, jamais surface |

### CSS filigrane

```css
.engraving-watermark {
  position: absolute;
  inset: 0;
  background-image: url('/illustrations/[sphere]-duotone.png');
  background-size: cover;
  background-position: center;
  opacity: 0.10;
  mix-blend-mode: screen;
  pointer-events: none;
}
```

### Photoshop / Affinity Photo

1. Convertir en niveaux de gris
2. Mode image → Duotone
3. Shadow color : `#1A0033` · Highlight color : `#00E5FF`
4. Courbe de tons : légèrement aplatir les ombres pour préserver les détails de hachures
5. Exporter PNG 32 bits avec transparence

---

## Les 9 gravures — sources confirmées

### 1. Les Souverains — Pourpre impérial `#7C3AED`

**Gravure retenue**  
"The Reign of Jupiter" — anonyme, ca. 1550–70  
Département : Mobilier et arts décoratifs européens  

```
Met Museum CC0
ID        : 208568
Page      : https://www.metmuseum.org/art/collection/search/208568
Image HD  : https://images.metmuseum.org/CRDImages/es/web-large/DP236918.jpg
```

**Sujet** : Jupiter régnant, symbolique de l'autorité suprême. Parfait pour les Souverains.

---

### 2. Les Oracles — Lapis-lazuli `#1D6FA4`

**Gravure retenue**  
"Apollo, from 'The Planets'" — Jacob Matham, ca. 1597  
Série : *The Planets* (7 planètes = 7 dieux, série complète)  
Département : Drawings and Prints  

```
Met Museum CC0
ID        : 398837
Page      : https://www.metmuseum.org/art/collection/search/398837
Image HD  : https://images.metmuseum.org/CRDImages/dp/web-large/DP832747.jpg
```

**Sujet** : Apollon, dieu de la prophétie, de l'oracle de Delphes et du soleil. Matham (élève de Goltzius) XVIIᵉ s.

---

### 3. Les Forgerons — Cuivre ardent `#C2410C`

**Gravure retenue**  
"Vignette with Hephaestus and Putti" — Jean-Baptiste Huet I, 1779  
Département : Drawings and Prints  

```
Met Museum CC0
ID        : 399124
Page      : https://www.metmuseum.org/art/collection/search/399124
Image HD  : https://images.metmuseum.org/CRDImages/dp/web-large/DP820472.jpg
```

**Sujet** : Héphaïstos (Vulcain) entouré de putti — forge, artisanat divin.

**Alternative si plus de contraste voulu** : Rijksmuseum, "Vulcanus in zijn smidse" (recherche `vulcanus smidse` → filter : gravure, domaine public)

---

### 4. Les Juges — Écarlate du verdict `#991B1B`

**Gravure retenue**  
"Justice" — Albrecht Dürer, ca. 1499  
Département : Drawings and Prints  

```
Met Museum CC0
ID        : 391087
Page      : https://www.metmuseum.org/art/collection/search/391087
Image HD  : https://images.metmuseum.org/CRDImages/dp/web-large/DP815402.jpg
```

**Sujet** : Allégorie de la Justice. Dürer, fin XVᵉ — gravure sur bois, contraste fort, hachures denses. Qualité exceptionnelle pour le duotone.

---

### 5. Les Scribes — Encre de sépia `#78350F`

**Source** : BnF Gallica — Description de l'Égypte (1809–1829), planches gravées

```
BnF Gallica — Domaine public
Recherche   : https://gallica.bnf.fr/Search?q=description+egypte+scribe&lang=fr&medium=image
Suggestion  : Planche "Scribes et secrétaires" — Description de l'Égypte, Antiquités, vol. II
Direct      : https://gallica.bnf.fr/ark:/12148/btv1b2300247b/f1.item
```

**Alternative Met** : #545281 — "Model of a Granary with Scribes" (Égypte, 1981–1975 av. J.-C.)  
URL : https://www.metmuseum.org/art/collection/search/545281  
(Note : maquette 3D — mieux d'utiliser Gallica pour une vraie gravure)

**Sujet** : Scribe assis, calame, registre — figure de la mémoire et de l'écriture.

---

### 6. Les Gardiens — Vert de jade `#15803D`

**Source** : BnF Gallica — Mythologie illustrée, XVIIIᵉ siècle

```
BnF Gallica — Domaine public
Recherche   : https://gallica.bnf.fr/Search?q=Janus+bifrons+gravure&lang=fr&medium=image
Suggestion  : "Janus bifrons" dans *Mythologie ou Explication des fables*, Bernard de Montfaucon
              ou dans *L'Antiquité expliquée* (Montfaucon, 1719) — planches gravées
Direct      : https://gallica.bnf.fr/Search?q=montfaucon+antiquite+expliqu%C3%A9e+janus
```

**Alternative** : Rijksmuseum  
Recherche : `janus bifrons` → filter gravure · domaine public  
URL : https://www.rijksmuseum.nl/en/search?q=janus&type=print&f.dating.period=17

**Sujet** : Janus bifrons, deux visages, gardien des portes, des passages et du temps. Parfait pour les Gardiens.

---

### 7. Les Messagers — Argent vif `#4B5563`

**Gravure retenue**  
"Mercury, from 'The Gods Who Preside Over the Planets'" — Master I.B., 1528  
Département : Drawings and Prints  

```
Met Museum CC0
ID        : 399744
Page      : https://www.metmuseum.org/art/collection/search/399744
Image HD  : https://images.metmuseum.org/CRDImages/dp/web-large/DP828589.jpg
```

**Sujet** : Mercure en vol, caducée, sandales ailées — dieu des messagers, XVIᵉ s. Haute lisibilité pour le duotone.

---

### 8. Les Intendants — Bleu acier `#1E40AF`

**Gravure retenue**  
"Architect in His Study Holding a Compass and Conversing" — Agostino Tassi, XVIIᵉ siècle  
Département : Drawings and Prints  

```
Met Museum CC0
ID        : 340538
Page      : https://www.metmuseum.org/art/collection/search/340538
Image HD  : https://images.metmuseum.org/CRDImages/dp/web-large/DP802844.jpg
```

**Sujet** : Architecte au compas — ordre, mesure, construction. Les Intendants gèrent l'infrastructure.

---

### 9. Les Économes — Or de trésor `#B45309`

**Gravure retenue**  
"When Fortune Is Abundant, the Fall Will Be Deeper" (extrait de *Six Sayings about Fortune*)  
Dirck Volckertsz Coornhert, ca. 1560  
Département : Drawings and Prints  

```
Met Museum CC0
ID        : 427103
Page      : https://www.metmuseum.org/art/collection/search/427103
Image HD  : https://images.metmuseum.org/CRDImages/dp/web-large/DP831807.jpg
```

**Sujet** : Fortune, richesse, chute — gravure morale sur la gestion des ressources. Parfait pour les Économes.

---

## Téléchargement

Toutes les images Met Museum sont accessibles directement via les URLs `images.metmuseum.org`.
Remplacer `/web-large/` par `/original/` pour la résolution maximale.

```bash
# Script de téléchargement des 7 gravures Met
mkdir -p illustrations/raw

curl -o illustrations/raw/souverains.jpg \
  "https://images.metmuseum.org/CRDImages/es/original/DP236918.jpg"

curl -o illustrations/raw/oracles.jpg \
  "https://images.metmuseum.org/CRDImages/dp/original/DP832747.jpg"

curl -o illustrations/raw/forgerons.jpg \
  "https://images.metmuseum.org/CRDImages/dp/original/DP820472.jpg"

curl -o illustrations/raw/juges.jpg \
  "https://images.metmuseum.org/CRDImages/dp/original/DP815402.jpg"

curl -o illustrations/raw/messagers.jpg \
  "https://images.metmuseum.org/CRDImages/dp/original/DP828589.jpg"

curl -o illustrations/raw/intendants.jpg \
  "https://images.metmuseum.org/CRDImages/dp/original/DP802844.jpg"

curl -o illustrations/raw/economes.jpg \
  "https://images.metmuseum.org/CRDImages/dp/original/DP831807.jpg"

# Scribes et Gardiens : télécharger manuellement depuis BnF Gallica
# (authentification requise pour certains téléchargements HD)
```

---

## Structure de livraison attendue

```
site/public/illustrations/
  souverains-raw.jpg        # Gravure originale
  souverains-duotone.png    # Version duotone (ombres #1A0033, HL #00E5FF)
  souverains-thumb.webp     # Vignette 400×400 webp
  oracles-raw.jpg
  oracles-duotone.png
  oracles-thumb.webp
  ... (× 9 sphères)
  CREDITS.md                # Source + date + licence pour chaque image
```

**Format duotone** : PNG 32 bits, fond transparent, prêt pour `mix-blend-mode: screen`  
**Vignettes** : WebP 400×400, fond `#1A0033`, duotone intégré  
**Résolution raw** : min 1200px côté long
