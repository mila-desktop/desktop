package anime

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"mila/internal/cache"
	"mila/internal/logger"
)

const (
	cinemetaMetaSeriesURL = "https://v3-cinemeta.strem.io/meta/series/%s.json"
	episodeMetaMissTTL    = 30 * time.Minute
)

// EpisodeMetaEntry holds enriched episode metadata (title, overview, thumbnail, season/arc).
type EpisodeMetaEntry struct {
	Absolute  int    `json:"absolute"`
	Season    int    `json:"season"`
	Episode   int    `json:"episode"`
	Name      string `json:"name,omitempty"`
	Overview  string `json:"overview,omitempty"`
	Thumbnail string `json:"thumbnail,omitempty"`
}

// ArcMeta describes a story arc spanning an inclusive absolute episode range.
type ArcMeta struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	From  int    `json:"from"`
	To    int    `json:"to"`
}

// EpisodeMetaResponse bundles enriched per-episode metadata and detected story arcs.
type EpisodeMetaResponse struct {
	IMDbID   string             `json:"imdb_id,omitempty"`
	Episodes []EpisodeMetaEntry `json:"episodes"`
	Arcs     []ArcMeta          `json:"arcs"`
}

// EpisodeMetaResolver fetches and caches per-episode metadata (names, overviews, thumbnails)
// and detects story arcs for long-running single-entry anime.
type EpisodeMetaResolver struct {
	http  *http.Client
	log   *logger.Logger
	logos *LogoResolver
	cache *cache.Cache[string, EpisodeMetaResponse]
}

// NewEpisodeMetaResolver initializes a persistent episode metadata & arc resolver.
func NewEpisodeMetaResolver(logos *LogoResolver) *EpisodeMetaResolver {
	diskDir, err := cache.DefaultDiskCacheDir("anime_episode_meta")
	if err != nil {
		diskDir = ""
	}
	return &EpisodeMetaResolver{
		http:  &http.Client{Timeout: 10 * time.Second},
		log:   logger.Make("anime.episodes_meta"),
		logos: logos,
		cache: cache.New[string, EpisodeMetaResponse](
			cache.WithMaxEntries[string, EpisodeMetaResponse](512),
			cache.WithDiskDir[string, EpisodeMetaResponse](diskDir),
		),
	}
}

// Resolve fetches per-episode metadata and story arcs for an anime identified by q.
func (r *EpisodeMetaResolver) Resolve(ctx context.Context, q LogoQuery) EpisodeMetaResponse {
	if r == nil {
		return EpisodeMetaResponse{}
	}
	keys := logoCacheKeys(q)
	for _, k := range keys {
		if cached, ok := r.cache.Get(k); ok {
			return cached
		}
	}

	imdbID := ""
	if r.logos != nil {
		imdbID = r.logos.ResolveIMDb(ctx, q)
	}

	var episodes []EpisodeMetaEntry
	if imdbID != "" {
		if eps, err := r.fetchCinemetaVideos(ctx, imdbID); err == nil {
			episodes = eps
		} else if r.log != nil {
			r.log.Warn("episodes_meta.cinemeta_failed", "imdb_id", imdbID, "err", err.Error())
		}
	}

	arcs := resolveStoryArcs(q.MalID, q.ShikiID, imdbID, episodes)

	resp := EpisodeMetaResponse{
		IMDbID:   imdbID,
		Episodes: episodes,
		Arcs:     arcs,
	}

	ttl := cache.TTLMetadata
	if len(episodes) == 0 && len(arcs) == 0 {
		ttl = episodeMetaMissTTL
	}
	for _, k := range keys {
		r.cache.Set(k, resp, ttl)
	}
	return resp
}

type cinemetaMetaPayload struct {
	Meta struct {
		Videos []struct {
			Season    int    `json:"season"`
			Episode   int    `json:"episode"`
			Number    int    `json:"number"`
			Name      string `json:"name"`
			Title     string `json:"title"`
			Overview  string `json:"overview"`
			Thumbnail string `json:"thumbnail"`
		} `json:"videos"`
	} `json:"meta"`
}

