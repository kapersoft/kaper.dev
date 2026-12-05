package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/services"
	"app/tests"
)

func TestProfilePageIsCacheableAtTheEdge(t *testing.T) {
	client := tests.New(t)
	edge := services.From(client.Context()).Edge

	res := client.Get("/").
		AssertOK().
		AssertHeaderMissing("Set-Cookie").
		AssertHeaderContains("Cache-Control", "public").
		AssertHeaderContains("Cache-Control", fmt.Sprintf("max-age=%d", int(edge.MaxAge/time.Second))).
		AssertHeaderContains("Cache-Control", fmt.Sprintf("s-maxage=%d", int(edge.SharedMaxAge/time.Second))).
		AssertHeaderPresent("ETag")

	etag := res.Header.Get("ETag")
	client.WithHeader("If-None-Match", etag).
		Get("/").
		AssertNotModified().
		AssertHeaderMissing("Set-Cookie")
}

func TestEdgeCacheHeadersRespectEnvironmentOverrides(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"EDGE_CACHE_MAX_AGE":  "120",
		"EDGE_CACHE_S_MAXAGE": "600",
	}))

	client.Get("/").
		AssertOK().
		AssertHeaderContains("Cache-Control", "public").
		AssertHeaderContains("Cache-Control", "max-age=120").
		AssertHeaderContains("Cache-Control", "s-maxage=600").
		AssertHeaderPresent("ETag")
}

func TestProfilePageDisplaysPersonalInformation(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC))

	res := client.Get("/").
		AssertOK().
		AssertViewIs("profile").
		AssertTitle("Jan Willem Kaper").
		AssertMeta("og:title", "Jan Willem Kaper").
		AssertMeta("og:type", "profile").
		AssertMeta("og:image", "http://example.com/images/headshot.jpg").
		AssertSee("Jan Willem Kaper").
		AssertSee("Engineering Manager").
		AssertSee("Paragin Group").
		AssertSee("All-round software developer").
		AssertSee("Kapersoft").
		AssertSee("Amersfoort, The Netherlands").
		AssertSee("Work").
		AssertSee("Contact").
		AssertSee("Remindo").
		AssertSee("https://www.linkedin.com/in/jwkaper/").
		AssertSee("kapersoft@gmail.com").
		AssertSeeHTML(`href="mailto:kapersoft@gmail.com"`).
		AssertSeeHTML(`src="/images/headshot.jpg"`).
		AssertSeeHTML(`&copy; 2026 Kapersoft bv`)

	mailtoAnchor := `<a` + "\n" + `                                    class="link"` + "\n" + `                                    href="mailto:kapersoft@gmail.com"` + "\n" + `                                >`
	if !strings.Contains(res.Body, mailtoAnchor) {
		t.Error("expected mailto link to omit target=_blank and rel=noopener noreferrer")
	}
}

func TestProfilePageReturnsNotFoundForUnknownRoutes(t *testing.T) {
	client := tests.New(t)

	client.Get("/unknown-page").
		AssertNotFound().
		AssertHeaderMissing("Cache-Control")
}

func TestHealthEndpointRespondsWithoutCookies(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").
		AssertOK().
		AssertHeaderMissing("Set-Cookie")
}

func TestStaticAssetsAreServed(t *testing.T) {
	client := tests.New(t)

	client.Get("/images/headshot.jpg").
		AssertOK().
		AssertHeaderMissing("Set-Cookie").
		AssertHeaderContains("Cache-Control", "public")

	client.Get("/robots.txt").
		AssertOK().
		AssertHeaderMissing("Set-Cookie")
}
