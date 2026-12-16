package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/notify"
)

// Global setting keys (stored in the settings key-value table; no dedicated table needed).
const (
	// settingNotifyEnabled is the global notification kill switch. Enabled by default:
	// it is intended for one-click silencing during maintenance rather than feature
	// activation -- the actual activation condition is whether any channel is configured.
	settingNotifyEnabled = "notify_enabled"
	// settingNotifyPublicBaseURL is the external base URL used to build finding detail
	// backlinks (e.g. https://artex.example.com). If left empty, messages omit the
	// backlink button. Since the project has no reusable external URL setting, one is
	// added here.
	settingNotifyPublicBaseURL = "notify_public_base_url"
	// settingNotifyDigestMinutes is the interval (in minutes) for digest mode.
	settingNotifyDigestMinutes = "notify_digest_interval_min"
)

const (
	// notifyTick is the delivery engine polling interval. 3 seconds is the upper bound
	// on real-time responsiveness and the primary source of latency between a finding
	// being persisted and the message reaching IM.
	notifyTick = 3 * time.Second
	// notifyLease is the lease duration when claiming deliveries. It must be significantly
	// larger than the worst-case duration of a single delivery (the notify package's HTTP
	// client timeout is 15 seconds), otherwise two dispatchers could deliver the same row
	// concurrently.
	notifyLease = 3 * time.Minute
	// notifyFanOutPerTick caps the number of events fanned out per tick, preventing a
	// newly enabled channel from expanding the entire historical backlog into delivery
	// tasks all at once.
	notifyFanOutPerTick = 200
	// notifyDefaultDigestMinutes is the default digest interval.
	notifyDefaultDigestMinutes = 30
	// notifyUnlimitedBurstPerTick is the per-tick delivery cap when a channel has no rate
	// limit configured. It prevents an unthrottled channel combined with a scan producing
	// thousands of findings from stalling a single tick loop for a long time.
	notifyUnlimitedBurstPerTick = 50
	// notifyMaxSendsPerChannelPerTick is the maximum number of deliveries sent per channel
	// per tick.
	//
	// This cap is derived backward from the **lease duration**: claimed rows receive a
	// lease (notifyLease = 3 minutes). If a single tick sends so many items serially that
	// worst-case duration exceeds the lease, the lease expires before the last few items
	// finish sending. Inside a single process this does not matter (Run executes serially
	// in one goroutine so ticks do not re-enter), but when **two processes share the same
	// database**, the peer will reclaim lease-expired rows and send duplicates, double-increment
	// attempts, and mark rows failed while the original process is still sending.
	//
	// Value choice: 3-minute lease / 30-second per-send timeout = 6 uses the entire lease
	// with zero headroom, so 6 is unsafe; choosing 5 gives a worst-case 150 seconds with
	// 30 seconds of headroom. This invariant is enforced by TestNotifyTickBudgetFitsWithinLease --
	// changing any of notifyLease, notifySendTimeout, or this constant will break that assertion.
	notifyMaxSendsPerChannelPerTick = 5
	// notifySendTimeout is the timeout for a single delivery attempt. It also constrains
	// the constant above; their product must not exceed notifyLease (see
	// TestNotifyTickBudgetFitsWithinLease).
	notifySendTimeout = 30 * time.Second
)

// notifyBackoff is the retry backoff schedule indexed by attempt count.
// 3 total attempts (including the initial try) matches db.MaxNotifyAttempts; both must
// be updated together.
var notifyBackoff = []time.Duration{
	time.Second,
	5 * time.Second,
	30 * time.Second,
}

// Notifier is the delivery engine for finding notifications.
//
// It runs alongside Scheduler as an independent goroutine (see server.New). It
// intentionally does not share Scheduler's tick: notification latency requirements
// (3 seconds) differ from trigger cadence, and failures in one must not affect the
// other -- stalled notifications should never block agent triggers.
type Notifier struct {
	s  *Server
	pg *db.DB

	// mu guards buckets. Channel count is small and contention is low, so a single mutex
	// is sufficient and finer-grained locking is unnecessary.
	mu      sync.Mutex
	buckets map[int64]*notifyBucket
}

