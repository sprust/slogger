package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"slices"
	"slogger/internal/modules/watcher/internal/deps"
	"slogger/internal/modules/watcher/internal/parameters"
	"slogger/internal/modules/watcher/internal/repository/watcher_repository"
	"slogger/internal/modules/watcher/internal/repository/watcher_timeline_repository"
	"slogger/pkg/foundation/errs"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Match is the entire contract between the panel and this service: the filter of one
// watcher, as the `trace_match` column carries it.
//
// Version is read rather than assumed. A panel newer than this binary can write a shape
// this code would misread, and a filter misread is a watcher quietly counting the wrong
// traces — which nobody would notice, because the number it produces looks like a number.
type Match struct {
	Version    int      `json:"v"`
	ServiceIds []int    `json:"service_ids"`
	Types      []string `json:"types"`
	Tags       []string `json:"tags"`
	Statuses   []string `json:"statuses"`
}

type compiledWatcher struct {
	id    int
	match Match
}

const (
	// BucketSize is the resolution of a watcher's line. Everything the panel asks of it —
	// windows, baselines — is a sum of whole buckets, so this is the finest question it
	// can ever ask.
	BucketSize = 15 * time.Second

	// maxGroups caps the rollup of one bucket. The bucket's own counters stay exact when
	// it is reached; only the breakdown stops growing.
	maxGroups = 20

	// lateGrace is how long a closed bucket is held before it is written, so that a trace
	// arriving out of order joins it in memory instead of appending a second element with
	// the same timestamp.
	lateGrace = 15 * time.Second

	reloadInterval = 30 * time.Second
	flushInterval  = 15 * time.Second

	// How long a flush may take once the buckets have left memory. Long enough for a
	// slow storage, short enough that a shutdown is not held on it.
	pushTimeout = 5 * time.Second

	// The only match format this binary understands. A watcher carrying anything else is
	// skipped rather than read as if it were this one.
	supportedMatchVersion = 2
)

// matcher is one compiled filter and the watchers that share it.
//
// Watchers with identical filters collapse into one of these: the filter is evaluated per
// trace, and evaluating the same three set lookups twice for two watchers that ask the
// same question is work nobody asked for.
type matcher struct {
	watcherIds []int
	serviceIds map[int]struct{}
	types      map[string]struct{}
	tags       map[string]struct{}
	statuses   map[string]struct{}
}

// matches answers the part of the filter that the service index has not already answered.
func (m *matcher) matches(traceType string, tags []string, status string) bool {
	if len(m.statuses) > 0 {
		if _, ok := m.statuses[status]; !ok {
			return false
		}
	}

	if len(m.types) > 0 {
		if _, ok := m.types[traceType]; !ok {
			return false
		}
	}

	if len(m.tags) > 0 {
		found := false

		for _, tag := range tags {
			if _, ok := m.tags[tag]; ok {
				found = true

				break
			}
		}

		if !found {
			return false
		}
	}

	return true
}

type bucketKey struct {
	watcherId int
	at        int64
}

type groupState struct {
	serviceId int
	traceType string
	tags      []string
	count     int
	durCount  int
	durSum    float64
	durMax    float64
	traceId   string
	// traceLoggedAt is when the slowest trace started: the moment the panel has to look
	// at to find it, which for a long trace is far from the bucket it was filed in.
	traceLoggedAt time.Time
}

type bucketState struct {
	count    int
	durCount int
	durSum   float64
	durMax   float64
	groups   map[string]*groupState
}

var instance *Service
var once sync.Once

func Get() *Service {
	once.Do(func() {
		dependencies := deps.Get()

		instance = New(
			dependencies.RawWatcherRepository,
			dependencies.WatcherTimelineRepository,
		)
	})

	return instance
}

func New(rawWatchers watcher_repository.RawWatcherRepository, timelines watcher_timeline_repository.Repository) *Service {
	return &Service{
		rawWatchers: rawWatchers,
		timelines:   timelines,
		buckets:     make(map[bucketKey]*bucketState),
		skipped:     make(map[int]int),
	}
}

// Service counts traces into the lines of the watchers they belong to.
//
// It knows nothing about what a watcher is for: not its type, not its thresholds, not its
// windows. It reads one column, filters on four dimensions, and adds numbers. Everything
// that turns those numbers into "something is wrong" lives in the panel.
type Service struct {
	rawWatchers watcher_repository.RawWatcherRepository
	timelines   watcher_timeline_repository.Repository

	// Read on the hot path before anything else, so an installation with no watchers pays
	// one atomic load per trace and nothing more.
	active atomic.Bool

	matchersMu sync.RWMutex
	byService  map[int][]*matcher
	global     []*matcher

	// Which watchers were skipped and at what version, so an unreadable filter is
	// reported once rather than on every reload.
	skipped map[int]int

	bucketsMu sync.Mutex
	buckets   map[bucketKey]*bucketState
}

