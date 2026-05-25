package plex

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"watchpilot/internal/features/movies/domain"
	showdomain "watchpilot/internal/features/shows/domain"
)

type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

type Library struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
}

func NewClient(baseURL string, token string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,
		httpClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *Client) GetLibraries() ([]Library, error) {
	var response librariesResponse
	if err := c.getXML("/library/sections", nil, &response); err != nil {
		return nil, err
	}

	libraries := make([]Library, 0, len(response.Directories))
	for _, item := range response.Directories {
		libraries = append(libraries, Library{
			ID:    item.Key,
			Title: item.Title,
			Type:  item.Type,
		})
	}

	return libraries, nil
}

func (c *Client) GetMovies(sectionID string) ([]domain.Movie, error) {
	var response moviesResponse
	endpoint := path.Join("/library/sections", sectionID, "all")
	if err := c.getXML(endpoint, url.Values{"type": {"1"}}, &response); err != nil {
		return nil, err
	}

	movies := make([]domain.Movie, 0, len(response.Videos))
	for _, item := range response.Videos {
		movies = append(movies, domain.Movie{
			PlexID:    item.ExternalID(),
			Title:     item.Title,
			Year:      item.Year,
			Summary:   item.Summary,
			Duration:  item.Duration,
			Genres:    item.GenresList(),
			Actors:    item.ActorsList(),
			Directors: item.DirectorsList(),
			Rating:    item.Rating,
			Watched:   item.ViewCount > 0 || item.ViewedAt > 0,
			AddedAt:   unixTime(item.AddedAt),
			PosterURL: c.assetURL(item.Thumb),
		})
	}

	return movies, nil
}

func (c *Client) GetShows(sectionID string) ([]showdomain.Show, error) {
	var response showsResponse
	endpoint := path.Join("/library/sections", sectionID, "all")
	if err := c.getXML(endpoint, url.Values{"type": {"2"}}, &response); err != nil {
		return nil, err
	}

	shows := make([]showdomain.Show, 0, len(response.Directories))
	for _, item := range response.Directories {
		episodeCount := item.LeafCount
		watchedEpisodeCount := item.ViewedLeafCount
		unwatchedEpisodeCount := episodeCount - watchedEpisodeCount
		if unwatchedEpisodeCount < 0 {
			unwatchedEpisodeCount = 0
		}

		shows = append(shows, showdomain.Show{
			PlexID:                item.ExternalID(),
			Title:                 item.Title,
			Year:                  item.Year,
			Summary:               item.Summary,
			Genres:                item.GenresList(),
			Rating:                item.Rating,
			Watched:               episodeCount > 0 && watchedEpisodeCount >= episodeCount,
			AddedAt:               unixTime(item.AddedAt),
			PosterURL:             c.assetURL(item.Thumb),
			SeasonCount:           item.ChildCount,
			EpisodeCount:          episodeCount,
			WatchedEpisodeCount:   watchedEpisodeCount,
			UnwatchedEpisodeCount: unwatchedEpisodeCount,
		})
	}

	return shows, nil
}

func (c *Client) getXML(endpoint string, query url.Values, target any) error {
	if c.baseURL == "" {
		return fmt.Errorf("PLEX_URL is required")
	}

	requestURL, err := url.Parse(c.baseURL + endpoint)
	if err != nil {
		return err
	}

	values := requestURL.Query()
	for key, items := range query {
		for _, item := range items {
			values.Add(key, item)
		}
	}
	if c.token != "" {
		values.Set("X-Plex-Token", c.token)
	}
	requestURL.RawQuery = values.Encode()

	req, err := http.NewRequest(http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/xml")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("plex returned status %d", resp.StatusCode)
	}

	return xml.NewDecoder(resp.Body).Decode(target)
}

