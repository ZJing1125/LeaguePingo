/**
 * Reserved Backend Analysis Engine Contracts for LeaguePingo V2.
 *
 * Every section carries an explicit availability state so the V2 UI can render
 * verified real-time signals immediately while honestly degrading unverified,
 * warming-up, or privacy-restricted fields without ever fabricating data.
 */

export type AnalysisAvailability = 'verified' | 'warming_up' | 'restricted' | 'unverified_rule';

export type VerdictBand =
  | 'clear_lead'
  | 'slight_lead'
  | 'even'
  | 'slight_deficit'
  | 'clear_deficit';

export type MomentumTrend = 'expanding' | 'stable' | 'narrowing' | 'reversing';
export type DimensionKey = 'development' | 'combat' | 'objectives' | 'scaling' | 'structure';

export interface DimensionFactDTO {
  label: string;
  allyValue: string;
  enemyValue: string;
  note?: string;
}

export interface DimensionEvidenceDTO {
  key: DimensionKey;
  availability: AnalysisAvailability;
  headline: string;
  summary: string;
  facts: readonly DimensionFactDTO[];
}

export interface SituationAssessmentDTO {
  availability: AnalysisAvailability;
  gameTimeSec: number;
  band: VerdictBand | null;
  trend: MomentumTrend | null;
  primaryReason: string;
  dimensions: readonly DimensionEvidenceDTO[];
}

export type SeatTacticalRole =
  | 'ally_core'
  | 'enemy_core'
  | 'max_threat'
  | 'darkhorse'
  | 'core_and_threat'
  | 'promoted_core'
  | 'neutral';

export interface TacticalSeatDTO {
  seatIndex: number;
  team: 'ally' | 'enemy';
  championId: number;
  championName: string;
  isSelf: boolean;
  openingHorseTier: string | null;
  liveRole: SeatTacticalRole;
  winRouteTag: string | null;
  statusNote: string;
  lastObservedSec: number | null;
}

export interface TacticalRosterDTO {
  availability: AnalysisAvailability;
  coreResolution: 'confirmed' | 'multi_core' | 'contested_unknown' | 'opening_only';
  seats: readonly TacticalSeatDTO[];
}

export interface PersonalCoachDTO {
  availability: AnalysisAvailability;
  dutyLabel: string;
  tone: 'positive' | 'steady' | 'caution';
  feedbackLine: string;
  nextFocusLine: string | null;
}

export interface BuildRouteOptionDTO {
  itemId: number;
  itemName: string;
  sourceScope: 'kr_ranked' | 'cn_ranked' | 'cn_hextech_aram';
  patchVersion: string;
  totalGold: number;
  ownedComponentIds: readonly number[];
  ownedCreditGold: number;
  remainingGold: number;
  wastedGoldOnSwitch: number;
  affordableNow: boolean;
  rationale: string;
}

export interface DynamicBuildPlanDTO {
  status: 'ready' | 'complete' | 'version_mismatch' | 'warming_up';
  inShopContext: boolean;
  playerGold: number | null;
  recommended: BuildRouteOptionDTO | null;
  baselineOriginal: BuildRouteOptionDTO | null;
  historyLog: readonly {
    gameTimeSec: number;
    targetItemId: number;
    triggerFact: string;
  }[];
}

export interface ObjectiveTimerDTO {
  key: 'baron' | 'dragon' | 'herald' | 'voidgrubs' | 'elder' | 'scuttle' | string;
  label: string;
  rulesStatus: 'verified' | 'unverified';
  state: 'upcoming' | 'alive' | 'respawning' | 'retired';
  remainingSec: number | null;
  urgent: boolean;
  rolePriorityScore: number;
  mechanismNote: string | null;
}

export interface HextechChoiceSlotDTO {
  slotIndex: 0 | 1 | 2;
  augmentId: number;
  augmentName: string;
  rarity: 'silver' | 'gold' | 'prismatic';
  fitTier: 'top_synergy' | 'strong_fit' | 'situational';
  synergyWithOwned: readonly number[];
  oneLineValue: string;
  mechanicDetail: string;
  anchorRectNormalized?: {
    x: number;
    y: number;
    width: number;
    height: number;
  };
}

export interface HextechTriageDTO {
  detectionMode: 'live_anchored' | 'manual_triage_only' | 'inactive';
  ownedAugmentIds: readonly number[];
  currentChoices: readonly HextechChoiceSlotDTO[];
}

export interface ReviewTurningPointDTO {
  gameTimeSec: number;
  kind: 'core_formed' | 'darkhorse_emerged' | 'build_pivoted' | 'momentum_reversed' | 'objective_swing';
  headline: string;
  frozenEvidenceNote: string;
  allyGoldDiff: number | null;
}

export interface PostGameNarrativeDTO {
  gameId: number;
  turningPoints: readonly ReviewTurningPointDTO[];
  expectationVsActual: readonly {
    participantKey: string;
    championId: number;
    team: 'ally' | 'enemy';
    isSelf: boolean;
    openingExpectation: string;
    actualOutcomeTag: string;
    factualMetric: string;
  }[];
  personalHighlights: readonly string[];
  personalWatchpoints: readonly string[];
}

export interface V2AnalysisBundle {
  situation: SituationAssessmentDTO;
  roster: TacticalRosterDTO;
  personal: PersonalCoachDTO;
  build: DynamicBuildPlanDTO;
  objectives: readonly ObjectiveTimerDTO[];
  hextech: HextechTriageDTO;
  narrative: PostGameNarrativeDTO | null;
}