// Run keeps the compiled filters current and writes closed buckets out.
//
// It does not flush on the way out: that is the transporter's job, after its loop has
// stopped feeding this. See Transporter.Run.
func (s *Service) Run(ctx context.Context) {
	if err := s.Reload(ctx); err != nil {
		slog.Error(errs.Err(err).Error())
	}

	reload := time.NewTicker(reloadInterval)
	defer reload.Stop()

	flush := time.NewTicker(flushInterval)
	defer flush.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-reload.C:
			if err := s.Reload(ctx); err != nil {
				slog.Error(errs.Err(err).Error())
			}
		case <-flush.C:
			if err := s.Flush(ctx, false); err != nil {
				slog.Error(errs.Err(err).Error())
			}
		}
	}
}

// Reload rebuilds the compiled filters from the enabled watchers.
//
// A failure leaves the previous set in place: collecting against a filter that is thirty
// seconds stale is better than collecting against none.
//
// A row whose json will not parse is skipped and logged rather than failing the whole
// read: one broken watcher must not stop the others from being collected for.
func (s *Service) Reload(ctx context.Context) error {
	enabled := true
	hasTraceMatch := true

	rows, err := s.rawWatchers.FindMany(ctx, &parameters.FindWatcherParams{
		Enabled:       &enabled,
		HasTraceMatch: &hasTraceMatch,
	})

	if err != nil {
		return errs.Err(err)
	}

	watchers := make([]compiledWatcher, 0, len(rows))

	for _, item := range rows {
		if item.TraceMatch() == nil {
			continue
		}

		var match Match

		if err := json.Unmarshal([]byte(*item.TraceMatch()), &match); err != nil {
			slog.Error(errs.Err(err).Error(), "watcher", item.Id())

			continue
		}

		watchers = append(watchers, compiledWatcher{id: item.Id(), match: match})
	}

	// Rows came back and not one of them could be read: the shape of `trace_match`
	// changed under us. Taken as a failure rather than as "there are no watchers", which
	// would switch collection off for every one of them and drop what is held.
	if len(rows) > 0 && len(watchers) == 0 {
		return errs.Err(fmt.Errorf("all %d watcher rows failed to read", len(rows)))
	}

	s.compile(watchers)

	return nil
}

// compile turns the stored filters into the form the hot path uses, and publishes it.
//
// Split from Reload so that what it does can be exercised without a database: everything
// this service gets wrong is wrong here.
func (s *Service) compile(watchers []compiledWatcher) {
	bySignature := make(map[string]*matcher, len(watchers))
	order := make([]string, 0, len(watchers))
	known := make(map[int]struct{}, len(watchers))
	nextSkipped := make(map[int]int)

	for _, watcher := range watchers {
		if watcher.match.Version != supportedMatchVersion {
			nextSkipped[watcher.id] = watcher.match.Version

			continue
		}

		known[watcher.id] = struct{}{}

		signature := matchSignature(watcher.match)

		if existing, ok := bySignature[signature]; ok {
			existing.watcherIds = append(existing.watcherIds, watcher.id)

			continue
		}

		bySignature[signature] = &matcher{
			watcherIds: []int{watcher.id},
			serviceIds: intSet(watcher.match.ServiceIds),
			types:      stringSet(watcher.match.Types),
			tags:       stringSet(watcher.match.Tags),
			statuses:   stringSet(watcher.match.Statuses),
		}

		order = append(order, signature)
	}

	byService := make(map[int][]*matcher)
	global := make([]*matcher, 0, len(order))

	for _, signature := range order {
		item := bySignature[signature]

		// A filter naming no service is checked against every trace; the rest are reached
		// only through the service they name.
		if len(item.serviceIds) == 0 {
			global = append(global, item)

			continue
		}

		for serviceId := range item.serviceIds {
			byService[serviceId] = append(byService[serviceId], item)
		}
	}

	s.matchersMu.Lock()
	for watcherId, version := range nextSkipped {
		if prev, ok := s.skipped[watcherId]; !ok || prev != version {
			slog.Warn(
				"watcher skipped: its filter is of a version this receiver does not understand",
				"watcher", watcherId,
				"version", version,
			)
		}
	}
	s.skipped = nextSkipped
	s.byService = byService
	s.global = global
	s.active.Store(len(order) > 0)
	s.matchersMu.Unlock()

	s.dropUnknownBuckets(known)
}

