package osu

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Client struct {
	clientID     string
	clientSecret string
	httpClient   *http.Client
	token        string
	expiresAt    time.Time
}

type User struct {
	ID        int64      `json:"id"`
	Username  string     `json:"username"`
	AvatarUrl string     `json:"avatar_url"`
	JoinDate  *time.Time `json:"join_date"`
	Country   struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"country"`
	Statistics struct {
		PP    float64 `json:"pp"`
		Level struct {
			Current  int     `json:"current"`
			Progress float64 `json:"progress"`
		} `json:"level"`
		GlobalRank  *int    `json:"global_rank"`
		HitAcc      float64 `json:"hit_accuracy"`
		CountryRank *int    `json:"country_rank"`
		PlayCount   int     `json:"play_count"`
		PlayTime    int     `json:"play_time"`
		GradeCounts struct {
			A   int `json:"a"`
			S   int `json:"s"`
			SH  int `json:"sh"`
			SS  int `json:"ss"`
			SSH int `json:"ssh"`
		} `json:"grade_counts"`
	} `json:"statistics"`
	RankHighest *struct {
		Rank      int        `json:"rank"`
		UpdatedAt *time.Time `json:"updated_at"`
	} `json:"rank_highest"`
}

type Beatmapset struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Artist      string     `json:"artist"`
	Status      string     `json:"status"`
	Creator     string     `json:"creator"`
	BPM         float64    `json:"bpm"`
	Video       bool       `json:"video"`
	RankedDate  *time.Time `json:"ranked_date"`
	LastUpdated *time.Time `json:"last_updated"`
	Beatmaps    []Beatmap  `json:"beatmaps"` //contient toutes les diffs
	Covers      struct {
		Cover   string `json:"cover"`
		Cover2x string `json:"cover@2x"`
		Card    string `json:"card"`
		Card2x  string `json:"card@2x"`
		List    string `json:"list"`
		List2x  string `json:"list@2x"`
	} `json:"covers"`
}

type Beatmap struct {
	ID               int64   `json:"id"`
	BeatmapsetID     int64   `json:"beatmapset_id"`
	Version          string  `json:"version"`
	Mode             string  `json:"mode"`
	DifficultyRating float64 `json:"difficulty_rating"`
	TotalLength      int     `json:"total_length"`
	BPM              float64 `json:"bpm"`
	CS               float64 `json:"cs"`
	AR               float64 `json:"ar"`
	OD               float64 `json:"od"`
	Accuracy         float64 `json:"accuracy"`
	Drain            float64 `json:"drain"`
	MaxCombo         int     `json:"max_combo"`
}

type Score struct {
	ID         int64    `json:"id"`
	Rank       string   `json:"rank"`
	PP         *float64 `json:"pp"`
	Accuracy   float64  `json:"accuracy"`
	Score      int64    `json:"score"`
	MaxCombo   int      `json:"max_combo"`
	Mods       []string `json:"mods"`
	Passed     bool     `json:"passed"`
	CreatedAt  string   `json:"created_at"`
	Statistics struct {
		Count300  int `json:"count_300"`
		Count100  int `json:"count_100"`
		Count50   int `json:"count_50"`
		CountMiss int `json:"count_miss"`
	} `json:"statistics"`
	Beatmap    Beatmap    `json:"beatmap"`
	Beatmapset Beatmapset `json:"beatmapset"`
}

func NewClient(clientID, clientSecret string) *Client {
	return &Client{
		clientID:     clientID,
		clientSecret: clientSecret,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

// obtenir et garder en mémoire un Token d'accès temporaire (token OAuth2) depuis osu pour que le bot puisse prouver se log à l'API v2 sans redemander un token à chaque commande
func (c *Client) getToken() (string, error) {
	// vérifier si on a deja un token valide en cache
	//on ajouter une marge de 30s (add(-30*time.Second)) pour eviter un cas limite si le token expire pile au moment d'une requete
	if c.token != "" && time.Now().Before(c.expiresAt.Add(-30*time.Second)) {
		return c.token, nil
	}

	// préparer les identifiants en JSON
	body, _ := json.Marshal(map[string]string{
		"client_id":     c.clientID,
		"client_secret": c.clientSecret,
		"grant_type":    "client_credentials",
		"scope":         "public",
	})

	// preparation et envoi de la requete
	req, err := http.NewRequest(http.MethodPost, "https://osu.ppy.sh/oauth/token", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// verification de la réponse depuis osu
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("oauth failed (%d): %s", resp.StatusCode, string(raw))
	}

	var res struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	// sauvegarde du token et de sa date d'expiration
	c.token = res.AccessToken
	c.expiresAt = time.Now().Add(time.Duration(res.ExpiresIn) * time.Second)
	return c.token, nil
}

func (c *Client) GetUser(username string) (*User, error) {
	token, err := c.getToken()
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://osu.ppy.sh/api/v2/users/%s", username)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("osu api failed (%d): %s", resp.StatusCode, string(raw))
	}

	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}
	return &user, nil
}

func (c *Client) GetMap(mapcode string) (*Beatmapset, error) {
	token, err := c.getToken()
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://osu.ppy.sh/api/v2/beatmapsets/%s", mapcode)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("osu api failed (%d): %s", resp.StatusCode, string(raw))
	}

	var beatmap Beatmapset
	if err := json.NewDecoder(resp.Body).Decode(&beatmap); err != nil {
		return nil, err
	}
	return &beatmap, nil
}

type MapInput struct {
	BeatmapsetID int64
	BeatmapID    int64
	Mode         string
}

var (
	digitsOnlyRE  = regexp.MustCompile(`^\d+$`)
	beatmapsetRE  = regexp.MustCompile(`^/beatmapsets/(\d+)/?$`)
	legacyBeatmap = regexp.MustCompile(`^/(?:b|beatmaps)/(\d+)/?$`)
	fragmentRE    = regexp.MustCompile(`^/?(osu|taiko|fruits|mania)/(\d+)$`)
)

func ParseMapInput(raw string) (MapInput, error) {
	input := strings.TrimSpace(raw)
	if input == "" {
		return MapInput{}, fmt.Errorf("empty input")
	}

	//cas 1: ID -> on traite comme un beatmapsetID
	if digitsOnlyRE.MatchString(input) {
		id, err := strconv.ParseInt(input, 10, 64)
		if err != nil {
			return MapInput{}, err
		}
		return MapInput{BeatmapsetID: id}, nil
	}

	//cas 2: URL
	u, err := url.Parse(input)
	if err != nil || (u.Host != "" && !strings.HasSuffix(u.Host, "osu.ppy.sh")) {
		return MapInput{}, fmt.Errorf("unsupported osu! URL")
	}

	if m := beatmapsetRE.FindStringSubmatch(u.Path); len(m) == 2 {
		setID, _ := strconv.ParseInt(m[1], 10, 64)
		res := MapInput{BeatmapsetID: setID}

		//optionnel: #osu/2036340
		if u.Fragment != "" {
			if fm := fragmentRE.FindStringSubmatch(u.Fragment); len(fm) == 3 {
				bmID, _ := strconv.ParseInt(fm[2], 10, 64)
				res.Mode = fm[1]
				res.BeatmapID = bmID
			}
		}
		return res, nil
	}

	if m := legacyBeatmap.FindStringSubmatch(u.Path); len(m) == 2 {
		bmID, _ := strconv.ParseInt(m[1], 10, 64)
		return MapInput{BeatmapID: bmID}, nil
	}

	return MapInput{}, fmt.Errorf("unrecognized osu! map format")
}

var ErrNotLinked = errors.New("osu account not linked")

type UserLink struct {
	OsuUsername string    `json:"osu_username"`
	OsuUserID   int64     `json:"osu_user_id,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type LinkStore struct {
	mu    sync.RWMutex
	path  string
	users map[string]UserLink //clé: user ID
}

