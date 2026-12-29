// Copyright 2016 Patrick Brosi
// Authors: info@patrickbrosi.de
//
// Use of this source code is governed by a GPL v2
// license that can be found in the LICENSE file

package processors

import (
	"fmt"
	"os"
	"strconv"
	"sync"

	"github.com/public-transport/gtfsparser"
	gtfs "github.com/public-transport/gtfsparser/gtfs"
)

// IDMinimizer minimizes IDs by replacing them be continuous integer
type IDMinimizer struct {
	Prefix           string
	Base             int
	KeepStations     bool
	KeepBlocks       bool
	KeepTrips        bool
	KeepRoutes       bool
	KeepFares        bool
	KeepShapes       bool
	KeepLevels       bool
	KeepServices     bool
	KeepAgencies     bool
	KeepPathways     bool
	KeepAttributions bool
}

// Run this IDMinimizer on a feed
func (minimizer IDMinimizer) Run(feed *gtfsparser.Feed) {
	fmt.Fprintf(os.Stdout, "Minimizing ids... ")

	var wg sync.WaitGroup
	if !minimizer.KeepTrips {
		wg.Go(func() { minimizer.minimizeTripIds(feed) })
	}
	if !minimizer.KeepStations {
		wg.Go(func() { minimizer.minimizeStopIds(feed) })
	}
	if !minimizer.KeepRoutes {
		wg.Go(func() { minimizer.minimizeRouteIds(feed) })
	}
	if !minimizer.KeepShapes {
		wg.Go(func() { minimizer.minimizeShapeIds(feed) })
	}
	if !minimizer.KeepAgencies {
		wg.Go(func() { minimizer.minimizeAgencyIds(feed) })
	}
	if !minimizer.KeepServices {
		wg.Go(func() { minimizer.minimizeServiceIds(feed) })
	}
	if !minimizer.KeepFares {
		wg.Go(func() { minimizer.minimizeFareIds(feed) })
	}
	if !minimizer.KeepPathways {
		wg.Go(func() { minimizer.minimizePathwayIds(feed) })
	}
	if !minimizer.KeepLevels {
		wg.Go(func() { minimizer.minimizeLevelIds(feed) })
	}
	wg.Wait()

	// Attributions live on agencies, routes and trips. Their maps must be
	// finished before we can traverse them.
	if !minimizer.KeepAttributions {
		minimizer.minimizeAttributionIds(feed)
	}

	fmt.Fprintf(os.Stdout, "done.\n")
}

// Minimize trip IDs
func (minimizer IDMinimizer) minimizeTripIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.Trip)
	for _, t := range feed.Trips {
		oldId := t.Id
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		t.Id = newId
		idCount = idCount + 1
		newMap[t.Id] = t

		// update additional fields
		for k := range feed.TripsAddFlds {
			feed.TripsAddFlds[k][newId] = feed.TripsAddFlds[k][oldId]
			delete(feed.TripsAddFlds[k], oldId)
		}

		for k := range feed.StopTimesAddFlds {
			feed.StopTimesAddFlds[k][newId] = feed.StopTimesAddFlds[k][oldId]
			delete(feed.StopTimesAddFlds[k], oldId)
		}
	}

	feed.Trips = newMap
}

// Minimize shape IDs
func (minimizer IDMinimizer) minimizeShapeIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.Shape)
	for _, s := range feed.Shapes {
		oldId := s.Id
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		s.Id = newId
		idCount = idCount + 1
		newMap[s.Id] = s

		// update additional fields
		for k := range feed.ShapesAddFlds {
			feed.ShapesAddFlds[k][newId] = feed.ShapesAddFlds[k][oldId]
			delete(feed.ShapesAddFlds[k], oldId)
		}
	}

	feed.Shapes = newMap
}

// Minimize route IDs
func (minimizer IDMinimizer) minimizeRouteIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.Route)
	for _, r := range feed.Routes {
		oldId := r.Id
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		r.Id = newId
		idCount = idCount + 1
		newMap[r.Id] = r

		// update additional fields
		for k := range feed.RoutesAddFlds {
			feed.RoutesAddFlds[k][newId] = feed.RoutesAddFlds[k][oldId]
			delete(feed.RoutesAddFlds[k], oldId)
		}
	}

	feed.Routes = newMap
}