// Flush writes out the buckets that are done, and everything when told to.
//
// Buckets leave memory whether or not the write succeeds. Retrying them would mean
// holding a growing map while storage is unavailable, and losing fifteen seconds
// of a counter is a smaller failure than a receiver that runs out of memory over it.
func (s *Service) Flush(ctx context.Context, all bool) error {
	buckets := s.takeBuckets(all)

	if len(buckets) == 0 {
		return nil
	}

	// Detached from the caller's cancellation: the buckets have already left memory, and a
	// SIGTERM arriving between the two would otherwise take them with it. Preserve a
	// tighter caller deadline (such as the transporter's shutdown budget).
	timeout := pushTimeout
	if deadline, ok := ctx.Deadline(); ok {
		if remaining := time.Until(deadline); remaining > 0 && remaining < timeout {
			timeout = remaining
		}
	}

	writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	if err := s.timelines.Push(writeCtx, buckets); err != nil {
		return errs.Err(err)
	}

	return nil
}

// AddTrace files one saved trace into the lines of every watcher it belongs to.
//
// isNew says whether the trace was saved for the first time. It is what
// keeps the count honest: a trace reaches the transporter twice, once as it starts and
// once as it finishes, and only the first of those is a new trace. The second is where
// the duration comes from, which is why it is not simply ignored.
func (s *Service) AddTrace(
	serviceId int,
	traceId string,
	traceType string,
	tags []string,
	status string,
	duration *float64,
	loggedAt time.Time,
	isNew bool,
) {
	if !s.active.Load() {
		return
	}

	// The watchers are counted on the path that saves the trace, and a trace that reached
	// storage must not be undone by the bookkeeping beside it. Anything that goes wrong
	// here costs a number in a line, which is the cheaper of the two.
	defer func() {
		if recovered := recover(); recovered != nil {
			slog.Error(fmt.Sprintf("watcher service panicked while counting a trace: %v", recovered))
		}
	}()

	if duration != nil && (math.IsNaN(*duration) || math.IsInf(*duration, 0) || *duration < 0) {
		duration = nil
	}

	// Neither a new trace nor a duration: there is nothing in this write to record.
	if !isNew && duration == nil {
		return
	}

	watcherIds := s.watcherIdsFor(serviceId, traceType, tags, status)

	if len(watcherIds) == 0 {
		return
	}

	// Clamped to now: loggedAt comes from the client, and a clock running ahead would
	// make a bucket that never closes — held in memory for ever, and once written it sits
	// at the tail of the line where the panel's cutoff can never reach it.
	now := time.Now().UTC()

	// Before the clamp below: this is the value the trace is stored and searched by.
	traceLoggedAt := loggedAt.UTC()

	if loggedAt.After(now) {
		loggedAt = now
	}

	startedAt := loggedAt.UTC().Truncate(BucketSize).UnixMilli()

	// A duration belongs to the moment it became true, not to the moment the trace
	// started. Filed under the start, a trace slower than the watcher's own window landed
	// in a bucket the window can never reach — so the slower the trace, the more certainly
	// it raised nothing, which is the opposite of what a slow_traces watcher is for.
	finishedAt := startedAt

	if duration != nil {
		var finished time.Time
		maxSeconds := float64(math.MaxInt64) / float64(time.Second)

		if *duration >= maxSeconds {
			finished = now
		} else {
			finished = loggedAt.Add(time.Duration(*duration * float64(time.Second)))
		}

		if finished.After(now) {
			finished = now
		}

		finishedAt = finished.UTC().Truncate(BucketSize).UnixMilli()
	}

	signature, sortedTags := groupSignature(serviceId, traceType, tags)

	s.bucketsMu.Lock()
	defer s.bucketsMu.Unlock()

	for _, watcherId := range watcherIds {
		if isNew {
			incomingDur := 0.0
			if duration != nil && startedAt == finishedAt {
				incomingDur = *duration
			}

			bucket, group := s.groupFor(watcherId, startedAt, signature, serviceId, traceType, sortedTags, incomingDur, 1)

			bucket.count++
			if group != nil {
				group.count++
			}
		}

		if duration != nil {
			incomingCount := 0
			if isNew && startedAt == finishedAt {
				incomingCount = 1
			}

			bucket, group := s.groupFor(watcherId, finishedAt, signature, serviceId, traceType, sortedTags, *duration, incomingCount)

			bucket.durCount++
			bucket.durSum += *duration

			if *duration > bucket.durMax {
				bucket.durMax = *duration
			}

			if group != nil {
				group.durCount++
				group.durSum += *duration

				// The slowest trace of the group keeps its name, so the panel can point at
				// something rather than only report a number.
				if *duration > group.durMax || group.traceId == "" {
					group.durMax = *duration
					group.traceId = traceId
					group.traceLoggedAt = traceLoggedAt
				}
			}
		}
	}
}

