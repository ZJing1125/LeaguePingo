# LeaguePingo Design System (`DESIGN.md`)

> Authoritative visual, component, and interaction specification for LeaguePingo.
> Grounded in our locked M1–M5 design reviews and 7 core references:
> `shadcn-ui/ui`, `tailwindcss`, `lucide-icons/lucide`, `penpot/penpot`, `scrolltide.co/components`, `google-labs-code/design.md`, and `gemini-frontend-design`.

## 1. Product Aesthetic & Principles

- **Identity**: A calm, high-craft League of Legends desktop companion. In-game U3 HUD is the primary live entry; the desktop workbench serves pre-game preparation, deep dual-monitor evidence, post-game review, and player lookup.
- **Anti-Generic Discipline**: Avoid nested admin-panel card boxes, cheap neon esports glows, raw browser form controls, and noisy chrome. Establish hierarchy through typography weight, 1px hairline borders, subtle top-rim highlights, tabular numerals, and hero splash art with eased gradient masks.

## 2. Color System (Hextech Midnight Ice-Cyan & Ivory Deep-Teal)

| Token | Dark (Hextech Midnight) | Light (Ivory Deep-Teal) | Role |
| --- | --- | --- | --- |
| `--lp-bg` | `#070B12` | `#F6F5F1` | Canvas background |
| `--lp-rail` | `#0B111C` | `#EDEBE4` | Collapsible left session rail |
| `--lp-solid` | `#101827` | `#FFFFFF` | Primary card & dialog surface |
| `--lp-line` | `rgba(255,255,255,0.08)` | `rgba(17,25,23,0.085)` | 1px hairline dividers |
| `--lp-brand` | `#54D2E8` | `#117087` | Primary interactive accent & ally signal |
| `--lp-enemy` | `#FF8E7A` | `#C74630` | Enemy / max-threat / loss signal |
| `--lp-gold` | `#C9B07A` | `#8E7438` | Darkhorse / subtle metallic highlight (restrained, never solid CTA blocks) |
| `--lp-prism` | `#B69CFF` | `#6B4CE6` | Hextech ARAM distinct entertainment identity |

Semantic colors (`--lp-ally`, `--lp-enemy`, `--lp-gold`) remain strictly invariant even when hero-driven ambient lighting is active in the Match Stage hero banner.

## 3. Component Primitives (`shadcn/ui` + `Penpot` + `Scrolltide`)

- **Icons (`lucide`)**: All UI icons in `AppIcon.vue` use 24×24 Lucide geometry (`stroke-width: 1.75`, `round` caps/joins). Offline rank emblems render multi-faceted metallic winged crests without raw text fallbacks.
- **Controls (`shadcn/ui`)**:
  - Consistent `8px` control radius (`--control-radius`), 1px crisp border, dual-ring `focus-visible` (`2px` surface gap + `2px` accent ring).
  - All boolean toggles render as smooth pill Switch controls (zero raw OS checkboxes).
  - Cards use `10px–12px` radius, `1px` border, and `inset 0 1px 0` top rim highlight.
- **Workspace Shell (`Penpot`)**:
  - Collapsible `218px ↔ 62px` left session rail with `PanelLeftClose` / `PanelLeftOpen` toggle. Collapsed rail keeps explicit 2-character labels below each icon so every action remains unmistakable without hovering.
  - Native frameless top chrome keeps all right-side controls strictly `no-drag`. Light theme brand wordmark must maintain high contrast against `#EDEBE4` chrome.
  - **Search (`R4.01`)**: Use the dedicated inline player search at the bottom of the left rail (click-driven, no modal takeover). **`Ctrl+K` shortcut and command palette modal are completely removed** as redundant for desktop mouse workflow and unusable in-game.
- **Desktop Match Stage Responsibilities (`R4.01` Player-Focus Rule)**:
  - **Lobby**: Kept in desktop workbench (party roster, readiness, automation summary).
  - **ChampSelect**: Removed as a full desktop stage; player focus is on the game client, so full preparation is owned by the **Draft Companion** (`324px`), with the desktop window showing only a lightweight pointer/entry.
  - **GameStart / Loading**: Removed as a full desktop stage; player focus is on the loading screen, so opening expectations are owned by **U3 Quick Peek**, with the desktop window showing only a lightweight status pointer.
  - **InProgress**: Primary live surface remains **U3 HUD + Quick Peek**; desktop workbench serves **fast death-timer / dual-monitor glanceability** (3-second scan of match state, cores/darkhorse/threats, key timings, and personal status without burying facts in deep folds).
  - **EndOfGame (Post-Game Review)**: Expanded to genuinely review **in-game progression** (gold/momentum curve, key objective/push turning points, core rotation & darkhorse emergence, pre-game expectation vs. actual contribution, personal highlights/improvements, and full 10-player breakdown).
- **Archive & History (`R4.01`)**: Preserve the proven original `HomeView` / `PlayerView` layout and dense match statistics under the unified Hextech Ice-Cyan tokens for now, while keeping room to reference peer companion plugins and evolve based on real-client user feedback.
- **Hextech ARAM (`R4.01`)**: Current desktop page is an interim personal-frequency view; full redesign upgrades once `R5.01` version/synergy data is ready.

## 4. Motion & Performance Discipline (`Scrolltide` + In-Game Safety)

- **Instant (`0ms`)**: In-game quick-peek show/hide, list selection.
- **Tactile (`110ms–140ms`)**: Hover color/border shifts, spring press (`scale(0.97)` with `cubic-bezier(0.32, 1.28, 0.64, 1)`), switch thumb travel.
- **Spatial (`160ms–260ms`)**: Dialog entrance (`opacity` + subtle scale), row hover slide (`2px–3px`), hero splash cross-fade.
- **Reduced Motion**: Disables spatial translation/scaling while preserving soft `90ms` opacity/color transitions so interaction never feels abrupt or broken.
- **In-Game U3 Red Lines**: Zero `backdrop-filter: blur()`, zero progressive loading, zero mid-combat layout shifts, zero game focus stealing.
