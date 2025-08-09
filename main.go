package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Concurrency int
	Retries     int
	Timeout     time.Duration
	BaseBackoff time.Duration
}

type Section struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Questions []Question `json:"questions"`
}

type Question struct {
	Id            string `json:"id"`
	SectionId     string `json:"section_id"`
	Text          string `json:"text"`
	ExpertComment string `json:"expert_comment"`
	PddSection    string `json:"pdd_section"`
	H1            string `json:"h1"`
	Title         string `json:"title"`
	ImageAlt      string `json:"image_alt"`
	ImageTitle    string `json:"image_title"`
	Image         string `json:"image"`
	Video         string `json:"video"`
	Author        string `json:"author"`
	Answers       []struct {
		Id   string `json:"id"`
		Text string `json:"text"`
	} `json:"answers"`
	RightAnswerId    string `json:"rightAnswerId"`
	RightAnswerIndex int    `json:"rightAnswerIndex"`
}

func main() {
	var s = []Section{}

	b, err := os.ReadFile("./questions.json")
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(b, &s)
	if err != nil {
		panic(err)
	}

	links := []string{}
	for _, section := range s {
		for _, question := range section.Questions {
			if question.Image != "" {
				links = append(links, question.Image)
			}
		}
	}

	cfg := Config{
		Concurrency: 8,
		Retries:     3,
		Timeout:     30 * time.Second,
		BaseBackoff: 500 * time.Millisecond,
	}
	ctx := context.Background()

	if err := DownloadAll(ctx, links, cfg); err != nil {
		fmt.Println("done with errors:", err)
	} else {
		fmt.Println("done")
	}

}

func DownloadAll(ctx context.Context, urls []string, cfg Config) error {
	client := &http.Client{Timeout: cfg.Timeout}

	jobs := make(chan string)
	errs := make(chan error, len(urls))
	var wg sync.WaitGroup

	worker := func() {
		defer wg.Done()
		for u := range jobs {
			if err := downloadWithRetry(ctx, client, u, cfg); err != nil {
				errs <- fmt.Errorf("%s: %w", u, err)
			}
		}
	}

	wg.Add(cfg.Concurrency)
	for i := 0; i < cfg.Concurrency; i++ {
		go worker()
	}

	for _, u := range urls {
		jobs <- u
	}
	close(jobs)
	wg.Wait()
	close(errs)

	var first error
	for e := range errs {
		if first == nil {
			first = e
		} else {
			first = fmt.Errorf("%v; %w", first, e)
		}
	}
	return first
}

func downloadWithRetry(ctx context.Context, client *http.Client, rawURL string, cfg Config) error {
	var last error
	for attempt := 0; attempt <= cfg.Retries; attempt++ {
		if attempt > 0 {
			backoff := cfg.BaseBackoff << (attempt - 1)
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		if err := downloadOnce(ctx, client, rawURL); err != nil {
			last = err
			if !retryable(err) {
				return err
			}
			continue
		}
		return nil
	}
	return last
}

func downloadOnce(ctx context.Context, client *http.Client, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	localPath := strings.TrimPrefix(u.Path, "/")
	if localPath == "" || strings.HasSuffix(localPath, "/") {
		return fmt.Errorf("no filename in url path")
	}
	localDir := filepath.Dir(localPath)

	// HEAD for size; skip if already complete
	var want int64 = -1
	if headReq, err := http.NewRequestWithContext(ctx, http.MethodHead, rawURL, nil); err == nil {
		if headResp, err := client.Do(headReq); err == nil {
			headResp.Body.Close()
			if headResp.StatusCode >= 200 && headResp.StatusCode < 300 {
				if cl := headResp.Header.Get("Content-Length"); cl != "" {
					if n, err := parseInt64(cl); err == nil {
						want = n
					}
				}
			}
		}
	}

	if st, err := os.Stat(localPath); err == nil {
		if want > -1 && st.Size() == want {
			// already have full file
			return nil
		}
		if want == -1 && st.Size() > 0 {
			// server didn’t say length; assume good
			return nil
		}
	}

	if err := os.MkdirAll(localDir, 0o755); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode >= 500 {
			return fmt.Errorf("server error: %s", resp.Status)
		}
		return fmt.Errorf("bad status: %s", resp.Status)
	}

	tmp, err := os.CreateTemp(localDir, ".part-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()

	_, copyErr := io.Copy(tmp, resp.Body)
	syncErr := tmp.Sync()
	closeErr := tmp.Close()

	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("copy: %w", copyErr)
	}
	if syncErr != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("sync: %w", syncErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close: %w", closeErr)
	}

	if err := os.Rename(tmpPath, localPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func retryable(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "timeout") ||
		strings.Contains(s, "connection") ||
		strings.Contains(s, "TLS") ||
		strings.Contains(s, "server error") ||
		errors.Is(err, io.ErrUnexpectedEOF)
}

func parseInt64(s string) (int64, error) {
	var n int64
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("not a number")
		}
		n = n*10 + int64(c-'0')
	}
	return n, nil
}
