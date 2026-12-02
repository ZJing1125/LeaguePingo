package appcore

import (
	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/settings"
)

func (s *Service) ConfigureCompanion(sidebar, preview bool, width int) (AppInfo, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	if width < 280 || width > 420 {
		return AppInfo{}, apperrors.New(apperrors.InvalidSidebarWidth)
	}
	old := s.settings.Snapshot()
	s.settings.SetCompanion(sidebar, preview, width)
	if err := s.settings.Save(); err != nil {
		s.settings.SetCompanion(old.SidebarEnabled, old.PreviewEnabled, old.SidebarWidth)
		return AppInfo{}, err
	}
	return s.Info(), nil
}

func (s *Service) ConfigureHold(enabled bool, key string) (AppInfo, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	if !settings.ValidHoldKey(key) {
		return AppInfo{}, apperrors.New(apperrors.InvalidHoldKey)
	}
	old := s.settings.Snapshot()
	s.settings.SetHold(enabled, key)
	if err := s.settings.Save(); err != nil {
		s.settings.SetHold(old.HoldEnabled, old.HoldKey)
		return AppInfo{}, err
	}
	return s.Info(), nil
}

func (s *Service) ConfigureShortcut(key string) (AppInfo, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	key, err := settings.NormalizeShortcut(key)
	if err != nil {
		return AppInfo{}, err
	}
	old := s.settings.Snapshot()
	s.settings.SetShortcut(key)
	if err := s.settings.Save(); err != nil {
		s.settings.SetShortcut(old.Shortcut)
		return AppInfo{}, err
	}
	return s.Info(), nil
}

func (s *Service) SetOverlayPinned(pinned bool) (bool, error) {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	old := s.settings.Snapshot().Pinned
	s.settings.SetPinned(pinned)
	if err := s.settings.Save(); err != nil {
		s.settings.SetPinned(old)
		return old, err
	}
	return pinned, nil
}

// Geometry uses Electron DIP coordinates, including negative monitor positions.
func (r *Runtime) SaveWindowBounds(main bool, rect settings.Rect) error {
	if rect.Width < 100 || rect.Height < 100 || rect.Width > 16384 || rect.Height > 16384 || rect.X < -100000 || rect.X > 100000 || rect.Y < -100000 || rect.Y > 100000 {
		return apperrors.New(apperrors.InvalidResponse)
	}
	settingsMu.Lock()
	defer settingsMu.Unlock()
	old := r.Settings.Snapshot().Overlay
	if main {
		old = r.Settings.Snapshot().Main
	}
	r.Settings.SetBounds(main, rect)
	if err := r.Settings.Save(); err != nil {
		r.Settings.SetBounds(main, old)
		return err
	}
	return nil
}
