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

// CampaignRef — снимок кампании для трассировки.
type CampaignRef struct {
	BitID      uint32    `json:"bit_id"`
	CampaignID uuid.UUID `json:"campaign_id"`
	Title      string    `json:"title"`
	CPM        float64   `json:"cpm"`
	BidCPM     float64   `json:"bid_cpm"`
}

// Chance — вероятность выпадения кампании после порога CPM.
type Chance struct {
	CampaignRef
	Chance float64 `json:"chance"`
}

// DroppedCampaign — кампания, отвергнутая на шаге пайплайна.
type DroppedCampaign struct {
	CampaignRef
	StepCode  string `json:"step_code"`
	StepTitle string `json:"step_title"`
	Reason    string `json:"reason"`
}

// Step — исход одного шага пайплайна в тестовом прогоне аукциона с трассировкой.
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

// Collector копит сведения трассировки по шагам.
// В контекст кладётся ТОЛЬКО на тестовых эндпоинтах; на настоящем bid path From(ctx) возвращает nil.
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
	bidCPM           map[uint32]float64
}

// New создаёт коллектор трассировки. targetBitID может быть 0 для теста аукциона с несколькими кампаниями.
func New(targetBitID uint32, targetCampaignID uuid.UUID) *Collector {
	return &Collector{
		TargetBitID:      targetBitID,
		TargetCampaignID: targetCampaignID,
	}
}

// With кладёт коллектор в ctx.
func With(ctx context.Context, c *Collector) context.Context {
	if c == nil {
		return ctx
	}
	return context.WithValue(ctx, ctxKey{}, c)
}

// From возвращает коллектор трассировки из ctx или nil на настоящем горячем пути.
func From(ctx context.Context) *Collector {
	if ctx == nil {
		return nil
	}
	c, _ := ctx.Value(ctxKey{}).(*Collector)
	return c
}

// Record добавляет один завершённый шаг в трассировку.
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

// SetReason сохраняет диагностическую причину текущего шага.
func (c *Collector) SetReason(reason string) {
	if c == nil || reason == "" {
		return
	}
	c.pendingReason = reason
}

// ClearReason сбрасывает причину, оставшуюся с прошлого шага.
func (c *Collector) ClearReason() {
	if c == nil {
		return
	}
	c.pendingReason = ""
}

// TakeReason возвращает и сбрасывает отложенную причину текущего шага.
func (c *Collector) TakeReason() string {
	if c == nil {
		return ""
	}
	reason := c.pendingReason
	c.pendingReason = ""
	return reason
}

// Drop записывает, что bitID выбыл из аукциона на текущем шаге.
func (c *Collector) Drop(bitID uint32, reason string) {
	if c == nil {
		return
	}
	if reason == "" {
		reason = "Кампания отсеяна"
	}
	c.pendingDropped = append(c.pendingDropped, DroppedCampaign{
		CampaignRef: c.withBid(RefOf(bitID)),
		Reason:      reason,
	})
}

// NoteBid запоминает ставку запроса, с которой кампания вошла в порог и розыгрыш.
func (c *Collector) NoteBid(bitID uint32, price float64) {
	if c == nil {
		return
	}
	if c.bidCPM == nil {
		c.bidCPM = map[uint32]float64{}
	}
	c.bidCPM[bitID] = price
}

func (c *Collector) withBid(ref CampaignRef) CampaignRef {
	if c != nil && c.bidCPM != nil {
		if price, ok := c.bidCPM[ref.BitID]; ok {
			ref.BidCPM = price
			return ref
		}
	}
	ref.BidCPM = ref.CPM
	return ref
}

// DropAll записывает каждый бит как выбывший на текущем шаге.
func (c *Collector) DropAll(bits []uint32, reason string) {
	if c == nil {
		return
	}
	for _, bitID := range bits {
		c.Drop(bitID, reason)
	}
}

// DropMissing записывает биты, которые были в before и пропали в after.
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

// SetPassed сохраняет кампании, прошедшие фильтры (обычно после порога CPM).
func (c *Collector) SetPassed(bits []uint32) {
	if c == nil {
		return
	}
	passed := make([]CampaignRef, 0, len(bits))
	for _, bitID := range bits {
		passed = append(passed, c.withBid(RefOf(bitID)))
	}
	c.Passed = passed
}

// SetChances сохраняет взвешенные вероятности выпадения. Вызывается только на пути с трассировкой.
func (c *Collector) SetChances(chances []Chance) {
	if c == nil {
		return
	}
	for i := range chances {
		chances[i].CampaignRef = c.withBid(chances[i].CampaignRef)
	}
	c.Chances = chances
	c.pendingChances = chances
}

// SetWinner записывает id победившей кампании и креатива.
func (c *Collector) SetWinner(campaignID, creativeID uuid.UUID) {
	if c == nil {
		return
	}
	cid := campaignID
	crid := creativeID
	c.WinnerCampaignID = &cid
	c.WinnerCreativeID = &crid
}

// RefOf собирает снимок кампании из хранилища в памяти.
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

// Index возвращает множество bit id.
func Index(bits []uint32) map[uint32]struct{} {
	out := make(map[uint32]struct{}, len(bits))
	for _, bitID := range bits {
		out[bitID] = struct{}{}
	}
	return out
}

// Contains сообщает, есть ли bitID в bits.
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

// StatusLabel возвращает русскую подпись для domain.Status.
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

// StepMeta достаёт стабильный код и русский заголовок из функции шага пайплайна.
// Вызывается ТОЛЬКО на пути с трассировкой, не на горячем пути.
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
	case "CheckWSeat":
		return "check_wseat", "Вайтлист seat"
	case "CheckBSeat":
		return "check_bseat", "Блеклист seat"
	case "FilterCreatives":
		return "filter_creatives", "Подбор креативов"
	case "FilterCPM":
		return "filter_cpm", "Минимальная ставка"
	case "Draw":
		return "draw", "Выпадение кампании"
	case "BuildBid":
		return "build_bid", "Сборка ставки"
	default:
		return name, name
	}
}
