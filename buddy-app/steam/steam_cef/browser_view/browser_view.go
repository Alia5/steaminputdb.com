package browserview

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	steamtitles "github.com/Alia5/SteamInputExtended/cefpayloads/steam"
	"github.com/Alia5/SteamInputExtended/steamcef"

	appconfig "github.com/Alia5/steaminputdb.com/buddy-app/config"
	"github.com/Alia5/steaminputdb.com/buddy-app/steam"
	"github.com/Alia5/steaminputdb.com/buddy-app/steam/steam_cef/steam_js"
)

const (
	receiveFromParent = "window.__sidb_message_from_parent"
	receiveFromPage   = "window.__sidb_message_from_page"
	parentCleanup     = "window.__sidb_browser_view_cleanup?.()"

	connectTimeout = 5 * time.Second
	cleanupTimeout = 1 * time.Second
)

var (
	ErrDebuggerUnreachable      = errors.New("debugger of Steam tab unreachable")
	ErrPageNotFound             = errors.New("no Steam tab with SteamInputDB page")
	ErrBigPictureWindowNotFound = errors.New("no Steam Big Picture window")
)

var siteOrigins = []string{
	"https://steaminputdb.com",
	"https://www.steaminputdb.com",
	"http://localhost:5173",
}

var forwardedMessages = []string{
	"GamepadInput",
	"VirtualKeyboardMessage",
}

type browserViewMessage struct {
	Message string `json:"message"`
	Args    string `json:"args"`
}

func (m browserViewMessage) allowed() bool {
	return slices.Contains(forwardedMessages, m.Message)
}

type Connections struct {
	cfg           *appconfig.Steam
	enabled       func() bool
	disconnectTab map[string]context.CancelFunc
}

func NewConnections(cfg *appconfig.Steam, enabled func() bool) *Connections {
	return &Connections{
		cfg:           cfg,
		enabled:       enabled,
		disconnectTab: map[string]context.CancelFunc{},
	}
}

func (c *Connections) TabChanged(ctx context.Context, tab steamcef.TabInfo) {
	disconnect, connected := c.disconnectTab[tab.ID]
	showsSite := isSiteURL(tab.URL)
	if connected == showsSite {
		return
	}
	if connected {
		disconnect()
		delete(c.disconnectTab, tab.ID)
		return
	}
	if !c.enabled() {
		return
	}

	tabCtx, disconnect := context.WithCancel(ctx)
	c.disconnectTab[tab.ID] = disconnect

	go func() {
		defer disconnect()
		err := connect(tabCtx, c.cfg, tab.ID)
		if errors.Is(err, ErrBigPictureWindowNotFound) {
			slog.Debug("SteamInputDB opened outside of Big Picture Mode")
			return
		}
		if err != nil && tabCtx.Err() == nil {
			slog.Error("Steam browser view connection failed", "error", err)
		}
	}()
}

func connect(ctx context.Context, cfg *appconfig.Steam, pageTabID string) error {
	pageJS, err := steam_js.BrowserViewPage(siteOrigins)
	if err != nil {
		return err
	}
	parentJS, err := steam_js.BrowserViewParent(siteOrigins)
	if err != nil {
		return err
	}

	connectCtx, cancelConnect := context.WithTimeout(ctx, connectTimeout)
	defer cancelConnect()

	tabs, err := steamcef.GetCEFTabs(connectCtx, steam.CEFConfig(cfg))
	if err != nil {
		return err
	}
	pageIdx := slices.IndexFunc(tabs, func(tab steamcef.TabInfo) bool {
		return tab.ID == pageTabID
	})
	if pageIdx < 0 {
		return ErrPageNotFound
	}
	parentIdx := slices.IndexFunc(tabs, func(tab steamcef.TabInfo) bool {
		return slices.ContainsFunc(steamtitles.BigPictureWindowTitles, func(title string) bool {
			return strings.EqualFold(tab.Title, title)
		})
	})
	if parentIdx < 0 {
		return ErrBigPictureWindowNotFound
	}

	page, err := dial(connectCtx, tabs[pageIdx].WebSocketDebuggerURL)
	if err != nil {
		return err
	}
	defer page.close()

	parent, err := dial(connectCtx, tabs[parentIdx].WebSocketDebuggerURL)
	if err != nil {
		return err
	}
	defer parent.close()

	forwardCtx, stopForwarding := context.WithCancel(context.WithoutCancel(ctx))
	defer stopForwarding()

	forwardErr := make(chan error, 2)
	go func() {
		forwardErr <- parent.forwardPostedMessages(forwardCtx, page, receiveFromParent)
	}()
	go func() {
		forwardErr <- page.forwardPostedMessages(forwardCtx, parent, receiveFromPage)
	}()

	err = errors.Join(
		parent.addPostMessageBinding(connectCtx),
		parent.evaluate(connectCtx, parentJS),
		page.addPostMessageBinding(connectCtx),
		page.evaluateOnNewDocument(connectCtx, pageJS),
		page.evaluate(connectCtx, pageJS),
	)
	if err != nil {
		return err
	}
	slog.Info("Connected SteamInputDB page to Steam Big Picture Mode")

	select {
	case <-ctx.Done():
	case err = <-forwardErr:
	}

	cleanupCtx, cancelCleanup := context.WithTimeout(forwardCtx, cleanupTimeout)
	defer cancelCleanup()
	_ = parent.evaluate(cleanupCtx, parentCleanup)
	return err
}

func isSiteURL(url string) bool {
	return slices.ContainsFunc(siteOrigins, func(origin string) bool {
		return url == origin || strings.HasPrefix(url, origin+"/")
	})
}