// Minimize service IDs
func (minimizer IDMinimizer) minimizeServiceIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.Service)
	for _, s := range feed.Services {
		s.SetId(minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base))
		idCount = idCount + 1
		newMap[s.Id()] = s
	}

	feed.Services = newMap
}

// Minimize stop IDs
func (minimizer IDMinimizer) minimizeStopIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.Stop)
	for _, s := range feed.Stops {
		oldId := s.Id
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		s.Id = newId
		idCount = idCount + 1
		newMap[s.Id] = s

		// update additional fields
		for k := range feed.StopsAddFlds {
			feed.StopsAddFlds[k][newId] = feed.StopsAddFlds[k][oldId]
			delete(feed.StopsAddFlds[k], oldId)
		}
	}

	feed.Stops = newMap
}

// Minimize attribution IDs
func (minimizer IDMinimizer) minimizeAttributionIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	for i := range feed.Attributions {
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		feed.Attributions[i].Id = newId
		idCount = idCount + 1
	}

	for _, ag := range feed.Agencies {
		for i := range ag.Attributions {
			newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
			ag.Attributions[i].Id = newId
			idCount = idCount + 1
		}
	}

	for _, r := range feed.Routes {
		for i := range r.Attributions {
			newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
			r.Attributions[i].Id = newId
			idCount = idCount + 1
		}
	}

	for _, t := range feed.Trips {
		if t.Attributions == nil {
			continue
		}
		for i := range *t.Attributions {
			newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
			(*t.Attributions)[i].Id = newId
			idCount = idCount + 1
		}
	}
}

// Minimize agency IDs
func (minimizer IDMinimizer) minimizeAgencyIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.Agency)
	for _, a := range feed.Agencies {
		oldId := a.Id
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		a.Id = newId
		idCount = idCount + 1
		newMap[a.Id] = a

		// update additional fields
		for k := range feed.AgenciesAddFlds {
			feed.AgenciesAddFlds[k][newId] = feed.AgenciesAddFlds[k][oldId]
			delete(feed.AgenciesAddFlds[k], oldId)
		}
	}

	feed.Agencies = newMap
}

// Minimize fare IDs
func (minimizer IDMinimizer) minimizeFareIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.FareAttribute)
	for _, a := range feed.FareAttributes {
		oldId := a.Id
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		a.Id = newId
		idCount = idCount + 1
		newMap[a.Id] = a

		// update additional fields
		for k := range feed.FareAttributesAddFlds {
			feed.FareAttributesAddFlds[k][newId] = feed.FareAttributesAddFlds[k][oldId]
			delete(feed.FareAttributesAddFlds[k], oldId)
		}
	}

	feed.FareAttributes = newMap
}

// Minimize pathway IDs
func (minimizer IDMinimizer) minimizePathwayIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.Pathway)
	for _, a := range feed.Pathways {
		oldId := a.Id
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		a.Id = newId
		idCount = idCount + 1
		newMap[a.Id] = a

		// update additional fields
		for k := range feed.PathwaysAddFlds {
			feed.PathwaysAddFlds[k][newId] = feed.PathwaysAddFlds[k][oldId]
			delete(feed.PathwaysAddFlds[k], oldId)
		}
	}

	feed.Pathways = newMap
}

// Minimize level IDs
func (minimizer IDMinimizer) minimizeLevelIds(feed *gtfsparser.Feed) {
	var idCount int64 = 1

	newMap := make(map[string]*gtfs.Level)
	for _, a := range feed.Levels {
		oldId := a.Id
		newId := minimizer.Prefix + strconv.FormatInt(idCount, minimizer.Base)
		a.Id = newId
		idCount = idCount + 1
		newMap[a.Id] = a

		// update additional fields
		for k := range feed.LevelsAddFlds {
			feed.LevelsAddFlds[k][newId] = feed.LevelsAddFlds[k][oldId]
			delete(feed.LevelsAddFlds[k], oldId)
		}
	}

	feed.Levels = newMap
}