func (r *EpisodeMetaResolver) fetchCinemetaVideos(ctx context.Context, imdbID string) ([]EpisodeMetaEntry, error) {
	url := fmt.Sprintf(cinemetaMetaSeriesURL, imdbID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MilaDesktop/1.0")

	resp, err := r.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("cinemeta status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}

	var payload cinemetaMetaPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	type rawEp struct {
		season    int
		episode   int
		name      string
		overview  string
		thumbnail string
	}
	list := make([]rawEp, 0, len(payload.Meta.Videos))
	for _, v := range payload.Meta.Videos {
		if v.Season <= 0 {
			continue
		}
		epNum := v.Episode
		if epNum <= 0 {
			epNum = v.Number
		}
		if epNum <= 0 {
			continue
		}
		name := strings.TrimSpace(v.Name)
		if name == "" {
			name = strings.TrimSpace(v.Title)
		}
		list = append(list, rawEp{
			season:    v.Season,
			episode:   epNum,
			name:      name,
			overview:  strings.TrimSpace(v.Overview),
			thumbnail: strings.TrimSpace(v.Thumbnail),
		})
	}

	sort.SliceStable(list, func(i, j int) bool {
		if list[i].season != list[j].season {
			return list[i].season < list[j].season
		}
		return list[i].episode < list[j].episode
	})

	out := make([]EpisodeMetaEntry, 0, len(list))
	for idx, item := range list {
		out = append(out, EpisodeMetaEntry{
			Absolute:  idx + 1,
			Season:    item.season,
			Episode:   item.episode,
			Name:      item.name,
			Overview:  item.overview,
			Thumbnail: item.thumbnail,
		})
	}
	return out, nil
}

// resolveStoryArcs returns canonical named story arcs for major long-running anime,
// or falls back to deriving arcs from Cinemeta season groupings when multiple seasons exist.
func resolveStoryArcs(malID, shikiID int, imdbID string, episodes []EpisodeMetaEntry) []ArcMeta {
	if arcs := lookupCanonicalArcs(malID, shikiID, imdbID); len(arcs) > 0 {
		return arcs
	}
	return deriveArcsFromSeasons(episodes)
}

func deriveArcsFromSeasons(episodes []EpisodeMetaEntry) []ArcMeta {
	if len(episodes) < 25 {
		return nil
	}
	type bounds struct {
		season int
		from   int
		to     int
	}
	bySeason := make(map[int]*bounds)
	order := make([]int, 0, 8)
	for _, ep := range episodes {
		if ep.Season <= 0 || ep.Absolute <= 0 {
			continue
		}
		b, ok := bySeason[ep.Season]
		if !ok {
			bySeason[ep.Season] = &bounds{season: ep.Season, from: ep.Absolute, to: ep.Absolute}
			order = append(order, ep.Season)
			continue
		}
		if ep.Absolute < b.from {
			b.from = ep.Absolute
		}
		if ep.Absolute > b.to {
			b.to = ep.Absolute
		}
	}
	if len(order) < 2 {
		return nil
	}
	sort.Ints(order)
	out := make([]ArcMeta, 0, len(order))
	for idx, s := range order {
		b := bySeason[s]
		out = append(out, ArcMeta{
			Index: idx + 1,
			Name:  fmt.Sprintf("Episodes %d–%d", b.from, b.to),
			From:  b.from,
			To:    b.to,
		})
	}
	return out
}

type canonicalArcDef struct {
	name string
	from int
	to   int
}

func buildArcs(defs []canonicalArcDef) []ArcMeta {
	out := make([]ArcMeta, 0, len(defs))
	for i, d := range defs {
		out = append(out, ArcMeta{
			Index: i + 1,
			Name:  d.name,
			From:  d.from,
			To:    d.to,
		})
	}
	return out
}

func lookupCanonicalArcs(malID, shikiID int, imdbID string) []ArcMeta {
	id := malID
	if id <= 0 {
		id = shikiID
	}
	if defs, ok := canonicalArcsByMAL[id]; ok {
		return buildArcs(defs)
	}
	if imdbID != "" {
		if defs, ok := canonicalArcsByIMDb[imdbID]; ok {
			return buildArcs(defs)
		}
	}
	return nil
}

var (
	bleachArcs = []canonicalArcDef{
		{name: "Agent of the Shinigami", from: 1, to: 20},
		{name: "Soul Society: The Sneak Entry", from: 21, to: 41},
		{name: "Soul Society: The Rescue", from: 42, to: 63},
		{name: "The Bount", from: 64, to: 91},
		{name: "Bount Assault on Soul Society", from: 92, to: 109},
		{name: "Arrancar: The Arrival", from: 110, to: 131},
		{name: "Arrancar: The Hueco Mundo Sneak Entry", from: 132, to: 151},
		{name: "Arrancar: The Fierce Fight", from: 152, to: 167},
		{name: "The New Captain Shusuke Amagai", from: 168, to: 189},
		{name: "Arrancar vs. Shinigami", from: 190, to: 205},
		{name: "The Past", from: 206, to: 212},
		{name: "Arrancar: Decisive Battle of Karakura", from: 213, to: 229},
		{name: "Zanpakuto: The Alternate Tale", from: 230, to: 265},
		{name: "Arrancar: Downfall", from: 266, to: 316},
		{name: "Gotei 13 Invading Army", from: 317, to: 342},
		{name: "The Lost Substitute Shinigami", from: 343, to: 366},
	}

	onePieceArcs = []canonicalArcDef{
		{name: "East Blue", from: 1, to: 61},
		{name: "Alabasta", from: 62, to: 135},
		{name: "Sky Island", from: 136, to: 206},
		{name: "Water 7", from: 207, to: 325},
		{name: "Thriller Bark", from: 326, to: 384},
		{name: "Summit War", from: 385, to: 516},
		{name: "Fish-Man Island", from: 517, to: 574},
		{name: "Dressrosa", from: 575, to: 746},
		{name: "Whole Cake Island", from: 747, to: 889},
		{name: "Wano Country", from: 890, to: 1085},
		{name: "Egghead", from: 1086, to: 1200},
	}

	narutoArcs = []canonicalArcDef{
		{name: "Land of Waves", from: 1, to: 19},
		{name: "Chunin Exams", from: 20, to: 67},
		{name: "Konoha Crush", from: 68, to: 80},
		{name: "Search for Tsunade", from: 81, to: 100},
		{name: "Sasuke Recovery Mission", from: 101, to: 135},
		{name: "Pre-Shippuden Missions", from: 136, to: 220},
	}

	narutoShippudenArcs = []canonicalArcDef{
		{name: "Kazekage Rescue", from: 1, to: 32},
		{name: "Tenchi Bridge", from: 33, to: 53},
		{name: "Akatsuki Suppression", from: 54, to: 88},
		{name: "Itachi Pursuit", from: 89, to: 143},
		{name: "Pain's Assault", from: 144, to: 175},
		{name: "Five Kage Summit", from: 176, to: 221},
		{name: "Fourth Shinobi World War: Countdown", from: 222, to: 260},
		{name: "Fourth Shinobi World War: Confrontation", from: 261, to: 321},
		{name: "Fourth Shinobi World War: Climax", from: 322, to: 375},
		{name: "Birth of the Ten-Tails' Jinchuriki", from: 376, to: 458},
		{name: "Kaguya Otsutsuki Strikes", from: 459, to: 500},
	}

	hxh2011Arcs = []canonicalArcDef{
		{name: "Hunter Exam", from: 1, to: 21},
		{name: "Zoldyck Family", from: 22, to: 26},
		{name: "Heavens Arena", from: 27, to: 36},
		{name: "Yorknew City", from: 37, to: 58},
		{name: "Greed Island", from: 59, to: 75},
		{name: "Chimera Ant", from: 76, to: 136},
		{name: "13th Hunter Chairman Election", from: 137, to: 148},
	}

	blackCloverArcs = []canonicalArcDef{
		{name: "Magic Knights Entrance", from: 1, to: 19},
		{name: "Eye of the Midnight Sun", from: 20, to: 39},
		{name: "Underwater Temple", from: 40, to: 50},
		{name: "Witches' Forest", from: 51, to: 65},
		{name: "Royal Knights", from: 66, to: 84},
		{name: "Elf Reincarnation", from: 85, to: 129},
		{name: "Heart Kingdom Joint Struggle", from: 130, to: 170},
	}

	fairyTailArcs = []canonicalArcDef{
		{name: "Macao & Lullaby", from: 1, to: 20},
		{name: "Phantom Lord", from: 21, to: 32},
		{name: "Tower of Heaven", from: 33, to: 40},
		{name: "Battle of Fairy Tail", from: 41, to: 51},
		{name: "Oracion Seis", from: 52, to: 68},
		{name: "Edolas", from: 69, to: 95},
		{name: "Tenrou Island", from: 96, to: 122},
		{name: "Key of the Starry Sky", from: 123, to: 150},
		{name: "Grand Magic Games", from: 151, to: 175},
	}

	dragonBallZArcs = []canonicalArcDef{
		{name: "Saiyan Saga", from: 1, to: 35},
		{name: "Namek & Frieza Saga", from: 36, to: 107},
		{name: "Garlic Jr. & Androids Saga", from: 108, to: 139},
		{name: "Cell Saga", from: 140, to: 194},
		{name: "Majin Buu Saga", from: 195, to: 291},
	}

	dragonBallSuperArcs = []canonicalArcDef{
		{name: "Battle of Gods", from: 1, to: 14},
		{name: "Resurrection 'F'", from: 15, to: 27},
		{name: "Universe 6", from: 28, to: 46},
		{name: "Future Trunks", from: 47, to: 76},
		{name: "Universe Survival", from: 77, to: 131},
	}

	yuYuHakushoArcs = []canonicalArcDef{
		{name: "Spirit Detective", from: 1, to: 25},
		{name: "Dark Tournament", from: 26, to: 66},
		{name: "Chapter Black", from: 67, to: 94},
		{name: "Three Kings", from: 95, to: 112},
	}

	canonicalArcsByMAL = map[int][]canonicalArcDef{
		269:   bleachArcs,
		21:    onePieceArcs,
		20:    narutoArcs,
		1735:  narutoShippudenArcs,
		11061: hxh2011Arcs,
		34572: blackCloverArcs,
		6702:  fairyTailArcs,
		813:   dragonBallZArcs,
		30694: dragonBallSuperArcs,
		392:   yuYuHakushoArcs,
	}

	canonicalArcsByIMDb = map[string][]canonicalArcDef{
		"tt0434665": bleachArcs,
		"tt0388629": onePieceArcs,
		"tt0409591": narutoArcs,
		"tt0988824": narutoShippudenArcs,
		"tt2098220": hxh2011Arcs,
		"tt7441658": blackCloverArcs,
		"tt1528406": fairyTailArcs,
		"tt0214341": dragonBallZArcs,
		"tt4644488": dragonBallSuperArcs,
		"tt0185133": yuYuHakushoArcs,
	}
)
