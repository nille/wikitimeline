package wiki

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const apiURL = "https://en.wikipedia.org/w/api.php"

type Event struct {
	Title    string
	Extract  string
	Year     int
	DateKind string // "born", "founded", "established", "event"
	HasDate  bool
}

type Client struct {
	http *http.Client
}

func NewClient() *Client {
	return &Client{http: &http.Client{
		Timeout:   10 * time.Second,
		Transport: &uaTransport{http.DefaultTransport},
	}}
}

type uaTransport struct{ base http.RoundTripper }

func (t *uaTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("User-Agent", "wikitimeline/0.1 (https://github.com/nille/wikitimeline)")
	return t.base.RoundTrip(req)
}

type queryResponse struct {
	Query struct {
		Pages map[string]struct {
			Title   string `json:"title"`
			Extract string `json:"extract"`
		} `json:"pages"`
	} `json:"query"`
}

type randomResponse struct {
	Query struct {
		Random []struct {
			Title string `json:"title"`
		} `json:"random"`
	} `json:"query"`
}

func (c *Client) FetchArticle(title string) (string, string, error) {
	params := url.Values{
		"action":      {"query"},
		"titles":      {title},
		"prop":        {"extracts"},
		"exintro":     {"1"},
		"explaintext": {"1"},
		"format":      {"json"},
		"redirects":   {"1"},
	}

	resp, err := c.http.Get(apiURL + "?" + params.Encode())
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	var result queryResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", "", err
	}

	for _, page := range result.Query.Pages {
		return page.Title, page.Extract, nil
	}
	return "", "", fmt.Errorf("no pages found for %s", title)
}

func (c *Client) RandomTitle() (string, error) {
	params := url.Values{
		"action":      {"query"},
		"list":        {"random"},
		"rnnamespace": {"0"},
		"rnlimit":     {"1"},
		"format":      {"json"},
	}

	resp, err := c.http.Get(apiURL + "?" + params.Encode())
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result randomResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if len(result.Query.Random) == 0 {
		return "", fmt.Errorf("no random articles returned")
	}
	return result.Query.Random[0].Title, nil
}

// FetchDatedEvent fetches a random article and tries to extract a year.
// Returns nil if no date found.
func (c *Client) FetchDatedEvent() (*Event, error) {
	title, err := c.RandomTitle()
	if err != nil {
		return nil, err
	}

	resolvedTitle, extract, err := c.FetchArticle(title)
	if err != nil {
		return nil, err
	}

	year, kind, ok := extractYear(extract)
	if !ok {
		return nil, nil // no date found, caller should retry
	}

	// Mask dates so the player can't cheat
	extract = maskDates(extract)

	// Truncate extract for display
	if len(extract) > 200 {
		extract = extract[:200] + "..."
	}

	return &Event{
		Title:    resolvedTitle,
		Extract:  extract,
		Year:     year,
		DateKind: kind,
		HasDate:  true,
	}, nil
}

type yearPattern struct {
	re   *regexp.Regexp
	kind string
}

var yearPatterns = []yearPattern{
	{regexp.MustCompile(`born[^)]*?(\d{4})`), "born"},
	{regexp.MustCompile(`founded\s+(?:in\s+)?(\d{4})`), "founded"},
	{regexp.MustCompile(`established\s+(?:in\s+)?(\d{4})`), "established"},
	{regexp.MustCompile(`(?:on|in)\s+(?:January|February|March|April|May|June|July|August|September|October|November|December)\s+\d{0,2},?\s*(\d{4})`), "event"},
	{regexp.MustCompile(`(?:in|during|since|from|circa|around|about)\s+(\d{4})`), "event"},
	{regexp.MustCompile(`\((?:[^)]*?)(\d{4})`), "born"},
	{regexp.MustCompile(`\b(\d{4})\b`), "event"},
}

var maskPatterns = regexp.MustCompile(`\b\d{4}\b`)

func maskDates(text string) string {
	return maskPatterns.ReplaceAllStringFunc(text, func(match string) string {
		y, err := strconv.Atoi(match)
		if err == nil && y >= 1 && y <= 2030 {
			return "████"
		}
		return match
	})
}

func extractYear(text string) (int, string, bool) {
	for _, yp := range yearPatterns {
		matches := yp.re.FindStringSubmatch(text)
		if len(matches) >= 2 {
			year, err := strconv.Atoi(matches[1])
			if err == nil && year >= 1 && year <= 2030 {
				lower := strings.ToLower(text)
				if year > 100 || strings.Contains(lower, "century") || strings.Contains(lower, "born") {
					return year, yp.kind, true
				}
			}
		}
	}
	return 0, "", false
}
