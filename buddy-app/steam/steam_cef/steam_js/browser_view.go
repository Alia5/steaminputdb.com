package steam_js

import (
	"encoding/json"
	"strings"
)

type browserViewArgs struct {
	SiteOrigins string
}

var (
	browserViewPage   = mustParse("browser_view_page")
	browserViewParent = mustParse("browser_view_parent")
)

func BrowserViewPage(siteOrigins []string) (string, error) {
	return browserViewPage.withSiteOrigins(siteOrigins)
}

func BrowserViewParent(siteOrigins []string) (string, error) {
	return browserViewParent.withSiteOrigins(siteOrigins)
}

func (p payload) withSiteOrigins(siteOrigins []string) (string, error) {
	origins, err := json.Marshal(siteOrigins)
	if err != nil {
		return "", err
	}

	var js strings.Builder
	err = p.tmpl.Execute(&js, browserViewArgs{
		SiteOrigins: string(origins),
	})
	if err != nil {
		return "", err
	}
	return js.String(), nil
}
