package trace

import (
	"context"
	"reflect"
	"runtime"
	"strings"

	"ad-network/demand/internal/app/service/auction/campaignstore"
	"ad-network/demand/internal/domain"
	"github.com/google/uuid"
)

type ctxKey struct{}

// CampaignRef is a campaign snapshot used in traces.
type CampaignRef struct {
	BitID      uint32    `json:"bit_id"`
	CampaignID uuid.UUID `json:"campaign_id"`
	Title      string    `json:"title"`
	CPM        float64   `json:"cpm"`
}

// Chance is one campaign's draw probability after the CPM floor.
type Chance struct {
	CampaignRef
	Chance float64 `json:"chance"`
}

// DroppedCampaign is one campaign rejected on a pipeline step.
type DroppedCampaign struct {
	CampaignRef
	StepCode  string `json:"step_code"`
	StepTitle string `json:"step_title"`
	Reason    string `json:"reason"`
}

// Step records one pipeline step outcome for a traced auction test run.
type Step struct {
	Code           string            `json:"code"`
	Title          string            `json:"title"`
	BeforeCount    int               `json:"before_count"`
	AfterCount     int               `json:"after_count"`
	DroppedCount   int               `json:"dropped_count"`
	TargetIn       bool              `json:"target_in"`
	TargetOut      bool              `json:"target_out"`
	TargetDropped  bool              `json:"target_dropped"`
	StoppedAuction bool              `json:"stopped_auction"`
	Reason         string            `json:"reason,omitempty"`
	Dropped        []DroppedCampaign `json:"dropped,omitempty"`
	Chances        []Chance          `json:"chances,omitempty"`
}

// Collector accumulates per-step trace information.
// It is attached via context ONLY on test endpoints; on the real bid path From(ctx) returns nil.
type Collector struct {
	TargetBitID      uint32
	TargetCampaignID uuid.UUID
	Steps            []Step
	Dropped          []DroppedCampaign
	Passed           []CampaignRef
	Chances          []Chance
	WinnerCampaignID *uuid.UUID
	WinnerCreativeID *uuid.UUID
	TargetPassed     bool
	pendingReason    string
	pendingDropped   []DroppedCampaign
	pendingChances   []Chance
}

// New creates a trace collector. targetBitID may be 0 for a multi-campaign auction test.
func New(targetBitID uint32, targetCampaignID uuid.UUID) *Collector {
	return &Collector{
		TargetBitID:      targetBitID,
		TargetCampaignID: targetCampaignID,
	}
}

// With attaches a collector to ctx.
func With(ctx context.Context, c *Collector) context.Context {
	if c == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, c)
}

// From returns the trace collector from ctx, or nil on the real hot path.
func From(ctx context.Context) *Collector {
	if ctx == nil {
		return nil
	}
	c, _ := ctx.Value(ctxKey{}).(*Collector)
	return c
}

// Record appends one completed step to the trace.
func (c *Collector) Record(step Step) {
	if c == nil {
		return
	}
	for i := range c.pendingDropped {
		c.pendingDropped[i].StepCode = step.Code
		c.pendingDropped[i].StepTitle = step.Title
	}
	step.Dropped = c.pendingDropped
	if step.DroppedCount < len(step.Dropped) {
		step.DroppedCount = len(step.Dropped)
	}
	c.Dropped = append(c.Dropped, step.Dropped...)
	c.pendingDropped = nil
	step.Chances = c.pendingChances
	c.pendingChances = nil
	c.Steps = append(c.Steps, step)
}

// SetReason stores the diagnostic reason produced inside the current step.
func (c *Collector) SetReason(reason string) {
	if c == nil || reason == "" {
		return
	}
	c.pendingReason = reason
}

// ClearReason clears any reason left from a previous step.
func (c *Collector) ClearReason() {
	if c == nil {
		return
	}
	c.pendingReason = ""
}

// TakeReason returns and clears the pending reason for the current step.
func (c *Collector) TakeReason() string {
	if c == nil {
		return ""
	}
	reason := c.pendingReason
	c.pendingReason = ""
	return reason
}

// Drop records that bitID left the auction on the current step.
func (c *Collector) Drop(bitID uint32, reason string) {
	if c == nil {
		return
	}
	if reason == "" {
		reason = "Кампания отсеяна"
	}
	c.pendingDropped = append(c.pendingDropped, DroppedCampaign{
		CampaignRef: RefOf(bitID),
		Reason:      reason,
	})
}

