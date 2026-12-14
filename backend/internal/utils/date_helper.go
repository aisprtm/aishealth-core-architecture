package utils

import (
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
)

var (
	defaultAppLocation = time.FixedZone("WIB", 7*3600)
	tzLock             sync.RWMutex
	appLocation        = defaultAppLocation
	tzCache            sync.Map
)

func SetAppLocation(loc *time.Location) {
	if loc != nil {
		tzLock.Lock()
		defer tzLock.Unlock()
		appLocation = loc
	}
}

func GetAppLocation() *time.Location {
	tzLock.RLock()
	defer tzLock.RUnlock()
	return appLocation
}

func GetLocation(ianaName string) *time.Location {
	trimmed := strings.TrimSpace(ianaName)
	if trimmed == "" {
		return GetAppLocation()
	}

	if loc, ok := tzCache.Load(trimmed); ok {
		return loc.(*time.Location)
	}

	loc, err := time.LoadLocation(trimmed)
	if err != nil {
		loc = time.UTC
	}
	tzCache.Store(trimmed, loc)
	return loc
}

func NowUTC() time.Time { return time.Now().UTC() }
func NowApp() time.Time { return NowUTC().In(GetAppLocation()) }
func NowWIB() time.Time { return NowApp() }

func TodayApp() time.Time {
	now := NowApp()
	loc := GetAppLocation()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
}

func TodayWIB() time.Time { return TodayApp() }

func GetDailyUTCRange(dateStr string, branchLoc *time.Location) (time.Time, time.Time, error) {
	if branchLoc == nil {
		branchLoc = GetAppLocation()
	}

	localDay, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(dateStr), branchLoc)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	startLocal := time.Date(localDay.Year(), localDay.Month(), localDay.Day(), 0, 0, 0, 0, branchLoc)
	endLocal := startLocal.AddDate(0, 0, 1)

	return startLocal.UTC(), endLocal.UTC(), nil
}

func ParseLocalDate(dateStr string) (time.Time, error) {
	loc := GetAppLocation()
	trimmed := strings.TrimSpace(dateStr)
	if len(trimmed) >= 10 {
		if t, err := time.ParseInLocation("2006-01-02", trimmed[:10], loc); err == nil {
			return t, nil
		}
	}
	return time.ParseInLocation("2006-01-02", trimmed, loc)
}

func ParseDateTime(dateTimeStr string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339, dateTimeStr)
	if err != nil {
		return time.Time{}, err
	}
	return t.In(GetAppLocation()), nil
}

func ParseLocalTime(timeStr string) (time.Time, error) {
	loc := GetAppLocation()
	t, err := time.ParseInLocation("15:04", timeStr, loc)
	if err != nil {
		return time.Time{}, err
	}
	now := NowApp()
	return time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, loc), nil
}
