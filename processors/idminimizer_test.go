package processors

import (
	"testing"

	"github.com/public-transport/gtfsparser"
	"github.com/public-transport/gtfsparser/gtfs"
)

func TestIDMinimizerAttributions(t *testing.T) {
	feed := gtfsparser.NewFeed()
	feed.Attributions = []*gtfs.Attribution{{Id: "feed"}}
	agency := &gtfs.Agency{Id: "agency", Attributions: []*gtfs.Attribution{{Id: "agency-credit"}}}
	route := &gtfs.Route{Id: "route", Attributions: []*gtfs.Attribution{{Id: "route-credit"}}}
	trip := &gtfs.Trip{Id: "trip", Attributions: &[]*gtfs.Attribution{{Id: "trip-credit"}}}
	feed.Agencies[agency.Id] = agency
	feed.Routes[route.Id] = route
	feed.Trips[trip.Id] = trip

	IDMinimizer{Base: 10, Prefix: "x"}.Run(feed)

	if feed.Agencies["x1"] != agency || feed.Routes["x1"] != route || feed.Trips["x1"] != trip {
		t.Fatal("parent maps not updated before Run returned")
	}
	got := []string{feed.Attributions[0].Id, agency.Attributions[0].Id, route.Attributions[0].Id, (*trip.Attributions)[0].Id}
	for i, want := range []string{"x1", "x2", "x3", "x4"} {
		if got[i] != want {
			t.Errorf("attribution %d: got %q, want %q", i, got[i], want)
		}
	}
}

func TestIDMinimizerKeepAll(t *testing.T) {
	feed := gtfsparser.NewFeed()
	feed.Attributions = []*gtfs.Attribution{{Id: "original"}}
	IDMinimizer{
		Base: 10, KeepStations: true, KeepBlocks: true, KeepTrips: true,
		KeepRoutes: true, KeepFares: true, KeepShapes: true, KeepLevels: true,
		KeepServices: true, KeepAgencies: true, KeepPathways: true, KeepAttributions: true,
	}.Run(feed)
	if got := feed.Attributions[0].Id; got != "original" {
		t.Errorf("kept attribution ID changed to %q", got)
	}
}
