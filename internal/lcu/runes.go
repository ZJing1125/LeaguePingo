package lcu

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"leaguepingo/frontend/src/assets/game/analysis"
	"leaguepingo/internal/apperrors"
	"leaguepingo/internal/core"
)

const (
	pagesPath       = "/lol-perks/v1/pages"
	inventoryPath   = "/lol-perks/v1/inventory"
	currentPagePath = "/lol-perks/v1/currentpage"
	pagePrefix      = "LeaguePingo"
)

func runeEndpoint(method, path string) bool {
	switch path {
	case pagesPath:
		return method == http.MethodGet || method == http.MethodPost
	case inventoryPath:
		return method == http.MethodGet
	case currentPagePath:
		return method == http.MethodGet || method == http.MethodPut
	}
	tail, ok := strings.CutPrefix(path, pagesPath+"/")
	id, err := strconv.ParseInt(tail, 10, 64)
	return ok && err == nil && id > 0 && strconv.FormatInt(id, 10) == tail && (method == http.MethodPut || method == http.MethodDelete)
}

type RunePageSpec struct {
	PrimaryStyleID  int    `json:"primaryStyleId"`
	SubStyleID      int    `json:"subStyleId"`
	SelectedPerkIDs [9]int `json:"selectedPerkIds"`
}

type runeSlot struct{ style, row int }

var runeSlots = func() map[int]runeSlot {
	var trees []struct {
		ID    int
		Slots []struct{ Runes []struct{ ID int } }
	}
	if err := json.Unmarshal([]byte(analysis.RunesJSON), &trees); err != nil {
		panic(err)
	}
	slots := make(map[int]runeSlot)
	for _, tree := range trees {
		for row, slot := range tree.Slots {
			for _, r := range slot.Runes {
				slots[r.ID] = runeSlot{tree.ID, row}
			}
		}
	}
	return slots
}()

func ParseRunePage(ids []int) (RunePageSpec, error) {
	invalid := apperrors.New(apperrors.InvalidRunes)
	if len(ids) != 9 {
		return RunePageSpec{}, invalid
	}
	primary, secondary := runeSlots[ids[0]].style, runeSlots[ids[4]].style
	if primary == 0 || secondary == 0 || primary == secondary {
		return RunePageSpec{}, invalid
	}
	// One rune per row also excludes duplicate IDs. Stat shards are independent
	// slots and may legitimately repeat (e.g. two adaptive force shards).
	var used [2][4]bool
	for i, id := range ids[:6] {
		slot := runeSlots[id]
		tree, style := 0, primary
		if i >= 4 {
			tree, style = 1, secondary
		}
		if slot.style != style || slot.row >= 4 || (tree == 1 && slot.row == 0) || used[tree][slot.row] {
			return RunePageSpec{}, invalid
		}
		used[tree][slot.row] = true
	}
	for _, id := range ids[6:] {
		if id < 5001 || id > 5013 {
			return RunePageSpec{}, invalid
		}
	}
	return RunePageSpec{primary, secondary, [9]int(ids)}, nil
}

type runePage struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Editable  bool   `json:"isEditable"`
	Deletable bool   `json:"isDeletable"`
}

func (p runePage) assistant() bool {
	return p.ID > 0 && p.Editable && p.Deletable && strings.HasPrefix(p.Name, pagePrefix)
}

func (c *Client) runePages(ctx context.Context) ([]runePage, error) {
	data, err := c.Get(ctx, pagesPath)
	if err != nil {
		return nil, err
	}
	var pages []runePage
	if json.Unmarshal(data, &pages) != nil || pages == nil {
		return nil, apperrors.New(apperrors.InvalidResponse)
	}
	return pages, nil
}

func (c *Client) checkPageSpace(ctx context.Context, used int) error {
	data, err := c.Get(ctx, inventoryPath)
	if err != nil {
		return err
	}
	var inventory struct {
		Owned *int `json:"ownedPageCount"`
	}
	if json.Unmarshal(data, &inventory) != nil || inventory.Owned == nil {
		return apperrors.New(apperrors.InvalidResponse)
	}
	if used >= *inventory.Owned {
		return apperrors.New(apperrors.RunePagesFull)
	}
	return nil
}