// notifyBucket is a per-channel token bucket.
//
// A token bucket is used instead of a fixed-window "count per minute then reset" counter
// because fixed windows have bad boundary effects: sending 20 messages at the end of a
// window and 20 more at the start of the next looks like 40 messages in one second to the
// downstream platform and triggers rate limiting. A token bucket refills at a steady rate
// and naturally avoids such bursts.
type notifyBucket struct {
	tokens   float64
	lastFill time.Time
}

func newNotifier(s *Server) *Notifier {
	return &Notifier{s: s, pg: s.m.pg, buckets: map[int64]*notifyBucket{}}
}

// Run loops until ctx is canceled. Started once by server.New.
func (n *Notifier) Run(ctx context.Context) {
	if n.pg == nil {
		return
	}
	t := time.NewTicker(notifyTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			n.step(ctx)
		}
	}
}

// step runs one tick: first fan out new events, then deliver due tasks.
//
// Any failure is only logged and never aborts the loop -- notification subsystem errors
// must never escalate into process-level failures. Each tick is independent and retries
// naturally on the next cycle.
func (n *Notifier) step(ctx context.Context) {
	if !n.enabled() {
		return
	}
	if _, _, err := n.pg.FanOutPendingEvents(ctx, notifyFanOutPerTick); err != nil {
		log.Printf("[notify] failed to fan out events: %v", err)
		return
	}
	channels, err := n.pg.ListNotificationChannels(ctx)
	if err != nil {
		log.Printf("[notify] failed to list channels: %v", err)
		return
	}
	baseURL := n.publicBaseURL()
	for _, ch := range channels {
		if !ch.IsEnabled() {
			continue
		}
		// The token bucket is denominated in **messages** (equivalent to HTTP requests),
		// not findings. In realtime mode the two are identical (one finding per message);
		// in digest mode an entire batch of findings is combined into one message, so it
		// consumes only one token.
		//
		// Both modes check the token bucket before claiming deliveries -- never reverse
		// this order, otherwise rate-limited deliveries would already have incremented
		// their retry count.
		now := time.Now()
		if ch.Mode == db.NotifyModeDigest {
			tokens, claimLimit := digestTickPlan()
			if n.takeTokens(ch.ID, ch.RatePerMin, tokens, now) <= 0 {
				continue
			}
			n.stepDigest(ctx, ch, claimLimit, baseURL)
			continue
		}
		allow := n.takeTokens(ch.ID, ch.RatePerMin, notifyMaxSendsPerChannelPerTick, now)
		if allow <= 0 {
			continue
		}
		n.stepRealtime(ctx, ch, allow, baseURL)
	}
}

// digestTickPlan returns the token cost and batch size upper bound for a digest channel
// on a single tick.
//
// The two return values have **different units**, which is why they are isolated in this
// helper:
//
//   - tokens is the message count. A batch of findings is combined into a single message
//     and sent in one HTTP request, so this is always 1. rate_per_min therefore still
//     applies to digest channels (at most that many digest messages per minute).
//   - claimLimit is the maximum number of findings packed into that batch. It is bounded
//     only by memory limits and is unrelated to the request budget.
//
// Previously, to make rate_per_min apply to digest channels, the per-tick request budget
// (notifyMaxSendsPerChannelPerTick, derived from the lease) was passed directly as the
// batch size. As a result, a channel with rate_per_min=20 refilled only 1 token per
// 3-second tick, so each digest message held only 1 finding -- digest degraded into
// "realtime notifications with digest wording", sending a stream of "1 new finding in the
// last 30 minutes" while db.MaxDigestBatchSize was never reachable.
//
// That symptom is easy to miss in end-to-end tests (existing tests pass a large limit
// directly to stepDigest, bypassing step's budget calculation), so this decision is
// pinned here by TestDigestTickPlanDecouplesBatchSizeFromSendBudget.
func digestTickPlan() (tokens, claimLimit int) {
	return 1, db.MaxDigestBatchSize
}

