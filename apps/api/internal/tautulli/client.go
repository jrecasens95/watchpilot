package tautulli

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"watchpilot/internal/analytics"
)

const defaultUserID = "default"

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

type Activity struct {
	Sessions []analytics.WatchSession `json:"sessions"`
}

func NewClient(baseURL string, apiKey string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) GetWatchHistory() ([]analytics.WatchSession, error) {
	rows, err := c.getRows("get_history", "data")
	if err != nil {
		return nil, err
	}

	return sessionsFromRows(rows), nil
}

func (c *Client) GetUserActivity() (Activity, error) {
	rows, err := c.getRows("get_activity", "sessions")
	if err != nil {
		return Activity{}, err
	}

	return Activity{Sessions: sessionsFromRows(rows)}, nil
}

func (c *Client) GetRecentlyWatched() ([]analytics.WatchSession, error) {
	rows, err := c.getRows("get_recently_watched", "recently_watched")
	if err != nil {
		return nil, err
	}

	return sessionsFromRows(rows), nil
}

func (c *Client) Configured() bool {
	return c.baseURL != "" && c.apiKey != ""
}

func (c *Client) getRows(command string, preferredKey string) ([]map[string]any, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("TAUTULLI_URL and TAUTULLI_API_KEY are required")
	}

	requestURL, err := url.Parse(c.baseURL + "/api/v2")
	if err != nil {
		return nil, err
	}

	query := requestURL.Query()
	query.Set("apikey", c.apiKey)
	query.Set("cmd", command)
	requestURL.RawQuery = query.Encode()

	req, err := http.NewRequest(http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("tautulli returned status %d", resp.StatusCode)
	}

	var payload apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Response.Result != "" && payload.Response.Result != "success" {
		return nil, fmt.Errorf("tautulli command %q failed", command)
	}

	return payload.Response.Data.rows(preferredKey), nil
}

type apiResponse struct {
	Response struct {
		Result string       `json:"result"`
		Data   responseData `json:"data"`
	} `json:"response"`
}

type responseData map[string]json.RawMessage

func (d responseData) rows(preferredKey string) []map[string]any {
	keys := []string{preferredKey, "data", "sessions", "recently_watched"}
	for _, key := range keys {
		if raw, ok := d[key]; ok {
			var rows []map[string]any
			if json.Unmarshal(raw, &rows) == nil {
				return rows
			}
		}
	}

	return []map[string]any{}
}

func sessionsFromRows(rows []map[string]any) []analytics.WatchSession {
	sessions := make([]analytics.WatchSession, 0, len(rows))
	for _, row := range rows {
		session := analytics.WatchSession{
			UserID:          firstString(row, "user_id", "username", "friendly_name"),
			PlexRatingKey:   firstString(row, "rating_key", "parent_rating_key", "grandparent_rating_key"),
			Title:           firstString(row, "full_title", "title", "grandparent_title"),
			WatchedAt:       firstTime(row, "date", "started", "stopped", "last_viewed_at", "viewed_at"),
			Duration:        firstInt(row, "duration"),
			WatchedDuration: firstInt(row, "watched_duration", "view_offset", "progress_duration"),
			DeviceName:      firstString(row, "player", "device", "platform", "product"),
			MediaType:       firstString(row, "media_type", "section_type"),
		}
		if session.UserID == "" {
			session.UserID = defaultUserID
		}
		if session.WatchedDuration <= 0 && session.Duration > 0 {
			progress := firstFloat(row, "percent_complete", "progress_percent")
			session.WatchedDuration = int(float64(session.Duration) * progress / 100)
		}
		session.Completed = isCompleted(session.Duration, session.WatchedDuration, firstFloat(row, "percent_complete", "progress_percent"))
		if session.PlexRatingKey != "" && !session.WatchedAt.IsZero() {
			sessions = append(sessions, session)
		}
	}

	return sessions
}

func isCompleted(duration int, watchedDuration int, percent float64) bool {
	if percent >= 90 {
		return true
	}
	if duration <= 0 || watchedDuration <= 0 {
		return false
	}

	return float64(watchedDuration)/float64(duration) >= 0.9
}

func firstString(row map[string]any, keys ...string) string {
	for _, key := range keys {
		switch value := row[key].(type) {
		case string:
			if strings.TrimSpace(value) != "" {
				return strings.TrimSpace(value)
			}
		case float64:
			if value > 0 {
				return strconv.FormatInt(int64(value), 10)
			}
		}
	}

	return ""
}

func firstInt(row map[string]any, keys ...string) int {
	for _, key := range keys {
		switch value := row[key].(type) {
		case float64:
			return int(value)
		case string:
			if parsed, err := strconv.Atoi(value); err == nil {
				return parsed
			}
		}
	}

	return 0
}

func firstFloat(row map[string]any, keys ...string) float64 {
	for _, key := range keys {
		switch value := row[key].(type) {
		case float64:
			return value
		case string:
			if parsed, err := strconv.ParseFloat(value, 64); err == nil {
				return parsed
			}
		}
	}

	return 0
}

func firstTime(row map[string]any, keys ...string) time.Time {
	for _, key := range keys {
		switch value := row[key].(type) {
		case float64:
			if value > 0 {
				return time.Unix(int64(value), 0).UTC()
			}
		case string:
			if parsed, err := strconv.ParseInt(value, 10, 64); err == nil && parsed > 0 {
				return time.Unix(parsed, 0).UTC()
			}
			if parsed, err := time.Parse(time.RFC3339, value); err == nil {
				return parsed.UTC()
			}
			if parsed, err := time.Parse("2006-01-02 15:04:05", value); err == nil {
				return parsed.UTC()
			}
		}
	}

	return time.Time{}
}
