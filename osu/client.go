package osu

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
	Version          string  `json:"version"`
	DifficultyRating float64 `json:"difficulty_rating"`
	Mode             string  `json:"mode"`
	TotalLength      int     `json:"total_length"`
	HitLength        int     `json:"hit_length"`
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