// stepRealtime claims and delivers realtime tasks for a channel, one finding per message.
func (n *Notifier) stepRealtime(ctx context.Context, ch *db.NotificationChannel, allow int, baseURL string) {
	deliveries, err := n.pg.ClaimRealtimeDeliveries(ctx, ch.ID, allow, notifyLease)
	if err != nil {
		log.Printf("[notify] failed to claim realtime deliveries channel=%d: %v", ch.ID, err)
		return
	}
	if len(deliveries) == 0 {
		return
	}
	channel, cfg, ok := n.adapt(ch)
	if !ok {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), fmt.Sprintf("channel kind %q is not registered", ch.Kind))
		return
	}
	for _, dl := range deliveries {
		msg, err := n.renderSingle(ctx, dl, baseURL)
		if err != nil {
			// Rendering failure is a local data issue; retrying will not fix it.
			_ = n.pg.FailDeliveries(ctx, []int64{dl.ID}, err.Error())
			continue
		}
		n.send(ctx, channel, cfg, msg, []*db.NotificationDelivery{dl})
	}
}

// stepDigest aggregates pending deliveries for a channel into one message when a batch is due.
func (n *Notifier) stepDigest(ctx context.Context, ch *db.NotificationChannel, allow int, baseURL string) {
	window := n.digestInterval()
	due, err := n.pg.DigestBatchDue(ctx, ch.ID, window)
	if err != nil {
		log.Printf("[notify] failed to check digest batch due channel=%d: %v", ch.ID, err)
		return
	}
	if !due {
		return
	}
	deliveries, err := n.pg.ClaimDigestBatch(ctx, ch.ID, allow, notifyLease)
	if err != nil {
		log.Printf("[notify] failed to claim digest batch channel=%d: %v", ch.ID, err)
		return
	}
	if len(deliveries) == 0 {
		return
	}
	channel, cfg, ok := n.adapt(ch)
	if !ok {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), fmt.Sprintf("channel kind %q is not registered", ch.Kind))
		return
	}
	msg, included, err := n.renderBatch(ctx, deliveries, baseURL, int(window.Minutes()))
	if err != nil {
		_ = n.pg.FailDeliveries(ctx, deliveryIDs(deliveries), err.Error())
		return
	}
	// Deliveries whose snapshots were corrupt and excluded from the message must be
	// explicitly marked failed. Otherwise they remain outside `included` -- neither in
	// the message nor in the failed list -- so when sending succeeds they would be missed
	// by batch status updates and stay in `sending` forever until lease expiry triggers
	// repeated re-claims.
	if skipped := excludeDeliveries(deliveries, included); len(skipped) > 0 {
		reason := "event snapshot could not be parsed; finding cannot be rendered into a message"
		if fErr := n.pg.FailDeliveries(ctx, deliveryIDs(skipped), reason); fErr != nil {
			log.Printf("[notify] failed to mark corrupt-snapshot deliveries as failed channel=%s ids=%v: %v", ch.Kind, deliveryIDs(skipped), fErr)
		}
		log.Printf("[notify] skipped %d deliveries with unparseable snapshots channel=%d", len(skipped), ch.ID)
	}
	// Pass only the deliveries actually included in the message to send: included[i]
	// strictly corresponds to msg.Items[i], which send relies on to map "channel reported
	// fitting the first K items" back to the exact delivery rows.
	n.send(ctx, channel, cfg, msg, included)
}