func (c *Client) assetURL(assetPath string) string {
	if assetPath == "" || c.baseURL == "" {
		return ""
	}

	assetURL, err := url.Parse(c.baseURL + assetPath)
	if err != nil {
		return ""
	}

	if c.token != "" {
		query := assetURL.Query()
		query.Set("X-Plex-Token", c.token)
		assetURL.RawQuery = query.Encode()
	}

	return assetURL.String()
}

func unixTime(value int64) time.Time {
	if value <= 0 {
		return time.Time{}
	}

	return time.Unix(value, 0).UTC()
}

type librariesResponse struct {
	Directories []libraryDirectory `xml:"Directory"`
}

type libraryDirectory struct {
	Key   string `xml:"key,attr"`
	Title string `xml:"title,attr"`
	Type  string `xml:"type,attr"`
}

type moviesResponse struct {
	Videos []plexVideo `xml:"Video"`
}

type showsResponse struct {
	Directories []plexShow `xml:"Directory"`
}

type plexVideo struct {
	RatingKey string      `xml:"ratingKey,attr"`
	Title     string      `xml:"title,attr"`
	Year      int         `xml:"year,attr"`
	Summary   string      `xml:"summary,attr"`
	Duration  int         `xml:"duration,attr"`
	Rating    float64     `xml:"rating,attr"`
	ViewCount int         `xml:"viewCount,attr"`
	ViewedAt  int64       `xml:"viewedAt,attr"`
	AddedAt   int64       `xml:"addedAt,attr"`
	Thumb     string      `xml:"thumb,attr"`
	Genres    []plexGenre `xml:"Genre"`
	Actors    []plexRole  `xml:"Role"`
	Directors []plexRole  `xml:"Director"`
}

type plexGenre struct {
	Tag string `xml:"tag,attr"`
}

type plexRole struct {
	Tag string `xml:"tag,attr"`
}

type plexShow struct {
	RatingKey       string      `xml:"ratingKey,attr"`
	Title           string      `xml:"title,attr"`
	Year            int         `xml:"year,attr"`
	Summary         string      `xml:"summary,attr"`
	Rating          float64     `xml:"rating,attr"`
	ChildCount      int         `xml:"childCount,attr"`
	LeafCount       int         `xml:"leafCount,attr"`
	ViewedLeafCount int         `xml:"viewedLeafCount,attr"`
	AddedAt         int64       `xml:"addedAt,attr"`
	Thumb           string      `xml:"thumb,attr"`
	Genres          []plexGenre `xml:"Genre"`
}

func (v plexVideo) GenresList() domain.StringList {
	if len(v.Genres) > 0 {
		genres := make(domain.StringList, 0, len(v.Genres))
		for _, genre := range v.Genres {
			if genre.Tag != "" {
				genres = append(genres, genre.Tag)
			}
		}
		return genres
	}

	return domain.StringList{}
}

func (v plexVideo) ActorsList() domain.StringList {
	return peopleList(v.Actors)
}

func (v plexVideo) DirectorsList() domain.StringList {
	return peopleList(v.Directors)
}

func peopleList(people []plexRole) domain.StringList {
	if len(people) == 0 {
		return domain.StringList{}
	}

	names := make(domain.StringList, 0, len(people))
	for _, person := range people {
		if person.Tag != "" {
			names = append(names, person.Tag)
		}
	}

	return names
}

func (v plexVideo) ExternalID() string {
	if v.RatingKey != "" {
		return v.RatingKey
	}

	return strconv.Itoa(v.Year) + ":" + v.Title
}

func (s plexShow) GenresList() domain.StringList {
	if len(s.Genres) > 0 {
		genres := make(domain.StringList, 0, len(s.Genres))
		for _, genre := range s.Genres {
			if genre.Tag != "" {
				genres = append(genres, genre.Tag)
			}
		}
		return genres
	}

	return domain.StringList{}
}

func (s plexShow) ExternalID() string {
	if s.RatingKey != "" {
		return s.RatingKey
	}

	return strconv.Itoa(s.Year) + ":" + s.Title
}
