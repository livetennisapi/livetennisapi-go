// Package livetennisapi is the official Go client for the Live Tennis API:
// real-time tennis scores, player data, point-by-point tapes, deep historical
// results back to 1968, head-to-head records, point-in-time rankings,
// shot-level charting, match-winner market prices, and model-driven match
// analysis — across ATP, WTA, Challenger, ITF and juniors. The API is
// read-only.
//
// # Getting started
//
// Create a client with your key and call it with a [context.Context]:
//
//	client := livetennisapi.New(os.Getenv("LIVETENNISAPI_KEY"))
//
//	page, err := client.ListMatches(ctx, livetennisapi.ListMatchesParams{
//		Status:     livetennisapi.StatusLive,
//		Tour:       livetennisapi.TourATP,
//		ListParams: livetennisapi.ListParams{Limit: 10},
//	})
//	if err != nil {
//		return err
//	}
//	for _, m := range page.Data {
//		fmt.Println(m.Tournament, m.Score)
//	}
//
// A free key is self-serve at https://livetennisapi.com/subscribe/free. The key
// travels as a Bearer token by default; [WithAuthMethod] switches it to the
// X-API-Key header, which the API accepts equally.
//
// # Tiers
//
// Access is tiered FREE, BASIC, PRO, ULTRA. FREE covers live and upcoming
// matches, scores, players, fixtures, the tournament catalogue and your own
// usage. Historical results — completed matches, per-match tapes, the
// 1968–2022 archive and head-to-head records — need BASIC. PRO is the BASIC
// data with 10,000 calls a day and 300 a minute. Match events, market prices,
// bulk history packages and the rankings listing need ULTRA since 30 December
// 2026. A Pro subscription that was active when the change took effect keeps
// these while it runs.
// Model analysis, the live model fields ([Score.WinProbabilityP1],
// [Score.Danger]), in-play statistics, rally and charting data, per-player
// rankings, the push-feed token and webhooks need ULTRA too. Calling above
// your tier returns 403, which this package surfaces as [ErrUpgradeRequired].
// The 403 body names the plan, and [APIError.RequiredTier] carries it:
//
//	analysis, err := client.GetMatchAnalysis(ctx, matchID)
//	if errors.Is(err, livetennisapi.ErrUpgradeRequired) {
//		// Valid key, insufficient plan — not an authentication failure.
//	}
//
// That distinction matters: a tier wall proves the key works. Use
// [ErrUnauthorized] for a key problem and [ErrUpgradeRequired] for a plan
// problem, and never treat one as the other.
//
// # Errors
//
// Every non-2xx response becomes an [*APIError] carrying the status, the API's
// machine-readable code, and the rate-limit budget observed on that response.
// Match the common cases with [errors.Is] against the package sentinels
// ([ErrBadRequest], [ErrUnauthorized], [ErrUpgradeRequired], [ErrNotFound],
// [ErrRateLimited], [ErrServerError], [ErrServiceUnavailable]), and reach for
// the concrete type with [errors.As] when you need the detail:
//
//	var apiErr *livetennisapi.APIError
//	if errors.As(err, &apiErr) {
//		log.Printf("%d %s, %d requests left", apiErr.StatusCode, apiErr.Code,
//			apiErr.RateLimit.RemainingOr(-1))
//	}
//
// A request that never produced a response — DNS, TLS, refused, timed out,
// context cancelled — becomes a [*ConnectionError] instead, matching
// [ErrConnection] and, for a deadline, [ErrTimeout].
//
// # Nullability
//
// The API distinguishes "absent" from zero, and so does this package, because
// a rank of 0 or a price of 0 looks meaningful and is not. The rule is:
//
//   - Nullable numbers and booleans are pointers ([Player.Ranking],
//     [Score.Server], [Match.Winner], [Price.Bid]). nil means the API sent
//     null or omitted the field.
//   - Nullable strings are plain strings, where "" already means absent
//     unambiguously ([Player.Country], [Match.Surface]).
//   - Nullable timestamps are [Time], whose zero value means absent; test it
//     with IsZero.
//   - A whole absent object is a nil pointer. In particular [Match.Score] is
//     nil for an upcoming match that has not started, so always check it
//     before dereferencing.
//
// # Tours
//
// [Client.ListMatches] and [Client.ListFixtures] take an optional [Tour]
// filter, each value covering that circuit's singles and doubles draws. An
// unrecognised tour is refused with [ErrBadRequest] and code "bad_tour", and
// the accepted values are then on [APIError.AllowedValues] rather than buried
// in the raw body.
//
// Mind that the filter's vocabulary is narrower than the one player and
// fixture records use: filtering by [TourJuniors] returns records whose own
// tour field reads "juniors_boys" or "juniors_girls". [Player.Tour] and
// [Fixture.Tour] are therefore plain strings, and comparing one against a
// [Tour] constant will silently fail to match. [Match.Tour] is the exception:
// it shares the filter's own vocabulary, so it is typed [Tour] and safe to
// compare and group on.
//
// # Forward compatibility
//
// The API ships additive changes within v1. Fields this package does not know
// about are ignored rather than rejected, so a server-side addition never
// breaks an older client. Treat every field as optional. [Player] gained
// [Player.DataCompleteness] this way, which reports how much of a player's
// biography the feed actually holds.
//
// # Concurrency
//
// A [Client] is safe for concurrent use by multiple goroutines, and is meant
// to be created once and shared. It holds no per-request state.
package livetennisapi