// send delivers a message and transitions delivery states based on the outcome.
//
// Deliveries in the same batch (potentially dozens in digest mode) share one send result:
// either delivered or retried together. Partial per-item retries are not done because a
// digest is a single message and resending a subset would break batch semantics.
//
// The only exception is **truncation due to channel length limits**: if the channel
// reports that only the first K items fit, items from K+1 onward must be deferred to the
// next batch rather than marked sent. Otherwise truncated findings would disappear --
// neither in the message nor in the failed list.
func (n *Notifier) send(ctx context.Context, channel notify.Channel, cfg map[string]any, msg notify.Message, deliveries []*db.NotificationDelivery) {
	// Bound a single send so one stalled channel cannot block all remaining channels in this tick.
	sendCtx, cancel := context.WithTimeout(ctx, notifySendTimeout)
	defer cancel()
	delivered, err := channel.Send(sendCtx, cfg, msg)
	if err == nil && delivered > 0 {
		if delivered > len(deliveries) {
			// The channel should never report more delivered items than were sent; if it
			// happens, the rendering layer miscounted. Treat all as delivered and log the
			// anomaly rather than corrupting records.
			log.Printf("[notify] channel reported %d delivered items exceeding batch size %d channel=%s; treating all as delivered",
				delivered, len(deliveries), channel.Kind())
			delivered = len(deliveries)
		}
		sent, rest := deliveries[:delivered], deliveries[delivered:]
		if err := n.pg.MarkDeliveriesSent(ctx, deliveryIDs(sent)); err != nil {
			log.Printf("[notify] failed to mark deliveries sent channel=%s ids=%v: %v", channel.Kind(), deliveryIDs(sent), err)
		}
		if len(rest) > 0 {
			// This message hit the channel length limit: re-queue the remainder immediately
			// for the next tick. Use DeferDeliveries instead of RescheduleDeliveries -- this
			// is not a failure and must not consume retry budget (claiming optimistically
			// incremented attempts by 1, which DeferDeliveries rolls back).
			if err := n.pg.DeferDeliveries(ctx, deliveryIDs(rest),
				fmt.Sprintf("message reached channel length limit; delivered first %d items, remaining deferred to next batch", delivered)); err != nil {
				log.Printf("[notify] failed to defer remaining deliveries channel=%s ids=%v: %v", channel.Kind(), deliveryIDs(rest), err)
			}
		}
		return
	}
	if err == nil {
		// Channel returned neither an error nor a positive delivered count. Treat as failure
		// (with backoff) so the delivery is not reclaimed indefinitely without ever resolving.
		err = fmt.Errorf("channel did not report delivered count (delivered=%d)", delivered)
	}

	// Failure handling is decided **per delivery**, not by the batch's maximum attempt count.
	//
	// Previously `if maxAttempts(deliveries) >= MaxNotifyAttempts` failed the entire batch,
	// but items in a batch can have different attempt counts: an older delivery already
	// retried twice (attempts=2) would drag brand-new deliveries (attempts=1) into failed --
	// permanently dropping new findings without a single retry, contradicting the goal of
	// preventing stale rows from dragging down fresh ones.
	permanent := notify.IsPermanent(err)
	var failIDs, exhaustedIDs []int64
	byDelay := map[time.Duration][]int64{}
	for _, dl := range deliveries {
		switch {
		case permanent:
			failIDs = append(failIDs, dl.ID)
		case dl.Attempts >= db.MaxNotifyAttempts:
			exhaustedIDs = append(exhaustedIDs, dl.ID)
		default:
			delay := notifyBackoff[min(dl.Attempts, len(notifyBackoff)-1)]
			byDelay[delay] = append(byDelay[delay], dl.ID)
		}
	}

	if len(failIDs) > 0 {
		if fErr := n.pg.FailDeliveries(ctx, failIDs, err.Error()); fErr != nil {
			log.Printf("[notify] failed to mark deliveries failed channel=%s ids=%v: %v", channel.Kind(), failIDs, fErr)
		}
	}
	if len(exhaustedIDs) > 0 {
		reason := fmt.Sprintf("still failing after %d retries: %s", db.MaxNotifyAttempts, err)
		if fErr := n.pg.FailDeliveries(ctx, exhaustedIDs, reason); fErr != nil {
			log.Printf("[notify] failed to mark deliveries failed channel=%s ids=%v: %v", channel.Kind(), exhaustedIDs, fErr)
		}
	}
	// Group reschedules by delay: there are only 3 backoff tiers, so group count is tiny
	// and we avoid issuing one UPDATE per row (which would cause 500 round-trips for a
	// 500-item batch).
	for delay, group := range byDelay {
		if rErr := n.pg.RescheduleDeliveries(ctx, group, delay, err.Error()); rErr != nil {
			log.Printf("[notify] failed to reschedule deliveries channel=%s ids=%v: %v", channel.Kind(), group, rErr)
		}
	}
	if len(failIDs)+len(exhaustedIDs) > 0 {
		log.Printf("[notify] delivery failed channel=%d kind=%s permanent=%d exhausted=%d retry_groups=%d: %s",
			deliveries[0].ChannelID, channel.Kind(), len(failIDs), len(exhaustedIDs), len(byDelay), err)
	}
}

// excludeDeliveries returns the elements of all that are not in keep (compared by pointer
// identity). Used to identify deliveries that were omitted from the message -- they must
// be explicitly handled rather than left in limbo.
func excludeDeliveries(all, keep []*db.NotificationDelivery) []*db.NotificationDelivery {
	inKeep := make(map[*db.NotificationDelivery]bool, len(keep))
	for _, dl := range keep {
		inKeep[dl] = true
	}
	var out []*db.NotificationDelivery
	for _, dl := range all {
		if !inKeep[dl] {
			out = append(out, dl)
		}
	}
	return out
}