// groupFor hands back the bucket of one moment and the group of one shape inside it,
// making either where it does not exist yet. Returns a nil group when the bucket is at
// capacity and the newcomer is less remarkable than every group already tracked.
// The caller holds bucketsMu.
func (s *Service) groupFor(
	watcherId int,
	at int64,
	signature string,
	serviceId int,
	traceType string,
	sortedTags []string,
	incomingDur float64,
	incomingCount int,
) (*bucketState, *groupState) {
	key := bucketKey{watcherId: watcherId, at: at}

	bucket := s.buckets[key]

	if bucket == nil {
		bucket = &bucketState{groups: make(map[string]*groupState)}

		s.buckets[key] = bucket
	}

	group := bucket.groups[signature]

	if group == nil {
		// Full: evict the least remarkable group only if the newcomer is at least as
		// remarkable as it.
		if len(bucket.groups) >= maxGroups {
			victimKey, victim := leastRemarkableGroup(bucket)
			candidate := &groupState{durMax: incomingDur, count: incomingCount}

			if victim != nil && lessRemarkable(candidate, victim) {
				return bucket, nil
			}

			if victimKey != "" {
				delete(bucket.groups, victimKey)
			}
		}

		group = &groupState{
			serviceId: serviceId,
			traceType: traceType,
			tags:      sortedTags,
		}

		bucket.groups[signature] = group
	}

	return bucket, group
}

// evictFastestGroup drops the least remarkable group, so that the cap keeps the rollup
// bounded without deciding what is worth reporting by arrival order. The bucket's own
// counters are untouched — they were never capped.
//
// Ranked by the slowest trace first and by how many traces there were second. The count is
// not a tie-break for tidiness: a trace is counted in the bucket it started in and its
// duration filed in the bucket it finished in, so in a bucket of traces that run longer
// than fifteen seconds every group has a durMax of zero. Comparing on durMax alone then
// never holds, the choice falls to whichever key Go's randomised map iteration yielded
// first, and the busiest shape of the window — the one the panel exists to show — is as
// likely to go as a shape seen once.
func evictFastestGroup(bucket *bucketState) {
	fastest, _ := leastRemarkableGroup(bucket)

	if fastest != "" {
		delete(bucket.groups, fastest)
	}
}

func leastRemarkableGroup(bucket *bucketState) (string, *groupState) {
	var (
		fastest string
		found   *groupState
	)

	for signature, group := range bucket.groups {
		if found == nil || lessRemarkable(group, found) {
			fastest = signature
			found = group
		}
	}

	return fastest, found
}

// lessRemarkable says whether the first group is the better one to lose.
func lessRemarkable(group *groupState, than *groupState) bool {
	if group.durMax != than.durMax {
		return group.durMax < than.durMax
	}

	return group.count < than.count
}

func (s *Service) watcherIdsFor(serviceId int, traceType string, tags []string, status string) []int {
	s.matchersMu.RLock()
	scoped := s.byService[serviceId]
	global := s.global
	s.matchersMu.RUnlock()

	var watcherIds []int

	for _, item := range scoped {
		if item.matches(traceType, tags, status) {
			watcherIds = append(watcherIds, item.watcherIds...)
		}
	}

	for _, item := range global {
		if item.matches(traceType, tags, status) {
			watcherIds = append(watcherIds, item.watcherIds...)
		}
	}

	return watcherIds
}

// takeBuckets removes the buckets that are ready and turns them into what the repository
// writes.
func (s *Service) takeBuckets(all bool) map[int][]watcher_timeline_repository.Bucket {
	closedBefore := time.Now().UTC().Add(-lateGrace)

	s.bucketsMu.Lock()
	defer s.bucketsMu.Unlock()

	result := make(map[int][]watcher_timeline_repository.Bucket)

	for key, bucket := range s.buckets {
		at := time.UnixMilli(key.at).UTC()

		if !all && at.Add(BucketSize).After(closedBefore) {
			continue
		}

		delete(s.buckets, key)

		result[key.watcherId] = append(result[key.watcherId], bucket.toDocument(at))
	}

	// No more than the line holds. A watcher whose filter matches a backlog being caught
	// up collects the buckets of hours of traces in one pass, and they go into a single
	// $push $each per watcher: past 16MB the driver refuses the update, and by then the
	// buckets have left memory, so that one oversized watcher loses the flush for every
	// other one too. What is dropped here is what $slice would have dropped on arrival.
	for watcherId, buckets := range result {
		if len(buckets) <= watcher_timeline_repository.MaxBuckets {
			continue
		}

		slices.SortFunc(buckets, func(a, b watcher_timeline_repository.Bucket) int {
			return a.At.Compare(b.At)
		})

		result[watcherId] = buckets[len(buckets)-watcher_timeline_repository.MaxBuckets:]
	}

	return result
}

