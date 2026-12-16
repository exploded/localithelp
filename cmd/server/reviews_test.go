package main

import (
	"strconv"
	"strings"
	"testing"
)

// TestReviewData guards the hand-kept list: valid stars, short names, and
// service slugs that actually exist (a typo would silently drop the quote).
func TestReviewData(t *testing.T) {
	anyCount := 0
	for _, r := range reviews {
		if r.Stars < 1 || r.Stars > 5 {
			t.Errorf("%s: stars %d out of range", r.Name, r.Stars)
		}
		if !strings.HasSuffix(r.Name, ".") || strings.Count(r.Name, " ") != 1 {
			t.Errorf("%q: names are first name + initial, e.g. \"Karen C.\"", r.Name)
		}
		if r.Text == "" && (r.Home || r.Any || len(r.Services) > 0) {
			t.Errorf("%s: a star-only review can't be quoted", r.Name)
		}
		for _, slug := range r.Services {
			if _, ok := findService(slug); !ok {
				t.Errorf("%s: unknown service slug %q", r.Name, slug)
			}
		}
		if r.Any {
			anyCount++
		}
	}
	if anyCount > 1 {
		t.Errorf("%d reviews marked Any; only the first is ever used", anyCount)
	}
}

func TestReviewSummary(t *testing.T) {
	saved := reviews
	defer func() { reviews = saved }()

	reviews = []Review{{Name: "A B.", Stars: 5, Text: "x", Home: true}, {Name: "C D.", Stars: 4}, {Name: "E F.", Stars: 4, Text: "y"}}
	s := reviewSummary()
	if s.Count != 3 || s.Rating != "4.3" || s.Stars != "★★★★☆" {
		t.Errorf("summary = %+v", s)
	}
	if len(s.Home) != 1 || s.Home[0].Name != "A B." {
		t.Errorf("home quotes = %+v", s.Home)
	}
	if got := reviewLine(); got != "Rated 4.3/5 from 3 Google reviews" {
		t.Errorf("reviewLine = %q", got)
	}

	reviews = nil
	if s := reviewSummary(); s.Count != 0 || reviewLine() != "" {
		t.Errorf("no reviews should render nothing: %+v", s)
	}
}

func TestReviewFor(t *testing.T) {
	saved := reviews
	defer func() { reviews = saved }()

	reviews = []Review{
		{Name: "Star O.", Stars: 5, Services: nil},
		{Name: "Gen E.", Stars: 5, Text: "general", Any: true},
		{Name: "Mail M.", Stars: 5, Text: "email", Services: []string{"email-outlook"}},
	}
	if r := reviewFor("email-outlook"); r == nil || r.Name != "Mail M." {
		t.Errorf("specific review should beat the general one: %+v", r)
	}
	if r := reviewFor("printers-scanners"); r == nil || r.Name != "Gen E." {
		t.Errorf("no specific review should fall back to the general one: %+v", r)
	}
	reviews = reviews[:1]
	if r := reviewFor("printers-scanners"); r != nil {
		t.Errorf("no quotable review should give nil: %+v", r)
	}
}

// TestReviewsRender checks the badge and quotes reach the pages, linked to the
// profile, and that an unset profile URL still renders an (unlinked) badge.
func TestReviewsRender(t *testing.T) {
	var err error
	if pages, err = loadTemplates("../../templates"); err != nil {
		t.Fatalf("load templates: %v", err)
	}
	saved := site
	defer func() { site = saved }()
	site = testSite()
	site.ProfileURL = "https://maps.example/profile"

	home := struct {
		Services []Service
		Featured *Service
	}{services, featuredService()}
	out := renderPage(t, "home", home, false)
	sum := reviewSummary()
	for _, want := range []string{
		`class="review-badge"`, `href="https://maps.example/profile"`,
		"<strong>" + sum.Rating + "</strong> from", `id="reviews"`,
		"Read all " + strconv.Itoa(sum.Count) + " reviews on Google",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("home missing %q", want)
		}
	}
	for _, r := range sum.Home {
		if !strings.Contains(out, r.Name) {
			t.Errorf("home missing the quote from %s", r.Name)
		}
	}

	email, _ := findService("email-outlook")
	svc := renderPage(t, "service", struct {
		S       *Service
		Related []*Service
		Guides  []*Guide
	}{email, relatedServices(email), guidesForService(email.Slug)}, false)
	if r := reviewFor(email.Slug); r == nil || !strings.Contains(svc, r.Name) {
		t.Error("email service page should quote its review")
	}
	if !strings.Contains(svc, `class="review-badge"`) {
		t.Error("service page missing the rating badge")
	}

	site.ProfileURL = ""
	out = renderPage(t, "home", home, false)
	if !strings.Contains(out, `<span class="review-badge">`) || strings.Contains(out, "Read all") {
		t.Error("without a profile URL the badge renders unlinked and the read-all link is hidden")
	}
}

// TestProfileURLInSameAs checks the profile link defaults to the built-in one
// and lands in sameAs exactly once, whether or not SAME_AS already lists it.
func TestProfileURLInSameAs(t *testing.T) {
	saved := site
	defer func() { site = saved }()

	t.Setenv("GOOGLE_PROFILE_URL", "")
	t.Setenv("SAME_AS", "https://www.facebook.com/example")
	initSiteConfig("8080")
	if site.ProfileURL != defaultProfileURL {
		t.Errorf("ProfileURL = %q, want the default", site.ProfileURL)
	}
	if len(site.SameAs) != 2 || site.SameAs[1] != defaultProfileURL {
		t.Errorf("SameAs = %v", site.SameAs)
	}

	t.Setenv("SAME_AS", defaultProfileURL)
	initSiteConfig("8080")
	if len(site.SameAs) != 1 {
		t.Errorf("profile listed twice: %v", site.SameAs)
	}

	t.Setenv("SAME_AS", "")
	initSiteConfig("8080")
	if len(site.SameAs) != 2 || site.SameAs[0] != defaultSameAs {
		t.Errorf("unset SAME_AS should fall back to the default: %v", site.SameAs)
	}
}