// adapt looks up the channel implementation and parses its config.
// Returning ok=false means the kind is unregistered, so deliveries should fail immediately
// rather than retry forever.
func (n *Notifier) adapt(ch *db.NotificationChannel) (notify.Channel, map[string]any, bool) {
	channel, ok := notify.Get(ch.Kind)
	if !ok {
		return nil, nil, false
	}
	var cfg map[string]any
	if len(ch.Config) > 0 {
		// On config parse error, fall back to an empty map: the channel's own Validate
		// reports which field is missing, which is more actionable for users than a raw
		// JSON syntax error.
		_ = json.Unmarshal(ch.Config, &cfg)
	}
	if cfg == nil {
		cfg = map[string]any{}
	}
	return channel, cfg, true
}

// renderSingle renders a single-finding notification message.
func (n *Notifier) renderSingle(ctx context.Context, dl *db.NotificationDelivery, baseURL string) (notify.Message, error) {
	snap, err := parseSnapshot(dl)
	if err != nil {
		return notify.Message{}, err
	}
	item, err := n.itemFor(ctx, snap, baseURL)
	if err != nil {
		return notify.Message{}, err
	}
	return notify.Message{Items: []notify.Item{item}, HomeURL: baseURL}, nil
}

// renderBatch renders a digest message. Snapshots are parsed one by one -- a single
// corrupt entry is skipped rather than failing the whole digest batch.
//
// The returned `included` slice has a **strict 1-to-1 correspondence** with `msg.Items`
// (delivery i <-> item i). This invariant is mandatory: callers mark the first K
// deliveries sent based on the channel reporting that the first K items fit. If a corrupt
// snapshot were skipped without removing its delivery from `included`, indices would
// shift -- a broken entry would be marked sent while a valid entry would be treated as
// unsent. Corrupt entries are explicitly marked failed by the caller (see stepDigest).
func (n *Notifier) renderBatch(ctx context.Context, deliveries []*db.NotificationDelivery, baseURL string, windowMinutes int) (notify.Message, []*db.NotificationDelivery, error) {
	items := make([]notify.Item, 0, len(deliveries))
	included := make([]*db.NotificationDelivery, 0, len(deliveries))
	for _, dl := range deliveries {
		snap, err := parseSnapshot(dl)
		if err != nil {
			// Corrupt snapshots are excluded from both the message and `included` -- the
			// caller handles them (explicitly marking them failed rather than letting them
			// slip through as sent).
			log.Printf("[notify] skipping unparseable snapshot in digest batch delivery=%d: %v", dl.ID, err)
			continue
		}
		item, err := n.itemFor(ctx, snap, baseURL)
		if err != nil {
			return notify.Message{}, nil, err
		}
		items = append(items, item)
		included = append(included, dl)
	}
	if len(items) == 0 {
		return notify.Message{}, nil, fmt.Errorf("all %d deliveries in digest batch failed to parse", len(deliveries))
	}
	return notify.Message{
		Items:         items,
		Batch:         true,
		WindowMinutes: windowMinutes,
		HomeURL:       baseURL,
	}, included, nil
}

// itemFor renders an event snapshot into a notification item, resolving asset names and
// the finding detail backlink.
func (n *Notifier) itemFor(ctx context.Context, snap notify.Snapshot, baseURL string) (notify.Item, error) {
	assets, err := n.pg.NotificationAssetNames(ctx, snap.AssetIDs)
	if err != nil {
		// Failure to resolve asset names must not block notification delivery: omitting
		// asset names is far better than dropping the alert entirely.
		log.Printf("[notify] failed to resolve asset names finding=%d: %v", snap.FindingID, err)
	}
	item := notify.Item{
		FindingID:  snap.FindingID,
		Name:       snap.Name,
		VulnClass:  snap.VulnClass,
		Severity:   snap.Severity,
		Summary:    snap.Summary,
		Assets:     assets,
		FromStatus: snap.FromStatus,
		ToStatus:   snap.ToStatus,
	}
	if baseURL != "" {
		// Detail page route is defined in web/src/app/(main)/function/findings/detail/page.tsx,
		// which reads the finding ID from query parameter `id`.
		item.DetailURL = fmt.Sprintf("%s/function/findings/detail?id=%d", baseURL, snap.FindingID)
	}
	return item, nil
}