// ApplyGuideRunes only mutates the dedicated page. The caller checks the
// current selection again before each write, including after a slow read.
func (c *Client) ApplyGuideRunes(ctx context.Context, hero string, ids []int, current func() bool) (string, error) {
	spec, err := ParseRunePage(ids)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, httpTimeout)
	defer cancel()
	name := []rune(pagePrefix)
	if hero != "" {
		name = append(name, []rune(" · "+hero)...)
	}
	page := struct {
		RunePageSpec
		Name    string `json:"name"`
		Current bool   `json:"current"`
	}{spec, string(name[:min(25, len(name))]), true}
	body, err := json.Marshal(page)
	if err != nil {
		return "", apperrors.New(apperrors.InvalidRunes)
	}
	pages, err := c.runePages(ctx)
	if err != nil {
		return "", err
	}
	used := 0
	var target runePage
	for _, p := range pages {
		if p.assistant() {
			target = p
			break
		}
		if p.Editable {
			used++
		}
	}
	if target.ID == 0 {
		if err = c.checkPageSpace(ctx, used); err != nil {
			return "", err
		}
	}
	id := target.ID
	if id != 0 {
		if !current() {
			return "", apperrors.New(apperrors.StaleData)
		}
		path := pagesPath + "/" + strconv.FormatInt(id, 10)
		_, err = c.request(ctx, http.MethodPut, path, body)
		if status := apperrors.Status(err); status == 404 || status == 405 {
			err = c.removeAssistantPage(ctx, target, current)
			id = 0
		}
		if err != nil {
			return "", err
		}
	}
	if id == 0 {
		if !current() {
			return "", apperrors.New(apperrors.StaleData)
		}
		id, err = c.createRunePage(ctx, page.Name, body)
		if err != nil {
			return "", err
		}
	}
	if !current() {
		return page.Name, apperrors.New(apperrors.RunePageNotSelected)
	}
	if _, err = c.request(ctx, http.MethodPut, currentPagePath, []byte(strconv.FormatInt(id, 10))); err != nil {
		return page.Name, apperrors.New(apperrors.RunePageNotSelected)
	}
	return page.Name, nil
}

func (c *Client) removeAssistantPage(ctx context.Context, target runePage, current func() bool) error {
	pages, err := c.runePages(ctx)
	if err != nil {
		return err
	}
	for _, p := range pages {
		if p.ID != target.ID {
			continue
		}
		if !p.assistant() || p.Name != target.Name || !current() {
			return apperrors.New(apperrors.StaleData)
		}
		_, err = c.request(ctx, http.MethodDelete, pagesPath+"/"+strconv.FormatInt(p.ID, 10), nil)
		return err
	}
	return apperrors.New(apperrors.StaleData)
}

func (c *Client) createRunePage(ctx context.Context, name string, body []byte) (int64, error) {
	data, err := c.request(ctx, http.MethodPost, pagesPath, body)
	if err != nil {
		return 0, err
	}
	var page runePage
	if json.Unmarshal(data, &page) == nil && page.ID > 0 {
		return page.ID, nil
	}
	// Some versions acknowledge creation with 204 and no page payload.
	pages, err := c.runePages(ctx)
	if err == nil {
		for _, p := range pages {
			if p.assistant() && p.Name == name {
				return p.ID, nil
			}
		}
	}
	return 0, apperrors.New(apperrors.RunePageNotSelected)
}

func (c *Client) CurrentRunes(ctx context.Context) (*core.RuneCheck, error) {
	data, err := c.Get(ctx, currentPagePath)
	if err != nil {
		return nil, err
	}
	var page RunePageSpec
	if json.Unmarshal(data, &page) != nil {
		return nil, apperrors.New(apperrors.InvalidRunes)
	}
	key := page.SelectedPerkIDs[0]
	if page.PrimaryStyleID <= 0 || runeSlots[key] != (runeSlot{page.PrimaryStyleID, 0}) || page.SubStyleID == page.PrimaryStyleID {
		return nil, apperrors.New(apperrors.InvalidRunes)
	}
	switch page.SubStyleID {
	case 8000, 8100, 8200, 8300, 8400:
		return &core.RuneCheck{PrimaryStyleID: page.PrimaryStyleID, SubStyleID: page.SubStyleID, KeystoneID: key}, nil
	}
	return nil, apperrors.New(apperrors.InvalidRunes)
}