// dropUnknownBuckets forgets what was collected for watchers that are no longer active.
//
// Otherwise a watcher deleted in the panel would have its document written again by the
// next flush, and the TTL on `uat` would only take it three days later — three days of a
// line nobody asked for.
func (s *Service) dropUnknownBuckets(known map[int]struct{}) {
	s.bucketsMu.Lock()
	defer s.bucketsMu.Unlock()

	for key := range s.buckets {
		if _, ok := known[key.watcherId]; !ok {
			delete(s.buckets, key)
		}
	}
}

func (b *bucketState) toDocument(at time.Time) watcher_timeline_repository.Bucket {
	groups := make([]watcher_timeline_repository.Group, 0, len(b.groups))

	for _, group := range b.groups {
		document := watcher_timeline_repository.Group{
			ServiceId: group.serviceId,
			Type:      group.traceType,
			Tags:      group.tags,
			Count:     group.count,
			DurCount:  group.durCount,
			DurSum:    group.durSum,
			DurMax:    group.durMax,
			TraceId:   group.traceId,
		}

		if !group.traceLoggedAt.IsZero() {
			document.TraceLoggedAt = group.traceLoggedAt
		}

		groups = append(groups, document)
	}

	return watcher_timeline_repository.Bucket{
		At:       at,
		Count:    b.count,
		DurCount: b.durCount,
		DurSum:   b.durSum,
		DurMax:   b.durMax,
		Groups:   groups,
	}
}

// groupSignature identifies the shape of a trace inside a bucket, and hands back the tags
// in the order the signature used them so the stored group reads the same way.
func groupSignature(serviceId int, traceType string, tags []string) (string, []string) {
	// Built empty rather than nil-copied: a nil slice is written as null, and a group with
	// no tags should read as a group with no tags, not as one whose tags are unknown.
	sorted := make([]string, 0, len(tags))
	sorted = append(sorted, tags...)

	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	var builder strings.Builder

	builder.WriteString(strconv.Itoa(serviceId))
	builder.WriteByte(0)
	builder.WriteString(traceType)
	builder.WriteByte(0)
	builder.WriteString(strings.Join(sorted, "\x00"))

	return builder.String(), sorted
}

// matchSignature is what makes two watchers asking the same question share one matcher.
// Length-prefixing every list and element avoids delimiter collisions and keeps an
// unrestricted filter (nil/empty) distinct from one explicitly matching "".
func matchSignature(match Match) string {
	serviceIds := append([]int(nil), match.ServiceIds...)
	slices.Sort(serviceIds)
	serviceIds = slices.Compact(serviceIds)

	parts := make([]string, 0, len(serviceIds))

	for _, serviceId := range serviceIds {
		parts = append(parts, strconv.Itoa(serviceId))
	}

	var builder strings.Builder

	writeSignatureList(&builder, parts)
	writeSignatureList(&builder, sortedUnique(match.Types))
	writeSignatureList(&builder, sortedUnique(match.Tags))
	writeSignatureList(&builder, sortedUnique(match.Statuses))

	return builder.String()
}

func writeSignatureList(builder *strings.Builder, values []string) {
	builder.WriteString(strconv.Itoa(len(values)))
	builder.WriteByte(':')

	for _, value := range values {
		builder.WriteString(strconv.Itoa(len(value)))
		builder.WriteByte(':')
		builder.WriteString(value)
		builder.WriteByte(';')
	}

	builder.WriteByte('|')
}

func sortedUnique(values []string) []string {
	sorted := append([]string(nil), values...)

	slices.Sort(sorted)

	return slices.Compact(sorted)
}

func intSet(values []int) map[int]struct{} {
	set := make(map[int]struct{}, len(values))

	for _, value := range values {
		set[value] = struct{}{}
	}

	return set
}

func stringSet(values []string) map[string]struct{} {
	set := make(map[string]struct{}, len(values))

	for _, value := range values {
		set[value] = struct{}{}
	}

	return set
}