// takeTokens consumes **at most want** tokens from the channel's token bucket and returns
// the number actually acquired.
//
// One token = one message (one HTTP request). Realtime mode passes however many messages
// it wants to send; digest mode sends an entire batch in one message, so it passes 1.
//
// Bucket capacity equals the channel's per-minute limit and refills at a steady rate.
// ratePerMin<=0 means unlimited, returning a finite yet generous cap so a single tick
// loop cannot be stalled by an unbounded backlog.
//
// The `want` cap is essential: without it, taking would drain the whole bucket even though
// the caller has its own per-tick cap. Excess tokens would go unused and vanish before the
// next refill -- accumulated burst capacity would be unreachable, and even ticks with zero
// pending deliveries would burn tokens.
func (n *Notifier) takeTokens(channelID int64, ratePerMin, want int, now time.Time) int {
	if want <= 0 {
		return 0
	}
	if ratePerMin <= 0 {
		return min(want, notifyUnlimitedBurstPerTick)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	b := n.buckets[channelID]
	if b == nil {
		b = &notifyBucket{tokens: float64(ratePerMin), lastFill: now}
		n.buckets[channelID] = b
	}
	// Refill based on elapsed wall time at ratePerMin/60 tokens per second.
	if elapsed := now.Sub(b.lastFill).Seconds(); elapsed > 0 {
		b.tokens = minF(float64(ratePerMin), b.tokens+elapsed*float64(ratePerMin)/60)
		b.lastFill = now
	}
	// Add a tiny epsilon before truncating to int: tokens accumulate via floating-point
	// arithmetic, so two half-refills like 0.5 + 0.5 may yield 0.9999999999, which int()
	// would truncate to 0 even though the bucket mathematically has 1 token. 1e-9 is far
	// smaller than a token and will never allow an actual deficit.
	take := min(int(b.tokens+1e-9), want)
	if take <= 0 {
		return 0
	}
	b.tokens -= float64(take)
	return take
}

// enabled reads the global notification kill switch.
func (n *Notifier) enabled() bool {
	return n.pg.GetBool(settingNotifyEnabled, true)
}

// publicBaseURL returns the external base URL for backlinks with trailing slashes trimmed.
func (n *Notifier) publicBaseURL() string {
	v, ok, err := n.pg.GetSetting(settingNotifyPublicBaseURL)
	if err != nil || !ok {
		return ""
	}
	return trimTrailingSlash(v)
}

// digestInterval returns the digest interval, falling back to the default if invalid or unset.
func (n *Notifier) digestInterval() time.Duration {
	v, ok, err := n.pg.GetSetting(settingNotifyDigestMinutes)
	if err != nil || !ok {
		return time.Duration(notifyDefaultDigestMinutes) * time.Minute
	}
	m := 0
	if _, err := fmt.Sscanf(v, "%d", &m); err != nil || m <= 0 {
		return time.Duration(notifyDefaultDigestMinutes) * time.Minute
	}
	return time.Duration(m) * time.Minute
}

// parseSnapshot parses the event snapshot attached to a delivery.
func parseSnapshot(dl *db.NotificationDelivery) (notify.Snapshot, error) {
	var snap notify.Snapshot
	if len(dl.Snapshot) == 0 {
		return snap, fmt.Errorf("event snapshot for delivery %d is empty", dl.ID)
	}
	if err := json.Unmarshal(dl.Snapshot, &snap); err != nil {
		return snap, fmt.Errorf("failed to parse event snapshot for delivery %d: %w", dl.ID, err)
	}
	if snap.Kind == "" {
		// Event kind on the event row is authoritative; the snapshot may have been written
		// by an older version.
		snap.Kind = dl.EventKind
	}
	return snap, nil
}

func deliveryIDs(deliveries []*db.NotificationDelivery) []int64 {
	out := make([]int64, 0, len(deliveries))
	for _, dl := range deliveries {
		out = append(out, dl.ID)
	}
	return out
}

func trimTrailingSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
