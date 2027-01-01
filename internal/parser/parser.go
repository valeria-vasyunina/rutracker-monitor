package parser

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Topic struct {
	URL      string
	Title    string
	Size     string
	InfoHash string
}

type Fetcher interface {
	FetchTopic(ctx context.Context, topicURL string) (*Topic, error)
}

type SolverFetcher struct {
	endpoint string
	client   *http.Client
}

func NewSolverFetcher(endpoint string) *SolverFetcher {
	return &SolverFetcher{
		endpoint: endpoint,
		client: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

type solverRequest struct {
	Cmd        string `json:"cmd"`
	URL        string `json:"url"`
	MaxTimeout int    `json:"maxTimeout"`
}

type solverResponse struct {
	Status   string `json:"status"`
	Message  string `json:"message"`
	Solution struct {
		Status   int    `json:"status"`
		Response string `json:"response"`
	} `json:"solution"`
}

func (f *SolverFetcher) FetchTopic(ctx context.Context, topicURL string) (*Topic, error) {
	reqBody := solverRequest{
		Cmd:        "request.get",
		URL:        topicURL,
		MaxTimeout: 90000,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("solver request failed: %w", err)
	}
	defer resp.Body.Close()

	var solverResp solverResponse
	if err := json.NewDecoder(resp.Body).Decode(&solverResp); err != nil {
		return nil, fmt.Errorf("decode solver response: %w", err)
	}

	if solverResp.Status != "ok" {
		return nil, fmt.Errorf("solver error: %s", solverResp.Message)
	}

	if solverResp.Solution.Status != http.StatusOK {
		return nil, fmt.Errorf("target site returned status: %d", solverResp.Solution.Status)
	}

	return ParseTopicHTML(topicURL, solverResp.Solution.Response)
}

var magnetHashRegex = regexp.MustCompile(`btih:([a-fA-F0-9]{40})`)

func ParseTopicHTML(topicURL, htmlContent string) (*Topic, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}

	title := strings.TrimSpace(doc.Find("#topic-title").Text())
	if title == "" {
		return nil, fmt.Errorf("topic title not found in html")
	}

	size := strings.TrimSpace(doc.Find("#tor-size-humn").Text())

	var infoHash string
	if magnetHref, exists := doc.Find("a.magnet-link").Attr("href"); exists {
		matches := magnetHashRegex.FindStringSubmatch(magnetHref)
		if len(matches) > 1 {
			infoHash = strings.ToUpper(matches[1])
		}
	}

	return &Topic{
		URL:      topicURL,
		Title:    title,
		Size:     size,
		InfoHash: infoHash,
	}, nil
}
