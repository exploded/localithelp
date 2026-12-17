package main

import (
	"fmt"
	"strings"
)

// ── Public reviews ──
// The Google Business Profile reviews, kept by hand: a handful that change
// rarely doesn't justify a table or the Places API (billed key, five reviews
// at most, caching limits). When a new one lands, add it to the top of the list:
// the rating and count everywhere on the site are worked out from it.
//
// Deliberately no Review/AggregateRating JSON-LD: Google doesn't show star
// snippets for a LocalBusiness reviewing itself, and marking up reviews copied
// from Google is against its structured-data policy. The stars already show
// on the Business Profile itself.

// defaultProfileURL is the Business Profile's public Maps listing (its "Share"
// link), used when GOOGLE_PROFILE_URL is unset. Also added to the home page's
// JSON-LD sameAs, which is how Google ties the site to the profile.
const defaultProfileURL = "https://maps.app.goo.gl/sSPvaR5jon2ty3sn7"

// defaultSameAs is the business's other profiles, used when SAME_AS is unset.
// The owner's personal LinkedIn goes on the founder in the home-page JSON-LD,
// not here: sameAs on the LocalBusiness must name the business itself.
const defaultSameAs = "https://www.linkedin.com/company/localithelp"

// Review is one Google review. Name is shortened to first name + initial.
type Review struct {
	Name     string
	Stars    int
	Text     string   // empty for a star-only review: counted, never quoted
	Home     bool     // quoted on the home page
	Services []string // service slugs whose page quotes it (first match wins)
	Any      bool     // quoted on a service page that has no review of its own
}

var reviews = []Review{
	{Name: "David D.", Stars: 5, Services: []string{"scam-virus-security", "small-business-it"},
		Text: "James helped me to replace a faulty hard disk and remove a virus infection to get my factory working again. I was very happy with the service and he was very quick, and skilled and responsible."},
	{Name: "Karen C.", Stars: 5, Home: true, Services: []string{"computer-repairs"},
		Text: "James is very helpful and friendly. He was quick to come to my home to fix my laptop and sort out a couple of other issues I was having. Very reasonably priced. All done in about 15 minutes. I highly recommend Local IT Help."},
	{Name: "William F.", Stars: 5, Home: true, Services: []string{"one-on-one-help"},
		Text: "James has been helping me for several years — he is easy to communicate with and understands my capabilities. I would have found it difficult without his patient assistance to depend on."},
	{Name: "Jennie S.", Stars: 5, Home: true, Services: []string{"wifi-internet-networking"},
		Text: "James was very helpful and patient, especially when IT is not ‘my thing.’ Not only did he rectify my silly mistake but he also discovered that the NBN wasn't working. Thanks to him a technician fixed the problem today replacing the street connection and the cable."},
	{Name: "Ron B.", Stars: 5},
	{Name: "Matthew P.", Stars: 5, Text: "A fantastic man."},
	{Name: "Brian C.", Stars: 5, Home: true,
		Text: "I have been writing a book with the working title of Our Story. The book is based on my life and that of my late wife. Towards the end of my project I was finding it very difficult to find a person that was proficient at Word and to help me format my book. James from Local IT Help became that person; he made my writings look like a “proper” book. I am incredibly grateful to James and very proud of my achievement."},
	{Name: "Kevin C.", Stars: 5, Home: true, Any: true,
		Text: "James was able to isolate my problems and sort them quickly. Very fair pricing. Highly recommended."},
	{Name: "Bruce G.", Stars: 5, Text: "James is a skilled gentleman."},
	{Name: "Evon C.", Stars: 5, Home: true, Services: []string{"email-outlook"},
		Text: "James helped me when my email account ran out of space. Problem was fixed quickly without any issues. Highly recommended."},
}

// reviewStats is what the templates see through the reviews func.
type reviewStats struct {
	Count  int
	Rating string // average to one decimal, "5.0"
	Stars  string // the average rounded, as ★/☆ — decorative, the text carries it
	URL    string // public Business Profile; empty renders the badge unlinked
	Home   []Review
}

func reviewSummary() reviewStats {
	s := reviewStats{Count: len(reviews), URL: site.ProfileURL}
	if s.Count == 0 {
		return s
	}
	total := 0
	for _, r := range reviews {
		total += r.Stars
		if r.Home && r.Text != "" {
			s.Home = append(s.Home, r)
		}
	}
	avg := float64(total) / float64(s.Count)
	s.Rating = fmt.Sprintf("%.1f", avg)
	full := int(avg + 0.5)
	s.Stars = strings.Repeat("★", full) + strings.Repeat("☆", 5-full)
	return s
}

// reviewFor picks the quote for a service page: one written about that service,
// else a general one, else nil (the page then shows just the rating badge).
func reviewFor(slug string) *Review {
	var fallback *Review
	for i := range reviews {
		r := &reviews[i]
		if r.Text == "" {
			continue
		}
		for _, s := range r.Services {
			if s == slug {
				return r
			}
		}
		if r.Any && fallback == nil {
			fallback = r
		}
	}
	return fallback
}

// reviewLine is the one-line summary used outside HTML (llms.txt).
func reviewLine() string {
	s := reviewSummary()
	if s.Count == 0 {
		return ""
	}
	plural := "s"
	if s.Count == 1 {
		plural = ""
	}
	return fmt.Sprintf("Rated %s/5 from %d Google review%s", s.Rating, s.Count, plural)
}