func NewLinkStore(path string) (*LinkStore, error) {
	s := &LinkStore{
		path:  path,
		users: make(map[string]UserLink),
	}
	if err := s.load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return s, nil
}

func (s *LinkStore) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return json.Unmarshal(data, &s.users)
}

func (s *LinkStore) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s.users, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func (s *LinkStore) Set(discordID, osuUsername string, osuUserID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.users[discordID] = UserLink{
		OsuUsername: strings.TrimSpace(osuUsername),
		OsuUserID:   osuUserID,
		UpdatedAt:   time.Now().UTC(),
	}
	return s.saveLocked()
}

func (s *LinkStore) Get(discordID string) (UserLink, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.users[discordID]
	return link, ok
}

func (s *LinkStore) Delete(discordID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.users, discordID)
	return s.saveLocked()
}

func (c *Client) GetUserScores(userID int64, scoreType, mode string, limit int, includeFails bool) ([]Score, error) {
	token, err := c.getToken()
	if err != nil {
		return nil, err
	}

	params := url.Values{}
	params.Set("limit", fmt.Sprintf("%d", limit))
	if mode != "" {
		params.Set("mode", mode)
	}
	if scoreType == "recent" {
		if includeFails {
			params.Set("include_fails", "1")
		} else {
			params.Set("include_fails", "0")
		}
	}

	endpoint := fmt.Sprintf("https://osu.ppy.sh/api/v2/users/%d/scores/%s?%s", userID, scoreType, params.Encode())
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("osu api failed (%d): %s", resp.StatusCode, string(raw))
	}

	var scores []Score
	if err := json.NewDecoder(resp.Body).Decode(&scores); err != nil {
		return nil, err
	}
	return scores, nil
}
