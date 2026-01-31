package gmaps

import (
	"context"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/google/uuid"
	"github.com/gosom/google-maps-scraper/exiter"
	"github.com/gosom/scrapemate"
)

type SocialExtractJobOptions func(*SocialExtractJob)

type SocialExtractJob struct {
	scrapemate.Job

	Entry       *Entry
	ExitMonitor exiter.Exiter
}

func NewSocialJob(parentID string, entry *Entry, opts ...SocialExtractJobOptions) *SocialExtractJob {
	const (
		defaultPrio       = scrapemate.PriorityHigh
		defaultMaxRetries = 0
	)

	job := SocialExtractJob{
		Job: scrapemate.Job{
			ID:         uuid.New().String(),
			ParentID:   parentID,
			Method:     "GET",
			URL:        entry.WebSite,
			MaxRetries: defaultMaxRetries,
			Priority:   defaultPrio,
		},
	}

	job.Entry = entry

	for _, opt := range opts {
		opt(&job)
	}

	return &job
}

func WithSocialJobExitMonitor(exitMonitor exiter.Exiter) SocialExtractJobOptions {
	return func(j *SocialExtractJob) {
		j.ExitMonitor = exitMonitor
	}
}

func (j *SocialExtractJob) Process(ctx context.Context, resp *scrapemate.Response) (any, []scrapemate.IJob, error) {
	defer func() {
		resp.Document = nil
		resp.Body = nil
	}()

	defer func() {
		if j.ExitMonitor != nil {
			j.ExitMonitor.IncrPlacesCompleted(1)
		}
	}()

	log := scrapemate.GetLoggerFromContext(ctx)
	log.Info("Processing social links job", "url", j.URL)

	// if html fetch failed just return
	if resp.Error != nil {
		return j.Entry, nil, nil
	}

	doc, ok := resp.Document.(*goquery.Document)
	if !ok {
		return j.Entry, nil, nil
	}

	links := extractSocialLinks(doc)
	if len(links) > 0 {
		j.Entry.SocialLinks = links
	}

	return j.Entry, nil, nil
}

func (j *SocialExtractJob) ProcessOnFetchError() bool {
	return true
}

func extractSocialLinks(doc *goquery.Document) []LinkSource {
	var result []LinkSource
	seen := map[string]bool{}

	domains := map[string]string{
		"facebook.com":  "facebook",
		"fb.com":        "facebook",
		"instagram.com": "instagram",
		"twitter.com":   "twitter",
		"x.com":         "twitter",
		"linkedin.com":  "linkedin",
		"youtube.com":   "youtube",
		"tiktok.com":    "tiktok",
		"pinterest.com": "pinterest",
		"threads.net":   "threads",
	}

	doc.Find("a[href]").Each(func(_ int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists || href == "" {
			return
		}

		u, err := url.Parse(href)
		if err != nil {
			return
		}

		host := strings.ToLower(u.Host)
		for domain, platform := range domains {
			if strings.Contains(host, domain) {
				link := href
				if !seen[link] {
					result = append(result, LinkSource{Link: link, Source: platform})
					seen[link] = true
				}
				break
			}
		}
	})

	return result
}
