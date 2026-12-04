import { codedError } from './errors';

export type Elevation = 'unknown' | 'standard' | 'elevated';
export interface HostDiagnostics {
  state: 'inactive' | 'pending' | 'observed';
  stage: 'inactive' | 'pregame' | 'game';
  clientAvailable: boolean;
  gameAvailable: boolean;
  holdAvailable: boolean;
  access: { self: Elevation; client: Elevation; game: Elevation; elevationMismatch: boolean };
}

// Keep the renderer boundary closed: malformed values never become a claim
// that a target is known or permissions match. Extra fields are not retained.
export function readHostDiagnostics(value: unknown): HostDiagnostics {
  const input = value as Partial<HostDiagnostics> | null;
  if (!input || !['inactive','pending','observed'].includes(input.state ?? '') || !['inactive','pregame','game'].includes(input.stage ?? '') || !input.access ||
      [input.clientAvailable,input.gameAvailable,input.holdAvailable,input.access.elevationMismatch].some(v => typeof v !== 'boolean') ||
      [input.access.self,input.access.client,input.access.game].some(v => !['unknown','standard','elevated'].includes(v ?? ''))) throw codedError('InvalidResponse');
  const observed = input.state === 'observed' && input.stage !== 'inactive';
  const clientAvailable = observed && input.clientAvailable === true;
  const gameAvailable = observed && input.stage === 'game' && input.gameAvailable === true;
  const self = observed ? input.access.self : 'unknown';
  const client = clientAvailable ? input.access.client : 'unknown';
  const game = gameAvailable ? input.access.game : 'unknown';
  return { state: input.state!, stage: input.stage!, clientAvailable, gameAvailable, holdAvailable: input.holdAvailable!,
    access: { self, client, game, elevationMismatch: self === 'standard' && (client === 'elevated' || game === 'elevated') } };
}