// DropAll records every bit as dropped on the current step.
func (c *Collector) DropAll(bits []uint32, reason string) {
	if c == nil {
		return
	}
	for _, bitID := range bits {
		c.Drop(bitID, reason)
	}
}

// DropMissing records bits present in before but missing from after.
func (c *Collector) DropMissing(before, after []uint32, reasonOf func(uint32) string) {
	if c == nil {
		return
	}
	kept := Index(after)
	for _, bitID := range before {
		if _, ok := kept[bitID]; ok {
			continue
		}
		reason := ""
		if reasonOf != nil {
			reason = reasonOf(bitID)
		}
		c.Drop(bitID, reason)
		if c.TargetBitID != 0 && bitID == c.TargetBitID {
			c.SetReason(reason)
		}
	}
}

// SetPassed stores campaigns that cleared filters (typically after the CPM floor).
func (c *Collector) SetPassed(bits []uint32) {
	if c == nil {
		return
	}
	passed := make([]CampaignRef, 0, len(bits))
	for _, bitID := range bits {
		passed = append(passed, RefOf(bitID))
	}
	c.Passed = passed
}

// SetChances stores the weighted draw probabilities. Called only on the traced path.
func (c *Collector) SetChances(chances []Chance) {
	if c == nil {
		return
	}
	c.Chances = chances
	c.pendingChances = chances
}

// SetWinner records the winning campaign and creative IDs.
func (c *Collector) SetWinner(campaignID, creativeID uuid.UUID) {
	if c == nil {
		return
	}
	cid := campaignID
	crid := creativeID
	c.WinnerCampaignID = &cid
	c.WinnerCreativeID = &crid
}

// RefOf builds a campaign snapshot from the in-memory store.
func RefOf(bitID uint32) CampaignRef {
	camp, ok := campaignstore.Get(bitID)
	if !ok {
		return CampaignRef{BitID: bitID}
	}
	return CampaignRef{
		BitID:      bitID,
		CampaignID: camp.ID,
		Title:      camp.Title,
		CPM:        camp.CPM,
	}
}

// Index returns a set of bit IDs.
func Index(bits []uint32) map[uint32]struct{} {
	out := make(map[uint32]struct{}, len(bits))
	for _, bitID := range bits {
		out[bitID] = struct{}{}
	}
	return out
}

// Contains reports whether bitID is present in bits.
func Contains(bits []uint32, bitID uint32) bool {
	if bitID == 0 {
		return false
	}
	for _, b := range bits {
		if b == bitID {
			return true
		}
	}
	return false
}

// StatusLabel returns a Russian label for a domain.Status.
func StatusLabel(status domain.Status) string {
	switch status {
	case domain.StatusActive:
		return "active (активен)"
	case domain.StatusInactive:
		return "inactive (выключен)"
	case domain.StatusBlocked:
		return "blocked (заблокирован)"
	case domain.StatusDeleted:
		return "deleted (удалён)"
	case domain.StatusModerated:
		return "moderated (на модерации)"
	default:
		return "неизвестно"
	}
}

// StepMeta extracts a stable code and Russian title from a pipeline step function.
// Called ONLY on the traced path, never on the hot path.
func StepMeta(fn any) (code, title string) {
	if fn == nil {
		return "step", "Шаг"
	}
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func {
		return "step", "Шаг"
	}
	pc := runtime.FuncForPC(v.Pointer())
	if pc == nil {
		return "step", "Шаг"
	}
	name := pc.Name()
	if idx := strings.LastIndexByte(name, '.'); idx >= 0 {
		name = name[idx+1:]
	}
	switch name {
	case "CheckAuctionCategories":
		return "check_auction_categories", "Категории аукциона"
	case "CheckSource":
		return "check_source", "Источник трафика"
	case "FilterRequestTargets":
		return "filter_targets", "Таргеты кампаний"
	case "Whitelist":
		return "whitelist", "Вайтлисты"
	case "Blacklist":
		return "blacklist", "Блеклисты"
	case "FilterCampaigns":
		return "filter_campaigns", "Статус и категории кампании"
	case "FilterCreatives":
		return "filter_creatives", "Подбор креативов"
	case "FilterCPM":
		return "filter_cpm", "Минимальная ставка"
	case "Draw":
		return "draw", "Выпадение по CPM"
	case "BuildBid":
		return "build_bid", "Сборка ставки"
	default:
		return name, name
	}
}
