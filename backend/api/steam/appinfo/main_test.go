package appinfo_test

import (
	"os"
	"testing"

	"github.com/Alia5/steaminputdb.com/api/steam/appinfo"
	"github.com/Alia5/steaminputdb.com/steam/client"
)

var steamClient client.Client

func TestMain(m *testing.M) {
	steamClient = appinfo.NewSteamClient()
	code := m.Run()
	steamClient.Disconnect()
	os.Exit(code)
}
