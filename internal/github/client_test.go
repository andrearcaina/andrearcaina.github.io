package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

type activityTransport func(*http.Request) (*http.Response, error)

func (transport activityTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestFetchActivitySeparatesPublicPullRequests(t *testing.T) {
	client := NewClient("andre", "test-token", nil)
	client.client.SetTransport(activityTransport(func(request *http.Request) (*http.Response, error) {
		contentType := "text/html"
		body := `<h2 id="js-contribution-activity-description">7 contributions</h2>
			<tool-tip for="day-1">7 contributions on Dec 5</tool-tip>
			<table><td class="ContributionCalendar-day" id="day-1" data-date="2026-12-05" data-level="1"></td></table>`
		if request.URL.Path == "/graphql" {
			contentType = "application/json"
			var input struct {
				Query     string                    `json:"query"`
				Variables struct{ States []string } `json:"variables"`
			}
			if err := json.NewDecoder(request.Body).Decode(&input); err != nil {
				return nil, err
			}
			nodes := `[{"title":"Recent PR","state":"CLOSED","repository":{"nameWithOwner":"org/recent"}}]`
			if len(input.Variables.States) > 0 {
				switch input.Variables.States[0] {
				case "OPEN":
					nodes = `[{"title":"Open PR","state":"OPEN","repository":{"nameWithOwner":"org/open"}}]`
				case "MERGED":
					nodes = `[
						{"title":"Merged","merged":true,"repository":{"nameWithOwner":"org/project","stargazerCount":10}},
						{"title":"Popular","merged":true,"repository":{"nameWithOwner":"org/popular","stargazerCount":90}},
						{"title":"Private","merged":true,"repository":{"nameWithOwner":"org/secret","isPrivate":true,"stargazerCount":500}}
					]`
				}
			}
			if strings.Contains(input.Query, "query FeaturedProjects") {
				body = `{"data":{"repo0":{"nameWithOwner":"grpc/grpc-go","stargazerCount":20000},"repo1":null}}`
			} else {
				body = `{"data":{"user":{"pullRequests":{"nodes":` + nodes + `}}}}`
			}
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {contentType}},
			Body:       io.NopCloser(strings.NewReader(body)),
		}, nil
	}))

	activity, err := client.fetchActivity(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(activity.PullRequests) != 1 || len(activity.OpenPullRequests) != 1 ||
		activity.OpenPullRequests[0].State != "OPEN" || len(activity.MergedPullRequests) != 2 {
		t.Fatalf("unexpected PR lists: %#v", activity)
	}
	if len(activity.PopularProjects) != 3 ||
		activity.PopularProjects[0] != (ContributedProject{Repository: "grpc/grpc-go", Stars: 20000}) ||
		activity.PopularProjects[1].Repository != "org/popular" {
		t.Fatalf("unexpected projects: %#v", activity.PopularProjects)
	}
}

func TestMergePopularProjectsCapsAndDeduplicates(t *testing.T) {
	featured := []ContributedProject{{Repository: "org/featured", Stars: 10}}
	recent := []ContributedProject{{Repository: "Org/Featured", Stars: 10}}
	for index := range 10 {
		recent = append(recent, ContributedProject{Repository: fmt.Sprintf("org/project%d", index), Stars: 100 - index})
	}
	projects := mergePopularProjects(featured, recent)
	if len(projects) != 8 || projects[0].Repository != "org/project0" ||
		projects[6].Repository != "org/project6" || projects[7] != featured[0] {
		t.Fatalf("unexpected projects: %#v", projects)
	}
}

func TestParseContributionCalendar(t *testing.T) {
	document, err := html.Parse(strings.NewReader(`
		<h2 id="js-contribution-activity-description">1,234 contributions in the last year</h2>
		<tool-tip for="day-1">5 contributions on Jan 1</tool-tip>
		<tool-tip for="day-2">No contributions on Jan 2</tool-tip>
		<table>
			<td class="ContributionCalendar-day" id="day-2" data-date="2026-01-02" data-level="0"></td>
			<td class="ContributionCalendar-day" id="day-1" data-date="2026-01-01" data-level="3"></td>
		</table>`))
	if err != nil {
		t.Fatal(err)
	}

	activity, err := parseContributionCalendar(document)
	if err != nil {
		t.Fatal(err)
	}
	if activity.Total != 1234 {
		t.Fatalf("total = %d, want 1234", activity.Total)
	}
	if len(activity.Days) != 2 || activity.Days[0].Date != "2026-01-01" || activity.Days[0].Count != 5 {
		t.Fatalf("unexpected days: %#v", activity.Days)
	}
}

func TestContributionCount(t *testing.T) {
	for label, want := range map[string]int{
		"No contributions on Jan 1": 0,
		"7 contributions on Jan 2":  7,
		"unknown":                   0,
	} {
		if got := contributionCount(label); got != want {
			t.Errorf("contributionCount(%q) = %d, want %d", label, got, want)
		}
	}
}

func TestPriorityIndexIsCaseInsensitiveAndSubstringBased(t *testing.T) {
	priorities := []string{"hyperion", "fafnir"}
	if got := priorityIndex("My-Hyperion-App", priorities); got != 0 {
		t.Fatalf("priorityIndex() = %d, want 0", got)
	}
	if got := priorityIndex("other", priorities); got != -1 {
		t.Fatalf("priorityIndex() = %d, want -1", got)
	}
}
