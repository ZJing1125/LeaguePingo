package engine

import (
	"context"
	"slices"

	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
)

type runeWriter interface {
	ApplyGuideRunes(context.Context, string, []int, func() bool) (string, error)
}

func (e *Engine) runeSelectionLocked(champion int) error {
	s := &e.snapshot
	if !s.Connected || e.client == nil {
		return apperrors.New(apperrors.ClientUnavailable)
	}
	if s.Phase != string(PhaseChampSelect) || (e.phaseHint != PhaseUnknown && e.phaseHint != PhaseChampSelect) {
		return apperrors.New(apperrors.RuneSelectionChanged)
	}
	if _, ok := core.ScoutModeFor(s.QueueID); !ok || s.QueueID == 2400 || s.QueueID == 1700 || s.QueueID == 1710 {
		return apperrors.New(apperrors.RuneModeUnsupported)
	}
	for _, p := range s.Participants {
		if s.SelfKey != "" && p.Key == s.SelfKey && champion > 0 && p.ChampionID == champion && !(p.ChampionState == "intent" && slices.Contains(s.DraftBans, champion)) {
			return nil
		}
	}
	return apperrors.New(apperrors.RuneSelectionChanged)
}

func (e *Engine) ApplyGuideRunes(ctx context.Context, championID int, runes []int) (string, error) {
	if !e.runeApply.TryLock() {
		return "", apperrors.New(apperrors.RuneApplyBusy)
	}
	defer e.runeApply.Unlock()
	e.mu.RLock()
	err := e.runeSelectionLocked(championID)
	writer, ok := e.client.(runeWriter)
	version, selection := e.clientVersion, e.session.SelectionKey
	conn, game, self, queue := e.snapshot.ConnectionID, e.snapshot.GameID, e.snapshot.SelfKey, e.snapshot.QueueID
	e.mu.RUnlock()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", apperrors.New(apperrors.ClientUnavailable)
	}
	current := func() bool {
		e.mu.RLock()
		defer e.mu.RUnlock()
		return e.clientVersion == version && e.session.SelectionKey == selection && e.snapshot.ConnectionID == conn &&
			e.snapshot.GameID == game && e.snapshot.SelfKey == self && e.snapshot.QueueID == queue && e.runeSelectionLocked(championID) == nil
	}
	name, err := writer.ApplyGuideRunes(ctx, core.ChampionName(championID), runes, current)
	if !current() {
		return name, apperrors.New(apperrors.RuneSelectionChanged)
	}
	return name, err
}
